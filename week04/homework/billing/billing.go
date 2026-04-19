package main

import (
	"fmt"
	"time"
)

// 梯度阈值和单价
const (
	Threshold1 = 200.0
	Threshold2 = 400.0
	Price1     = 0.5
	Price2     = 0.8
	Price3     = 1.2
)

// init() 函数用于系统初始化，打印版本和时间
func init() {
	fmt.Println("计费规则版本号：v1.0.1")
	// 使用 Go 特有的 2006-01-02 15:04:05 模板格式化当前时间
	fmt.Printf("系统初始化时间：%s\n\n", time.Now().Format("2006-01-02 15:04:05"))
}

// 解析输入时间,返回小时数
func parseTime(tm string) int {
	layout := "15:04"
	t, err := time.Parse(layout, tm)
	if err != nil {
		fmt.Println("时间格式错误，按 0 点计算")
		return 0
	}
	return t.Hour()
}

// 先算总价，再根据用电时间乘以调节因子
func calculatePrice(consumption float64, useTime string) float64 {
	bill := 0.0
	if consumption <= Threshold1 {
		bill = consumption * Price1
	} else if consumption <= Threshold2 {
		bill = Threshold1*Price1 + (consumption-Threshold1)*Price2
	} else {
		bill = Threshold1*Price1 + (Threshold2-Threshold1)*Price2 + (consumption-Threshold2)*Price3
	}

	hour := parseTime(useTime)
	// 按照 8:00-22:00 的区间判定
	if hour >= 8 && hour < 22 {
		bill *= 1.1 // 高峰增加 10%
	} else {
		bill *= 0.8 // 低谷减少 20%
	}
	return bill
}

// 引导输入的函数
func getUserInput() (float64, string) {
	var c float64
	var t string
	fmt.Print("请输入用电量：")
	fmt.Scanln(&c)
	fmt.Print("请输入用电时间：")
	fmt.Scanln(&t)
	return c, t
}

func main() {
	consumption, useTime := getUserInput()
	bill := calculatePrice(consumption, useTime)

	fmt.Println("\n===账单明细===")
	fmt.Printf("当前用电量：%.2f度\n", consumption)
	fmt.Printf("用电时段：%s\n", useTime)
	fmt.Printf("最终电费：%.2f元\n", bill)
}