package main

import (
	"fmt"
)

// 闭包： 返回的匿名函数+匿名函数以外的变量
func getSum() func(int) int {
	// 匿名函数以外的变量
	// 一直在内存中 一直存在
	sum := 0
	// 匿名函数
	return func(i int) int {
		sum += i
		return sum
	}
}
func main() {

	// 调用闭包
	sum := getSum()
	fmt.Println(sum(10))
	fmt.Println(sum(20))
	fmt.Println(sum(30))

	fmt.Println("-----------------")
	fmt.Println(getSum2(0,10))
	fmt.Println(getSum2(10,20))
	fmt.Println(getSum2(30,30))
	fmt.Println("-----------------")

}

// 不使用闭包 想引用的值不可以反复使用 需要手动传入
func getSum2(sum int, i int) int {
	return sum + i
}