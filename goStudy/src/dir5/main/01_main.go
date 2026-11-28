package main

import (
	"fmt"
	"goStudy/src/dir5"
	utils "goStudy/src/dir5/myutils"
)

func main() {
	fmt.Println(dir5.PI)
	fmt.Println(utils.PI2)
	a := 1
	a++ // 只能单独操作 不能参与到运算中；只能放在变量后面 不能放在变量前面 跟Java不同
	fmt.Println(a)
	fmt.Println(10 / 3)
	fmt.Println(10.0 / 3)

	var score int = 89
	switch score/10 {
	case 9:
		fmt.Println("A")
	case 8:
		fmt.Println("B")
	case 7:
		fmt.Println("C")
	case 6:
		fmt.Println("D")
	default:
		fmt.Println("E")
	}

	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	j:=0
	for j<3{
		fmt.Println("hello world")
		j++
	}

	// 死循环 
	// for{
	// 	fmt.Println("hello world")
	// }

	// range 对字符串进行遍历
	str :="hello world"
	for i,v:= range str{
		fmt.Printf("%d-%c \n",i,v)
	}

}
