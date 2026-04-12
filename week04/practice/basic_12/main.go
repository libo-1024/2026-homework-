package main

import (
	"fmt"
)

func main() {
	var num1, num2 float64
	var operator string
	fmt.Print("输入第一个数字: ")
	fmt.Scan(&num1)

	fmt.Print("请输入运算符：")
	fmt.Scan(&operator)
	fmt.Print("输入第二个数字: ")
	fmt.Scan(&num2)
	switch operator {
	case "+":
		fmt.Printf("%.2f+%.2f=%.2f", num1, num2, num1+num2)
	case "-":
		fmt.Printf("%.2f-%.2f=%.2f", num1, num2, num1-num2)
	case "*":
		fmt.Printf("%.2f*%.2f=%.2f", num1, num2, num1*num2)
	case "/":
		if num2 == 0 {
			fmt.Println("除数不能为0")
		} else {
			fmt.Printf("%.2f+%.2f=%.2f", num1, num2, num1/num2)
		}

	default:
		fmt.Println("输入的运算符不正确")
	}

}