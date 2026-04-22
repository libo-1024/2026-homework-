package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	// 1. 定义命令行参数
	filePath := flag.String("file", "", "指定要处理的文件路径（必填）")
	operation := flag.String("operation", "", "指定操作类型: count / convert / upper（必填）")
	outputPath := flag.String("output", "", "指定输出文件路径（选填，不填则输出到控制台）")

	// 解析参数
	flag.Parse()

	// 2. 参数校验
	if *filePath == "" || *operation == "" {
		fmt.Println("❌ 错误：必须提供 -file 和 -operation 参数")
		fmt.Println("使用示例：")
		fmt.Println("  go run main.go -file input.txt -operation count")
		fmt.Println("  go run main.go -file input.txt -operation upper -output output.txt")
		os.Exit(1)
	}

	// 3. 读取文件内容
	content, err := os.ReadFile(*filePath)
	if err != nil {
		fmt.Printf("❌ 读取文件失败: %v\n", err)
		os.Exit(1)
	}
	text := string(content)
	var result string

	// 4. 根据操作类型执行逻辑
	switch *operation {
	case "count":
		// 统计文件字符数（含空格、换行）
		count := len([]rune(text))
		result = fmt.Sprintf("文件字符数: %d", count)

	case "upper":
		// 将文本转为大写
		result = strings.Map(unicode.ToUpper, text)

	case "convert":
		// 简单示例：将文本中的数字转为整数后翻倍（可按你的需求修改）
		scanner := bufio.NewScanner(strings.NewReader(text))
		var lines []string
		for scanner.Scan() {
			line := scanner.Text()
			words := strings.Fields(line)
			for i, word := range words {
				if num, err := strconv.Atoi(word); err == nil {
					words[i] = strconv.Itoa(num * 2) // 数字翻倍
				}
			}
			lines = append(lines, strings.Join(words, " "))
		}
		if err := scanner.Err(); err != nil {
			fmt.Printf("❌ 读取内容失败: %v\n", err)
			os.Exit(1)
		}
		result = strings.Join(lines, "\n")

	default:
		fmt.Printf("❌ 不支持的操作类型: %s\n", *operation)
		fmt.Println("支持的操作: count, convert, upper")
		os.Exit(1)
	}

	// 5. 输出结果
	if *outputPath != "" {
		// 写入文件
		err := os.WriteFile(*outputPath, []byte(result), 0644)
		if err != nil {
			fmt.Printf("❌ 写入文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ 操作完成，结果已写入: %s\n", *outputPath)
	} else {
		// 输出到控制台
		fmt.Println("操作结果：")
		fmt.Println(result)
	}
}