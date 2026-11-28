package main

import (
	"fmt"
)

func main() {
	fmt.Println("hello world")

	// 浮点数
	var num1 float32 = 3.14
	var num2 float32 = -3.14
	var num3 float32 = 314e2
	var num4 float32 = 314e-2
	fmt.Println(num1,num2,num3,num4)
	// 
	var num6 float32 = 3.140030234030 // 32会丢失精度
	var num7 float64 = 3.140030234030// 64不会丢失精度
	var num8 = 3.333843949344 // 默认类型 float64
	fmt.Println(num6,num7,num8)
	fmt.Printf("num8的类型是%T\n",num8)

}
