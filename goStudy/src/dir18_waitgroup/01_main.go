package main

import (
	"fmt"
	"time"
	"sync"
)

// 定义一个等待组 不需要赋值 定义即可
var wg sync.WaitGroup

// 启动多个协程
func test() {
	for i := 0; i < 5; i++ {
		go func(n int) {
			time.Sleep(time.Second)
			fmt.Println(n)
		}(i)
	}
}



func main() {

	// wg.Add(5) 如果知道总数 可以先添加计数器总数 等待子协程结束后 再减1
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			// defer wg.Done() 防止计数器减1 忘记操作
			fmt.Println(n)
			wg.Done()
		}(i)
	}

	// time.Sleep(time.Second * 3)

	// 解决主线程在子协程结束后自动结束
	// 等待计数器为0 才会继续执行
	wg.Wait()
	fmt.Println("主线程结束")
}
