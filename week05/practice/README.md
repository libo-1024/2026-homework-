# 切片

**`new`** 专门用来分配 值类型（struct/int/...）**并返回指针；**

**`make` 才是用来初始化**引用类型（slice/map/channel） 的。



# 等待组典型用法

```go
var wg sync.WaitGroup
wg.Add(3)
go func() { defer wg.Done(); fmt.Println("任务1") }()
go func() { defer wg.Done(); fmt.Println("任务2") }()
go func() { defer wg.Done(); fmt.Println("任务3") }()
wg.Wait() // 阻塞，直到3个任务都完成
```

### A. `sync.WaitGroup` ✅ 正确

- **核心作用**：**等待一组 Goroutine 全部完成**
- 典型用法：
  1. `Add(n)`：设置要等待的 Goroutine 数量
  2. `Done()`：每个 Goroutine 完成后调用，表示自己结束了
  3. `Wait()`：主线程阻塞，直到所有 Goroutine 都调用了 `Done()`





# 命令行工具CLI

每个go程序都是CLI！

包 os/exec