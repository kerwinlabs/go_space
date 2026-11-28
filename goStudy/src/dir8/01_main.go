package main

import (
	"fmt"
)
// defer 不立即执行 将defer后语句压入栈 继续执行defer后语句 继续执行后面语句
func main() {
	fmt.Println("-----------------")
	fmt.Println(add(10, 20))

}

func add(a int, b int) int {
	// 函数执行完毕再取出执行defer后语句 先进后出
	defer fmt.Println("add")
	defer fmt.Println(a, b)
	// defer栈中a b 为10 20, 不会因为a b 变化而改变
	a+=10
	b+=10
	var sum int = a + b
	return sum
}

// defer 应用场景
// 比如像关闭某个资源 在使用的时候随手defer关闭, 因为defer有延迟执行机制 所以用完随手写了关闭 比较省心 省事 防止忘记关闭资源
