package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"mime/multipart"

	"github.com/Knetic/govaluate"
	"github.com/gin-gonic/gin"
)

// CalculationResult 定义上报和响应的数据结构
type CalculationResult struct {
	FileName string `json:"file_name"`
	Success  int    `json:"success_count"`
	Failed   int    `json:"failed_count"`
	Total    int    `json:"total_count"`
}

func main() {
	// 创建 results 目录 (类似 Node.js 的 fs.mkdirSync)
	os.MkdirAll("./results", os.ModePerm)

	// 初始化 Gin 引擎 (类似 const app = express())
	r := gin.Default()

	// 限制上传大小为 8MB (类似 Express 的 body-parser 限制)
	r.MaxMultipartMemory = 8 << 20

	// 注册上传路由
	r.POST("/upload-compute", handleUploadAndCompute)

	fmt.Println("Server is running on http://localhost:8080")
	r.Run(":8080") // 监听并在 0.0.0.0:8080 上启动服务
}

func handleUploadAndCompute(c *gin.Context) {
	// 1. 解析 Multipart 表单获取多个文件
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取表单失败"})
		return
	}

	files := form.File["files"] // 获取 name="files" 的所有文件
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有上传文件"})
		return
	}

	// WaitGroup 用于等待所有协程完成 (类似 Node.js 的 Promise.all)
	var wg sync.WaitGroup
	
	// 用于收集每个文件的处理结果。使用 Channel 保证并发安全
	resultChan := make(chan CalculationResult, len(files))

	// 2 & 3. 遍历文件并开启 Goroutine 并发处理
	for _, file := range files {
		wg.Add(1) // 增加一个等待任务

		// 开启一个 Goroutine (协程) 处理单个文件
		// 注意：在闭包中传递 file 变量，防止并发时变量被覆盖
		go func(f *multipart.FileHeader) {
			defer wg.Done() // 任务完成时调用

			// 处理该文件并获取结果
			res := processFile(c, f)
			resultChan <- res // 将结果发送到管道
		}(file)
	}

	// 等待所有文件处理完毕
	wg.Wait()
	close(resultChan) // 关闭管道

	// 收集所有结果
	var finalResults []CalculationResult
	for res := range resultChan {
		finalResults = append(finalResults, res)
	}

	// 4. 上报计算结果到远程地址 (异步执行，不阻塞当前响应)
	go reportToRemote(finalResults)

	// 5. 返回 JSON 响应 (类似 res.json())
	c.JSON(http.StatusOK, gin.H{
		"message": "所有文件计算完成",
		"data":    finalResults,
	})
}

// processFile 处理单个文件的核心逻辑
func processFile(c *gin.Context, file *fileHeader) CalculationResult {
	result := CalculationResult{FileName: file.Filename}

	// 打开上传的文件
	openedFile, err := file.Open()
	if err != nil {
		log.Printf("无法打开文件: %s", file.Filename)
		return result
	}
	defer openedFile.Close()

	// 读取文件内容
	content, _ := io.ReadAll(openedFile)
	lines := strings.Split(string(content), "\n")

	var outputBuffer bytes.Buffer
	result.Total = len(lines)

	// 遍历每一行计算表达式
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 解析并计算数学表达式
		expr, err := govaluate.NewEvaluableExpression(line)
		if err != nil {
			outputBuffer.WriteString(fmt.Sprintf("%s = Error: 解析失败\n", line))
			result.Failed++
			continue
		}

		evalResult, err := expr.Evaluate(nil)
		if err != nil {
			outputBuffer.WriteString(fmt.Sprintf("%s = Error: 计算失败\n", line))
			result.Failed++
			continue
		}

		// 将正确结果写入缓冲区
		outputBuffer.WriteString(fmt.Sprintf("%s = %v\n", line, evalResult))
		result.Success++
	}

	// 3. 将结果保存到 ./results/ 目录 (类似 Node.js 的 fs.writeFileSync)
	resultPath := filepath.Join("./results", "res_"+file.Filename)
	err = os.WriteFile(resultPath, outputBuffer.Bytes(), 0644)
	if err != nil {
		log.Printf("保存结果文件失败: %s", err)
	}

	return result
}

// reportToRemote 模拟向远程服务器上报数据 (类似 Node.js 中的 axios.post)
func reportToRemote(results []CalculationResult) {
	remoteURL := "https://jsonplaceholder.typicode.com/posts" // 这里用一个公共 API 模拟远程地址
//https://365.kdocs.cn/office/d/479198707111?share_id=Q0BksATUqxYRUB&from=koa&R=L1MvNA==
	jsonData, err := json.Marshal(results)
	if err != nil {
		log.Println("JSON序列化失败", err)
		return
	}

	// 发起 HTTP POST 请求
	resp, err := http.Post(remoteURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("上报结果失败:", err)
		return
	}
	defer resp.Body.Close()

	log.Printf("成功上报 %d 个文件的结果，远程状态码: %d\n", len(results), resp.StatusCode)
}

// 为了简化代码展示，这里用了一个自定义别名，实际中它是 *multipart.FileHeader
type fileHeader = multipart.FileHeader 
// 注意：如果直接复制，请在 import 中加入 ""，并将上面的 f *multipart.FileHeader 改为 f *multipart.FileHeader。