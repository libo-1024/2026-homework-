package server

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"cal-server/calculator"
)

type ReportPayload struct {
	Username   string `json:"username"`
	UUID       string `json:"uuid"`
	ReqStart   int64  `json:"req_start"`
	ReqEnd     int64  `json:"req_end"`
	Details    string `json:"details"`
	SumList    string `json:"sum_list"`
	TotalCount int    `json:"total_count"`
	MD5        string `json:"md5"`
}

type CalculateResponse struct {
	ReqStart   int64             `json:"req_start"`
	ReqEnd     int64             `json:"req_end"`
	Details    map[string]string `json:"details"`
	SumList    string            `json:"sum_list"`
	TotalCount int               `json:"total_count"`
	ResultFile string            `json:"result_file"`
}

type ListResponse struct {
	Files []string `json:"files"`
}

func InitRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/api/calculate", CalculateHandler)
	r.GET("/api/result/list", ListResultHandler)
	r.GET("/api/result/detail", DetailResultHandler)

	return r
}

func CalculateHandler(c *gin.Context) {
	reqStart := time.Now().UnixMilli()

	username := c.PostForm("username")
	uuid := c.PostForm("uuid")

	if username == "" || uuid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and uuid are required"})
		return
	}

	files, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse multipart form"})
		return
	}

	fileHeaders := files.File["files"]
	if len(fileHeaders) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no files uploaded"})
		return
	}

	var wg sync.WaitGroup
	results := make(map[string][]string)
	sums := make(map[string]int)
	fileContents := make(map[string]string) // 新增：保存原始文件内容
	var mu sync.Mutex

	for _, fh := range fileHeaders {
		wg.Add(1)
		go func(fh *multipart.FileHeader) {
			defer wg.Done()

			file, err := fh.Open()
			if err != nil {
				return
			}
			defer file.Close()

			content, err := io.ReadAll(file)
			if err != nil {
				return
			}

			fileResults, values := calculator.CalculateFileContent(string(content))
			sum := calculator.SumValues(values)

			mu.Lock()
			results[fh.Filename] = fileResults
			sums[fh.Filename] = sum
			fileContents[fh.Filename] = string(content) // 保存原始内容
			mu.Unlock()
		}(fh)
	}

	wg.Wait()

	fmt.Printf("After Wait: results size=%d, fileContents size=%d\n", len(results), len(fileContents))
	for k, v := range fileContents {
		fmt.Printf("fileContents[%s] = %d bytes\n", k, len(v))
	}

	reqEnd := time.Now().UnixMilli()

	details := make(map[string]string)
	for filename, resultList := range results {
		details[filename] = strings.Join(resultList, ",")
	}

	filenames := make([]string, 0, len(details))
	for name := range details {
		filenames = append(filenames, name)
	}
	sort.Strings(filenames)

	var sumList []string
	totalCount := 0
	for _, name := range filenames {
		sumList = append(sumList, strconv.Itoa(sums[name]))
		totalCount += len(results[name])
	}

	detailsJSON, _ := json.Marshal(details)
	detailsStr := string(detailsJSON)

	md5Hash := md5.Sum([]byte(detailsStr))
	md5Str := hex.EncodeToString(md5Hash[:])

	resultFileName := fmt.Sprintf("result_%d.txt", reqStart)
	resultFilePath := filepath.Join("results", resultFileName)

	os.MkdirAll("results", os.ModePerm)

	var resultContent strings.Builder
	filenamesFromResults := make([]string, 0, len(results))
	for name := range results {
		filenamesFromResults = append(filenamesFromResults, name)
	}
	sort.Strings(filenamesFromResults)

	for _, name := range filenamesFromResults {
		fileContent, ok := fileContents[name]
		if !ok || fileContent == "" {
			fmt.Printf("Warning: fileContent not found for %s\n", name)
			continue
		}
		lines := strings.Split(fileContent, "\n")
		resultsForFile := results[name]
		for i, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if i < len(resultsForFile) {
				resultContent.WriteString(fmt.Sprintf("%s=%s\n", line, resultsForFile[i]))
			}
		}
	}

	fmt.Printf("Result content length: %d\n", resultContent.Len())

	os.WriteFile(resultFilePath, []byte(resultContent.String()), 0644)

	go func() {
		fmt.Printf("Starting report to remote...\n")
		err := reportToRemote(username, uuid, reqStart, reqEnd, detailsStr, strings.Join(sumList, ","), totalCount, md5Str)
		if err != nil {
			fmt.Printf("Report failed: %v\n", err)
		} else {
			fmt.Printf("Report succeeded!\n")
		}
	}()

	response := CalculateResponse{
		ReqStart:   reqStart,
		ReqEnd:     reqEnd,
		Details:    details,
		SumList:    strings.Join(sumList, ","),
		TotalCount: totalCount,
		ResultFile: resultFileName,
	}

	c.JSON(http.StatusOK, response)
}

func ListResultHandler(c *gin.Context) {
	files, err := filepath.Glob("results/result_*.txt")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list results"})
		return
	}

	var filenames []string
	for _, f := range files {
		filenames = append(filenames, filepath.Base(f))
	}

	sort.Strings(filenames)

	c.JSON(http.StatusOK, ListResponse{Files: filenames})
}

func DetailResultHandler(c *gin.Context) {
	fileid := c.Query("fileid")
	download := c.Query("download")

	if fileid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fileid is required"})
		return
	}

	filePath := filepath.Join("results", fileid)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	if download == "1" {
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileid))
		c.Header("Content-Type", "text/plain")
		c.Data(http.StatusOK, "text/plain", content)
	} else {
		c.String(http.StatusOK, string(content))
	}
}

func reportToRemote(username, uuid string, reqStart, reqEnd int64, details, sumList string, totalCount int, md5 string) error {
	fmt.Printf("reportToRemote called with: username=%s, uuid=%s\n", username, uuid)

	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Warning: failed to load env: %v\n", err)
	}

	reportURL := os.Getenv("REPORT_URL")
	fmt.Printf("REPORT_URL: '%s'\n", reportURL)

	if reportURL == "" {
		return fmt.Errorf("REPORT_URL not set")
	}

	payload := ReportPayload{
		Username:   username,
		UUID:       uuid,
		ReqStart:   reqStart,
		ReqEnd:     reqEnd,
		Details:    details,
		SumList:    sumList,
		TotalCount: totalCount,
		MD5:        md5,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %v", err)
	}

	fmt.Printf("Sending report to %s...\n", reportURL)
	fmt.Printf("Payload: %s\n", string(jsonData))

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Post(reportURL, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to post: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Response status: %d\n", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %v", err)
	}
	fmt.Printf("Response body: %s\n", string(body))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("report returned status %d", resp.StatusCode)
	}

	return nil
}
