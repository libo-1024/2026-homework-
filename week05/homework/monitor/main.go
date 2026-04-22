package main

import (
	"context"//超时控制
	"encoding/json"//读取配置文件 反序列化为切片
	"flag"         //命令行参数
	"fmt"          //打印输出
	"io"           
	"net"          //网络连接
	"net/http"
	"os"           //操作文件系统
	"strings"     //字符串查找
	"sync"         //并发调度 等待组
	"time"         //配合超时
)

// Target 映射 JSON 配置，注意 JSON 标签的使用
type Target struct {
	Name       string `json:"name"`
	Protocol   string `json:"protocol"`
	Addr       string `json:"addr"`
	Expect     string `json:"expect"`
	RetryCount int    `json:"retry_count,omitempty"`
}

// Result 存储单次探测的结果
type Result struct {
	Target       Target
	Success      bool
	ResponseTime time.Duration
	ErrorMsg     string
}

var (
	configPath = flag.String("config", "config.json", "指定配置文件的路径")
	timeout    = flag.Int("timeout", 3, "单次探测超时时间（秒）")
	verbose    = flag.Bool("v", false, "开启详细模式，实时打印探测状态")
)

func main() {
	// 解析输入的命令行，在参数指针指向的地址填入新值
	flag.Parse()

	// 1. 读取配置文件
	data, err := os.ReadFile(*configPath)
	if err != nil {
		fmt.Printf("读取配置文件失败: %v\n", err)
		os.Exit(1)
	}

	var targets []Target
	if err := json.Unmarshal(data, &targets); err != nil {
		fmt.Printf("解析 JSON 失败: %v\n", err)
		os.Exit(1)
	}

	// 2. 初始化并发控制组件
	var wg sync.WaitGroup
	// 使用带缓冲的通道，防止由于接收不及时导致发送方的 goroutine 阻塞（类似 C 的生产者消费者模型）
	resultsChan := make(chan Result, len(targets))

	fmt.Println("🚀 开始执行并发探测任务...")
	startTime := time.Now()

	// 3. 启动并发探测引擎
	for _, t := range targets {
		wg.Add(1)
		go probeWithRetry(t, &wg, resultsChan)
	}

	// 4. 等待所有任务完成并关闭通道
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// 5. 结果聚合与报表生成
	var results []Result
	for r := range resultsChan {
		results = append(results, r)
	}

	generateReport(results, time.Since(startTime))
}

// probeWithRetry 包含重试逻辑的包装函数
func probeWithRetry(t Target, wg *sync.WaitGroup, ch chan<- Result) {
	defer wg.Done()
	// 作业要求：人为加入 1 秒等待以展示并发性能
	time.Sleep(1 * time.Second)

	var res Result
	maxAttempts := 1 + t.RetryCount // 至少执行 1 次，最多 1 + 3 次
	if maxAttempts > 4 {
		maxAttempts = 4 // 限制最大重试次数为 3
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		res = executeProbe(t)
		if *verbose {
			status := "❌ 失败"
			if res.Success {
				status = "✅ 成功"
			}
			fmt.Printf("[%s] %s | 耗时: %v | 尝试: %d/%d\n", status, t.Name, res.ResponseTime, attempt, maxAttempts)
		}
		if res.Success {
			break // 成功则直接跳出重试循环
		}
	}
	ch <- res
}

// executeProbe 执行真正的底层网络探测
func executeProbe(t Target) Result {
	start := time.Now()
	to := time.Duration(*timeout) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), to)
	defer cancel() // 类似于 C 语言中的资源清理，防止 context 泄露

	res := Result{Target: t, Success: false}

	switch strings.ToLower(t.Protocol) {
	case "tcp":
		var d net.Dialer
		conn, err := d.DialContext(ctx, "tcp", t.Addr)
		if err != nil {
			res.ErrorMsg = err.Error()
		} else {
			conn.Close()
			res.Success = true
		}
	case "http", "https":
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.Addr, nil)
		if err != nil {
			res.ErrorMsg = err.Error()
			break
		}
		
		client := http.Client{Timeout: to}
		resp, err := client.Do(req)
		if err != nil {
			res.ErrorMsg = err.Error()
			break
		}
		defer resp.Body.Close() // 必须关闭 Body 以释放底层 TCP 连接，否则会耗尽句柄

		if strings.Contains(t.Expect, "200") {
			if resp.StatusCode == 200 {
				res.Success = true
			} else {
				res.ErrorMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
		} else {
			// 读取响应体检查是否包含期望内容
			bodyBytes, _ := io.ReadAll(resp.Body)
			if strings.Contains(string(bodyBytes), strings.TrimPrefix(t.Expect, "Contains ")) {
				res.Success = true
			} else {
				res.ErrorMsg = "内容不匹配"
			}
		}
	default:
		res.ErrorMsg = "不支持的协议"
	}

	res.ResponseTime = time.Since(start)
	return res
}

// generateReport 智能报表与分析
func generateReport(results []Result, totalTime time.Duration) {
	total := len(results)
	success := 0
	var worstTask *Result

	var reportBuilder strings.Builder
	reportBuilder.WriteString("================ 监控检测汇总报告 ================\n")
	reportBuilder.WriteString(fmt.Sprintf("总耗时: %v (含1秒强制休眠)\n", totalTime))
	
	for i, r := range results {
		if r.Success {
			success++
		}
		// 找出最慢的任务（排除超时的，因为超时固定为设定时间）
		if r.Success && (worstTask == nil || r.ResponseTime > worstTask.ResponseTime) {
			// 指针赋值
			worstTask = &results[i] 
		}
	}

	reportBuilder.WriteString(fmt.Sprintf("总探测节点: %d | 成功: %d | 失败: %d | 成功率: %.2f%%\n", total, success, total-success, float64(success)/float64(total)*100))
	
	if worstTask != nil {
		reportBuilder.WriteString(fmt.Sprintf("\n⚠️ 表现最差服务: %s (耗时: %v)\n", worstTask.Target.Name, worstTask.ResponseTime))
	}

	reportBuilder.WriteString("\n--- 详细失败列表 ---\n")
	for _, r := range results {
		if !r.Success {
			reportBuilder.WriteString(fmt.Sprintf("- %s (%s): %s\n", r.Target.Name, r.Target.Addr, r.ErrorMsg))
		}
	}

	reportText := reportBuilder.String()
	fmt.Println("\n" + reportText)

	// 写入日志文件
	filename := fmt.Sprintf("monitor-log-%s.log", time.Now().Format("20060102150405"))
	err := os.WriteFile(filename, []byte(reportText), 0644)
	if err != nil {
		fmt.Printf("报表保存失败: %v\n", err)
	} else {
		fmt.Printf("\n📄 报表已保存至: %s\n", filename)
	}
}