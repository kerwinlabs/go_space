package main

import (
	"fmt"
)
func main() {
	fmt.Println("--------map---------")

	mapDemo4()	

}

func mapDemo4(){
	a:=map[int]string{
		100:"张三",
		101:"李四",
		102:"王五",
	}
	fmt.Println("map a 长度:", len(a))
	// 遍历map
	for k, v := range a {
		fmt.Println(k, v)
	}

	// 加深难度 key:string  value: map[int]string
	b := make(map[string]map[int]string)
	b["class1"] = make(map[int]string, 3)
	b["class1"][100] = "张三"
	b["class1"][101] = "李四"
	b["class1"][102] = "王五"

	b["class2"] = make(map[int]string, 2)
	b["class2"][100] = "花花"
	b["class2"][101] = "小绿"

	// 遍历map b
	for k, v := range b {
		for k2, v2 := range v {
			fmt.Println(k, k2, v2)
		}
	}




}

func mapDemo3(){
	// 
	a:=map[int]string{
		100:"张三",
		101:"李四",
		102:"王五",
	}
	a[100] = "王二"
	a[103] = "赵六"
	fmt.Println("添加map a:", a)
	// 删除
	delete(a, 101)
	fmt.Println("删除map a:", a)

	// 判断key是否存在
	v, ok := a[200]
	fmt.Println("判断key200对应的v是否存在:", v, "ok:", ok)

	// 没有清空map的方法，需要遍历
	for k := range a {
		delete(a, k)
	}
	fmt.Println("清空map a:", a)
}


// 
func mapDemo2(){
	// size 可以省略
	var m map[int]string = make(map[int]string)
	// m的长度
	m[1] = "hello"
	fmt.Println("map len:", len(m))

	// 创建方式2
	b:=make(map[int]string)
	b[100] = "张三"
	b[101] = "李四"
	b[102] = "王五"
	fmt.Println("map b:", b)

	// 创建方式3 没有make 函数
	c:=map[int]string{
		100:"张三",
		101:"李四",
		102:"王五",
	}
	fmt.Println("map c:", c , len(c))

}

func mapDemo(){
	// 只申明不会分配内存空间
	// var m map[int]int16 
	// make 函数会分配内存空间
	var m map[int]string = make(map[int]string, 5)
	fmt.Println("map:", m)
	m[1] = "hello"
	m[4] = "pig"
	m[2] = "world"
	m[3] = "go"
	// k-v 是无序的
	m[2] = "world2"
	fmt.Println("map:", m)
}
