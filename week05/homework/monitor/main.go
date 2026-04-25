package main

import (
	"context"       // 探测超时控制         2
	"encoding/json" //JSON反序列化    1
	"flag"          //命令行参数定义，命令解析  1
	"fmt"
	"io"       //读请求体 流 转化为字节切片 2
	"net"      //创建拨号器 进行TCP网络检测 2
	"net/http" //创建http客户端，进行HTTP检测 2
	"os"       //读取config 配置文件      1
	"strings"  //Tolower()小写 查找请求体有没有目标字段
	"sync"     // 并发控制组件，等待组   2
	"time"     // 通道传输类型中的响应时间,开始执行并发的起始时间 2
)

// 1.1 定义命令行参数
var (
	configPath = flag.String("config", "config.json", "指定配置文件的路径")
	timeout    = flag.Int("timeout", 3, "单次测试超时时间（秒）")
	verbose    = flag.Bool("v", false, "开启详细模式")
)

// 1.4 定义结构体类型 解析JSON  使用Tag标签 映射Json内容（tag:结构体和JSON互相转换）
type Target struct {
	Name       string `json:"name"`
	Protocol   string `json:"protocol"`
	Addr       string `json:"addr"`
	Expect     string `json:"expect"`
	RetryCount int    `json:"retry_count"`
}

// 2.1.0 定义通道传输的数据类型
type Result struct {
	Target       Target
	Success      bool
	ResponseTime time.Duration
	ErrorMes     string
}

func main() {
	//1.2 解析输入的命令参数，为参数指针指向的内存单元赋值
	flag.Parse()

	//1.3 读取配置文件，针对第一个参数进行处理，需要读取内容并解析出来存储到切片中 供协程使用

	data, err := os.ReadFile(*configPath)
	var targets []Target
	if err != nil {
		fmt.Printf("读取配置文件失败：%v\n", err)
		os.Exit(1)
	} else {

		if err := json.Unmarshal(data, &targets); err != nil {
			//把 JSON 字符串 / 字节 → 解析成 Go 结构体 / 切片
			//json.Unmarshal(数据, 存放结果的指针)
			fmt.Printf("解析JSON失败：%v", err)
			os.Exit(1)
		}
	}

	//2.1初始化并发控制组件 ：等待组、带缓冲的通道，防止由于接收不及时导致发送方的 goroutine 阻塞
	var wg sync.WaitGroup
	resultsChan := make(chan Result, len(targets))

	fmt.Println("🚀 开始执行并发探测任务...")
	startTime := time.Now() //制作报表时使用

	//2.2 循环分发出go协程
	for _, t := range targets {
		wg.Add(1)
		go goWithRetry(t, &wg, resultsChan)
	}

	//2.3 等待任务完成并关闭通道
	go func() {
		wg.Wait()
		close(resultsChan)

	}() //定义一个匿名函数 并立即调用

	//3.1聚合结果 准备报表
	var results []Result
	for r := range resultsChan {
		results = append(results, r)
	}
	//3.2 报表生成
	do_Table(results, time.Since(startTime))

}


// 2.2.1 协程 重试+详细模式 核心逻辑
func goWithRetry(t Target, wg *sync.WaitGroup, ch chan<- Result) {
	defer wg.Done()
	// 展示并发性能
	time.Sleep(1 * time.Second)
	maxAttempts := t.RetryCount
	var res Result
	for i := 1; i <= maxAttempts; i++ {
		// 因为有重试 ,再次封装探查逻辑
		res = Detect(t)
		if *verbose { //命令行参数
			status := "❌ 失败"
			if res.Success {
				status = "✅ 成功"
			}
			fmt.Printf("[%s] %s | 耗时: %v | 尝试: %d/%d\n", status, t.Name, res.ResponseTime, i, maxAttempts)
		}
		if res.Success {
			break // 成功则直接跳出重试循环
		}
	}
	ch <- res //无论成功与否 只取跳出循环的那一次
}

// 2.2.2 协程 网络探测逻辑
var Detect = func(t Target) Result {
	res := Result{Target: t, Success: false}

	start := time.Now()                         // 算耗时
	to := time.Duration(*timeout) * time.Second //命令参数——超时设置
	//上下文== 超时控制器，创建任务超时取消信号
	ctx, cancel := context.WithTimeout(context.Background(), to)
	defer cancel() //释放定时器

	switch strings.ToLower(t.Protocol) {
	case "tcp":
		var d net.Dialer //创建拨号器
		conn, err := d.DialContext(ctx, "tcp", t.Addr)
		if err != nil {
			res.ErrorMes = err.Error()
		} else {
			conn.Close()
			res.Success = true
		}
	case "http":
		//2.2.3 创建请求
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.Addr, nil)
		if err != nil {
			res.ErrorMes = err.Error()
			break
		}
		client := http.Client{Timeout: to}
		//2.2.4 发送请求
		resp, err := client.Do(req)
		if err != nil {
			res.ErrorMes = err.Error()
			break
		}
		defer resp.Body.Close() //关闭请求体，来释放连接

		if strings.Contains(t.Expect, "200") { //判断 是不是想查 200 状态码 还是想查请求体字段
			if resp.StatusCode == 200 {
				res.Success = true
			} else {
				res.ErrorMes = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
		} else {
			//读取请求体内容 判断是否包含期望字段
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				res.ErrorMes = err.Error()
				break
			}
			if strings.Contains(string(bodyBytes), t.Expect) {
				res.Success = true
			} else {
				res.ErrorMes = "内容不匹配"
			}

		}
	default:
		res.ErrorMes = "不支持的协议"
	}
	//单次探测耗时
	res.ResponseTime = time.Since(start)
	return res

}

// 3.1 制作报表
func do_Table(results []Result, totalTime time.Duration) {
	total := len(results)
	success := 0
	var worstTask *Result
	// 高效字符串拼接工具
	var sb strings.Builder
	sb.WriteString("================ 监控检测汇总报告 ================\n")
	sb.WriteString(fmt.Sprintf("总耗时: %v (含1秒强制休眠)\n", totalTime))

	for i, r := range results {
		if r.Success {
			success++
		}
		if r.Success && (worstTask == nil || r.ResponseTime > worstTask.ResponseTime) {
			worstTask = &results[i]
		}
	}
	sb.WriteString(fmt.Sprintf("总探测节点: %d | 成功: %d | 失败: %d | 成功率: %.2f%%\n", total, success, total-success, float64(success)/float64(total)*100))

	if worstTask != nil {
		sb.WriteString(fmt.Sprintf("\n⚠️ 表现最差服务: %s (耗时: %v)\n", worstTask.Target.Name, worstTask.ResponseTime))
	}

	sb.WriteString("\n--- 详细失败列表 ---\n")
	for _, r := range results {
		if !r.Success {
			sb.WriteString(fmt.Sprintf("- %s (%s): %s\n", r.Target.Name, r.Target.Addr, r.ErrorMes))
		}
	}

	reportText := sb.String()
	//打印到终端
	fmt.Println("\n" + reportText)

	//写入本地文件
	filename := fmt.Sprintf("monitor_log_%s.log", time.Now().Format("2006-01-02-15-04-05"))
	err := os.WriteFile(filename, []byte(reportText), 0644)
	if err != nil {
		fmt.Printf("报表保存失败: %v\n", err)
	} else {
		fmt.Printf("\n📄 报表已保存至: %s\n", filename)
	}

}
