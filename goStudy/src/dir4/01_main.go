package main

import (
	"fmt"
)

func main() {

	var n1 int8 = 100
	var n1ptr *int8 = &n1
	fmt.Println(n1ptr) // 0x38152101e0ca
	// 通过指针访问变量的值
	fmt.Println(*n1ptr) // 100
	// 指针是变量的内存地址
	// 指针的值也有内存地址
	fmt.Println(&n1ptr) // 0x38152100e058

	var 地址 string = "中国 北京"
	var 地址ptr *string = &地址
	fmt.Println(地址ptr) 
	fmt.Println(*地址ptr)
	fmt.Println(&地址ptr) 


}
