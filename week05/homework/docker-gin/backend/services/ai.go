package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// AIResult 定义 AI 返回的数据结构
type AIResult struct {
	Definition string   `json:"definition"`
	Examples   []string `json:"examples"`
}

// FetchWordFromAI 根据 provider 调用不同的 AI 大模型
func FetchWordFromAI(word string, provider string) (*AIResult, error) {
	// 1. 动态变量准备
	var apiUrl string
	var apiKey string
	var modelName string

	// 2. 根据前端传入的 provider 决定走哪家厂商
	switch provider {
	case "qwen": // 通义千问
		apiUrl = "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions" // 阿里云的兼容模式接口
		apiKey = os.Getenv("ALIYUN_API_KEY")
		modelName = "qwen-plus" // 通义千问的主力模型，也可以用 qwen-turbo(更便宜/快)
	case "deepseek": // DeepSeek
		apiUrl = "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"
		apiKey = os.Getenv("ALIYUN_API_KEY")
		modelName = "deepseek-v3"
	default:
		return nil, fmt.Errorf("不支持的 AI 模型提供商: %s，请检查前端下拉框传值", provider)
	}

	if apiKey == "" {
		return nil, fmt.Errorf("服务器未配置 %s 的 API Key", provider)
	}

	// 3. 构造让 AI 返回严格 JSON 的提示词 (Prompt)
	prompt := fmt.Sprintf(`请解释英文单词 "%s"。
严格要求：返回的内容必须是一段纯 JSON 格式的数据，不要有任何 Markdown 标记，不要解释。
JSON 格式如下：
{
  "definition": "中文释义",
  "examples": ["例句1及中文翻译", "例句2及中文翻译", "例句3及中文翻译"]
}`, word)

	// 4. 构造 OpenAI 兼容的请求体 (通义千问和 DeepSeek 兼容模式都吃这一套)
	reqBody := map[string]interface{}{
		"model": modelName, // 动态使用上方的 modelName
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"}, // 强制约束输出 JSON
	}
	jsonData, _ := json.Marshal(reqBody)

	// 5. 发起 HTTP POST 请求
	req, _ := http.NewRequest("POST", apiUrl, bytes.NewBuffer(jsonData)) // 动态使用 apiUrl
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey) // 动态使用 apiKey

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// 6. 解析标准兼容模式返回的结果
	var aiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &aiResp); err != nil || len(aiResp.Choices) == 0 {
		return nil, fmt.Errorf("AI 接口返回格式异常, 原始返回: %s", string(body))
	}

	// 7. 提取出我们要的业务 JSON
	contentStr := aiResp.Choices[0].Message.Content
	var result AIResult
	if err := json.Unmarshal([]byte(contentStr), &result); err != nil {
		return nil, fmt.Errorf("无法将 AI 的回答解析为单词 JSON 结构: %v", err)
	}

	return &result, nil
}