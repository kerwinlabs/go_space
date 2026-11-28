package main

import (
	"fmt"
)
func main() {
	fmt.Println("---------切片：引用类型--------")
	// 定义数组
	var nums [6]int16 = [6]int16{1, 2, 3, 4, 5, 6}
	// 不写长度
	var slice []int16 = nums[1:4]
	fmt.Println("切片:", slice)
	

	

}
