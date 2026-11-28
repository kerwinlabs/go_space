package main

import (
	"fmt"
	"unsafe"
)
// 单行注释 command+/
/* abc */
// 多行注释，opt+shift+a

var (
	m1 = 10
	m2 = "world"
)
var m3  = 1.1



func main() {
	var a int = 10
	fmt.Println(a)

	var b string = "hello world"
	fmt.Println(b)

	var c bool
	fmt.Println(c) // 有默认值 false

	var d = 3.134
	fmt.Println(d) // 自动类型推断

	e := 100
	fmt.Println(e) // 省略var 不能省略：

	fmt.Println("-------------声明多变量--------------")

	var n1,n2,n3 int
	fmt.Println(n1,n2,n3)

	var n4,n5,n6 = 1,"hello",true
	fmt.Println(n4,n5,n6)

	n7,n8 := 100,true
	fmt.Println(n7,n8)

	fmt.Println("-------------全局变量打印--------------")
	fmt.Println(m1,m2,m3)
	fmt.Println("-------------默认类型推断 空间大小占用--------------")
	var n9 = 2
	fmt.Printf("n9的类型是%T\n",n9)
	fmt.Println("n9占用的字节数",unsafe.Sizeof(n9))
}


/*
	
int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 bool
byte string

指针
数组
结构体
管道
函数
切片
接口
map
ui'y

*/
