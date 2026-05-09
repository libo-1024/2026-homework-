# 服务健康探测器

- 学校：华中师范大学
- 姓名：李博
- 学号：2023213144

---

## 完成功能清单

- 动态配置：读取`config.json`文件定义多个监控目标
- 命令解析：定义了3个参数指针，用户外部传入赋值
- 并发探测：根据监控目标个数，并行启动所有探测任务
- 数据流转与结果聚合：使用通道和切片，安全地收集存储结果
- 报表生成与分析：根据结果分析探测情况，并保存到本地

## 实现过程

### 主函数

大体思路（从数据流的角度）：命令参数与配置解析---并发探测 ---结果聚合与生成报表

- 1.1 定义参数指针，主函数运行解析函数，实现外部赋值

```go
// 1.1 定义命令行参数
var (
	configPath = flag.String("config", "config.json", "指定配置文件的路径")
	timeout    = flag.Int("timeout", 3, "单次测试超时时间（秒）")
	verbose    = flag.Bool("v", false, "开启详细模式")
)
```



- 1.2 根据第一个参数指针读取文件，成功后转化为结构体**（利用结构体标签Tag）**，赋值给结构体切片

```go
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
```

- 2.1 遍历探测目标切片，调度`go`协程

  ```go
  	//2.2 循环分发出go协程
  	for _, t := range targets {
  		wg.Add(1)
  		go goWithRetry(t, &wg, resultsChan)
  	}
  
  ```

- 2.2 调度协程之前的准备工作：用于管理协程的等待组，用于并发场景下存结果的通道

  ```go
  //2.1初始化并发控制组件 ：等待组、带缓冲的通道
  	var wg sync.WaitGroup
  	resultsChan := make(chan Result, len(targets))
  
  ```

- 2.3 编写go协程的核心业务逻辑：重试+探测

```go
// 2.2.1 协程 重试+详细模式 核心逻辑
func goWithRetry(t Target, wg *sync.WaitGroup, ch chan<- Result) {
	defer wg.Done()
	// 展示并发性能
	time.Sleep(1 * time.Second)
	maxAttempts := t.RetryCount
	var res Result
	for i := 1; i <= maxAttempts; i++ {
		// 因为有重试 ,再次封装探查逻辑
		res = Detect(t) //*** 封装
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

```

- 2.4 TCP与HTTP探查逻辑,带超时逻辑 ： 创建超时控制器`ctx`，创建拨号器或服务器时作为参数传入，根据`protocol`字段进入不同`case`，`tcl`较为简单，只用测试是否连接即可；`http` 需要创建请求，发送请求，读取响应内容来判断。

  ```go
  // 2.2.2 协程 网络探测逻辑（简要）
  var Detect = func(t Target) Result { //更改为函数变量 方便单元测试时写假Detect，最后还原
      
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
  ```

- 3.1 数据聚合：使用切片`append`方法 从通道取结果添加到`[]results`

  ```go
  var results []Result
  	for r := range resultsChan {
  		results = append(results, r)
  	}
  ```

- 3.2 生成报表函数 : 创建`strings.Builder`类型的字符串拼接容器，使用`WriteString 、Sprintf` 方法拼接报告文本，`os.WriteFile`输出到本地

  ```go
  // 3.1 制作报表（简要版）
  func do_Table(results []Result, totalTime time.Duration) {
  	// 高效字符串拼接工具
  	var sb strings.Builder
      
  	sb.WriteString("================ 监控检测汇总报告 ================\n")
  
      //寻找最差目标
  	for i, r := range results {
  		if r.Success {
  			success++
  		}
  		if r.Success && (worstTask == nil || r.ResponseTime > worstTask.ResponseTime) {
  			worstTask = &results[i]
  		}
  	}
  
  	reportText := sb.String()
  	//写入本地文件
  	filename := fmt.Sprintf("monitor_log_%s.log", time.Now().Format("2006-01-02-15-04-05"))
  	err := os.WriteFile(filename, []byte(reportText), 0644)
  	if err != nil {
  		fmt.Printf("报表保存失败: %v\n", err)
  	} else {
  		fmt.Printf("\n📄 报表已保存至: %s\n", filename)
  	}
  
  }
  
  ```

  ### 总结：

  `main`:

  解析字符参数 -- 初始化并发组件---循环分发go协程 ---等待任务完成并关闭通道 ---制作报表
  重难点： 重试逻辑 、网络探测

## 控制台输出

![image-20260422105345950](./assets/image-20260422105345950.png)

---

### 单元测试

测试三个函数：核心探测逻辑、重试逻辑、报表生成逻辑

- 网络探测逻辑 (Detect)： 使用Mock服务器，不直接连接外网，规避网络环境问题。可人为设置请求时间和响应内容+表驱动测试，覆盖各种边界条件

```go
// 1. 测试网络探测逻辑 (Detect)
func TestDetect(t *testing.T) {
    // 启动一个本地的 HTTP Mock 服务器   
	
	tests := []struct {
		name     string
		target   Target
		wantSucc bool
	}{
		{"HTTP 200 成功", Target{Protocol: "http", Addr: httpServer.URL + "/hello", Expect: "200 OK"}, true},
		{"HTTP 内容匹配成功", Target{Protocol: "http", Addr: httpServer.URL + "/hello", Expect: "Go Test"}, true},
		{"HTTP 内容匹配失败", Target{Protocol: "http", Addr: httpServer.URL + "/hello", Expect: "Python"}, false},
		{"HTTP 超时失败", Target{Protocol: "http", Addr: httpServer.URL + "/timeout", Expect: "200 OK"}, false},
		{"TCP 连接成功", Target{Protocol: "tcp", Addr: tcpListener.Addr().String(), Expect: "Connected"}, true},
		{"协议不支持", Target{Protocol: "ftp", Addr: "ftp://localhost", Expect: "200 OK"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Detect(tt.target)// 调用测试
			if res.Success != tt.wantSucc {
				t.Errorf("期望 Success=%v, 但得到 %v, 错误信息: %s", tt.wantSucc, res.Success, res.ErrorMes)
			}
		})
	}
}


```

- 重试逻辑(TestGoWithRetry)：既然只关心有没有重试，就不必要真的请求网络，使用了函数变量，定义了伪造Detect，简化不必要流程

  ```go
  func TestGoWithRetry(t *testing.T) {
  	// 1. 记录 Detect 被调用了几次
  	callCount := 0
  
  	// 2. 保存原来的 Detect，测试完恢复
  	oldDetect := Detect
  	defer func() { Detect = oldDetect }()
  
  	// 3. 伪造 Detect：每次都失败，并且计数
  	Detect = func(t Target) Result {
  		callCount++ // 每次调用都 +1
  		return Result{Success: false} // 永远失败,触发重试
  	}
  
  	// 4. 构造任务：最大重试次数为3
  	target := Target{
  		Name:       "测试重试",
  		RetryCount: 3,  
  	}
  
  	// 5. 调用重试函数
  	var wg sync.WaitGroup
  	ch := make(chan Result, 1)
  	wg.Add(1)
  	go goWithRetry(target, &wg, ch)
  	wg.Wait()
  	close(ch)
  
  	// 6. 核心断言：是不是执行了 3 次
  	if callCount != 3 {
  		t.Errorf("期望执行 3 次，实际执行了 %d 次", callCount)
  	}
  
  ```

- 报表生成（do_Table):使用假数据切片，比较执行前后目录有没有增加log文件

  ```go
  // 3. 测试报表生成逻辑 (do_Table)
  func TestDoTable(t *testing.T) {
  	// 构造假数据
  	mockResults := []Result{
  		{Target: Target{Name: "任务A", Addr: "A"}, Success: true, ResponseTime: 100 * time.Millisecond},
  		{Target: Target{Name: "任务B", Addr: "B"}, Success: false, ResponseTime: 50 * time.Millisecond, ErrorMes: "错误原因：设置了模拟失败"},
  	}
  
  	// 测试前：先获取所有 .log 文件
  	before, _ := filepath.Glob("*.log")
  
  	// 执行函数
  	do_Table(mockResults, 150*time.Millisecond)
  
  	// 测试后：再获取
  	after, _ := filepath.Glob("*.log")
  
  	// 检查是否多了文件
  	if len(after) <= len(before) {
  		t.Fatal("没有生成日志文件")
  	}
  
  	// 清理测试产生的文件
  	for _, f := range after {
  		os.Remove(f)
  	}
  }
  ```


  ### 运行结果

  ![image-20260425145527185](./assets/image-20260425145527185.png)

### 遇到的问题

不清楚协程、等待组、通道的协作关系，不理解不清楚协程异步特性
```go
	//2.2 循环分发出go协程
	for _, t := range targets {
		wg.Add(1)
		go goWithRetry(t, &wg, resultsChan)
	}

	//2.3 等待任务完成并关闭通道
	//启动一个后台协程专门等 WaitGroup，如果用普通函数，那会导致后面通道关闭了才去读
	go func() {
		wg.Wait()
		close(resultsChan)

	}() //定义一个匿名函数 并立即调用

	//3.1聚合结果 准备报表
	var results []Result
	for r := range resultsChan {// 通道关闭 循环结束
		results = append(results, r)
	}
	//3.2 报表生成
	do_Table(results, time.Since(startTime))
```



### 解决方式

1. 理解 `go` 关键字作用：函数前加 `go` 即开启独立协程，异步并发执行；
2. 引入 `sync.WaitGroup`：通过 `Add()` 计数、`Done()` 减计数、`Wait()` 阻塞等待；
3. 用等待组统一管控所有子协程生命周期，保证任务执行完毕再结束程序。
