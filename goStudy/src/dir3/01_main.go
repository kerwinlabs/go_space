package main

import (
	"fmt"
)

func main() {
	fmt.Println("hello world")
	var c1 byte = 'a' // 一个字节只能表示前255个字符，超过255会报错
	var c2 byte = 'B'
	// var c3 byte = '中' 会报错
	var c3 int = '中'
	// unicode字符集  utf-8是unicode的其中一种编码方案
	fmt.Println(c1,c2,c3)
	// 输出字符需要格式化，否则输出的是unicode编码值
	fmt.Printf("c1的值是%c\n",c1)
	fmt.Printf("c2的值是%c\n",c2)
	fmt.Printf("c3的值是%c\n",c3)

}
