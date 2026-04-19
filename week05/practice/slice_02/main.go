package main

import (
	"fmt"
)

func main() {
	slice1 := []int{1, 2, 3, 4}
	slice2 := []int{3, 4, 5, 6}
	conbinedSlice := append(slice1, slice2...)
	fmt.Println("拼接后：", conbinedSlice)

	//去重
	uniqueSlices := []int{}
	for _, value := range conbinedSlice {
		exit := false

		for _, v := range uniqueSlices {
			if value == v {
				exit = true
				break
			}

		}
		if !exit {
			uniqueSlices = append(uniqueSlices, value)
		}
	}
	fmt.Println("去重后：", uniqueSlices)

}
