package main

import (
	"fmt"
	"strconv"
	"time"
)


func test() {
	// 输出10次hello golang
	for i := 0; i < 10; i++ {
		// 拼接 i 到字符串中
		fmt.Println("hello golang + ", strconv.Itoa(i))
		// 每次输出后 等待1秒
		time.Sleep(time.Second)
	}
}



func main() {

	// 开启协程 执行 test 函数 go 关键字
	go test()

	go func() {
		fmt.Println("匿名函数协程")
	}()

		// 协程
	// 当前是主线程 输出10次 hello kk
	for i := 0; i < 10; i++ {
		fmt.Println("hello kk + ", strconv.Itoa(i))
		// 每次输出后 等待1秒
		time.Sleep(time.Second)
	}
	

}
