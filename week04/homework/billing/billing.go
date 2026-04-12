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

var consumption float64 = 0.0
var use_time string = "00:00"

// 初始化函数，读取用户输入
func init() {
	fmt.Println("请输入用电量：")
	fmt.Scanln(&consumption)
	fmt.Println("请输入用电时间：")
	fmt.Scanln(&use_time)
}

//解析输入时间,返回小时数

func parse_time(tm string) int {
	layout := "15:04"
	t, err := time.Parse(layout, tm)
	if err != nil {
		fmt.Println("时间格式错误，请重新输入")
		return 0
	}
	return t.Hour()

}

// 先算总价，再根据用电时间乘以调节因子
func calculate_price() float64 {
	bill := 0.0
	if consumption <= Threshold1 {
		bill = consumption * Price1
	} else if consumption <= Threshold2 {
		bill = Threshold1*Price1 + (consumption-Threshold1)*Price2
	} else {
		bill = Threshold1*Price1 + (Threshold2-Threshold1)*Price2 + (consumption-Threshold2)*Price3
	}

	hour := parse_time(use_time)
	if hour > 8 && hour < 20 {
		bill *= 1.1
	} else {
		bill *= 0.8
	}
	return bill

}
func main() {
	var bill float64 = calculate_price()

	fmt.Println("===账单明细===")
	fmt.Printf("当前用电量：%.2f度\n", consumption)
	fmt.Printf("用电时段：%s\n", use_time)
	fmt.Printf("最终电费：%.2f元\n", bill)

}
