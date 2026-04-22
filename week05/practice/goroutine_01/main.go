package main

import (
	"fmt"
	"sync"
	"time"
)

// worker 处理切片的某一部分，计算平方和并将结果发送到通道
func worker(chunk []int, resultChan chan<- int, wg *sync.WaitGroup) {
	// defer 确保协程退出前一定会调用 wg.Done() 减少计数器
	defer wg.Done()
	
	sum := 0
	for _, val := range chunk {
		sum += val * val
	}
	
	// 按照题目要求：每个协程计算完后休眠 5 毫秒
	time.Sleep(time.Millisecond * 5)
	
	// 将局部结果写入通道
	resultChan <- sum
}

// calculateWithGoroutines 是核心的并发控制逻辑
func calculateWithGoroutines(nums []int, numRoutines int) int {
	var wg sync.WaitGroup
	// 创建一个带缓冲的通道，容量等于协程数，防止阻塞
	resultChan := make(chan int, numRoutines)

	// 计算每个协程需要处理的块大小
	chunkSize := len(nums) / numRoutines

	for i := 0; i < numRoutines; i++ {
		start := i * chunkSize
		end := start + chunkSize
		// 处理无法整除时的边界情况
		if i == numRoutines-1 {
			end = len(nums)
		}

		wg.Add(1) // 启动协程前，等待组加1
		go worker(nums[start:end], resultChan, &wg)
	}

	// 启动一个独立的后台协程来等待所有 worker 结束
	// 结束后关闭通道，通知下方的 for range 循环可以退出了
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 汇总所有协程的结果
	totalSum := 0
	for partialSum := range resultChan {
		totalSum += partialSum
	}

	return totalSum
}

func main() {
	// 初始化切片: 长度 10000, 值从 0 到 9999
	nums := make([]int, 10000)
	for i := 0; i < 10000; i++ {
		nums[i] = i
	}

	// 任务 1: 开启 10000 个协程计算 (每个协程处理 1 个元素)
	fmt.Println("开始执行 10000 个协程的任务...")
	start1 := time.Now()
	sum1 := calculateWithGoroutines(nums, 10000)
	fmt.Printf("结果: %d, 耗时: %v\n\n", sum1, time.Since(start1))

	// 任务 2: 开启 10 个协程计算 (每个协程处理 1000 个元素)
	fmt.Println("开始执行 10 个协程的任务...")
	start2 := time.Now()
	sum2 := calculateWithGoroutines(nums, 10)
	fmt.Printf("结果: %d, 耗时: %v\n", sum2, time.Since(start2))
}