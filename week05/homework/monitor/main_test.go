package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// init 函数会在测试运行前自动执行，用于初始化全局指针变量
func init() {
	// 因为测试时不执行 main() 中的 flag.Parse()，这里手动为全局参数赋默认值
	*timeout = 3
	*verbose = true
}

// 1. 测试网络探测逻辑 (Detect)
func TestDetect(t *testing.T) {
	// 启动一个本地的 HTTP Mock 服务器
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/timeout") {
			time.Sleep(3 * time.Second) // 故意制造超时
			return
		}
		if strings.Contains(r.URL.Path, "/hello") {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Hello Go Test"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer httpServer.Close()

	// 启动一个本地的 TCP Mock 服务器
	tcpListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("无法启动 TCP 监听: %v", err)
	}
	defer tcpListener.Close()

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
			res := Detect(tt.target) // 调用测试
			if res.Success != tt.wantSucc {
				t.Errorf("期望 Success=%v, 但得到 %v, 错误信息: %s", tt.wantSucc, res.Success, res.ErrorMes)
			}
		})
	}
}

// 2. 测试协程与重试逻辑 (goWithRetry)
// 测试：到底有没有执行对应次数
func TestGoWithRetry(t *testing.T) {
	// 1. 记录 Detect 被调用了几次
	callCount := 0

	// 2. 保存原来的 Detect，测试完恢复
	oldDetect := Detect
	defer func() { Detect = oldDetect }()

	// 3. 伪造 Detect：每次都失败，并且计数
	Detect = func(t Target) Result {
		callCount++                   // 每次调用都 +1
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
}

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
