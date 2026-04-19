package main

import (
	"math"
	"testing"
)

func TestCalculatePrice(t *testing.T) {
	// 利用结构体切片定义“测试用例表”
	tests := []struct {
		name        string  // 测试用例名称
		consumption float64 // 输入：用电量
		useTime     string  // 输入：时间
		want        float64 // 期望输出：电费
	}{
		{"第一档高峰", 100, "14:00", 55.0},         // 100*0.5 * 1.1 = 55
		{"第一档低谷", 100, "23:00", 40.0},         // 100*0.5 * 0.8 = 40
		{"第二档高峰", 300, "10:00", 198.0},        // (200*0.5 + 100*0.8) * 1.1 = 198
		{"第三档高峰", 900, "15:32", 946.0},        // (200*0.5 + 200*0.8 + 500*1.2) * 1.1 = 946
		{"时间解析错误默认为0点", 100, "invalid", 40.0}, // 100*0.5 * 0.8 = 40
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculatePrice(tt.consumption, tt.useTime)
			// 浮点数相等性陷阱
			if math.Abs(got-tt.want) > 1e-9 { // 只要偏差超过 0.000000001 就报错
				t.Errorf("%s: calculatePrice() = %v, 想要 %v", tt.name, got, tt.want)
			}
		})
	}
}
