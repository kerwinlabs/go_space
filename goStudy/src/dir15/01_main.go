package main

import (
	"fmt"
)
// 接口
type Person interface {
	sayHello()

	// 如果接口还有其它接口 那么多态的使用 接口接收一个实现类 检测到实现类没有实现所有接口方法 编译就不通过
	// showInfo()

}
// 实现类
type Chinese struct {
}
// 实现接口的方法 为什么这里不能用指针类型 ？ 因为接口是值类型 而指针类型是引用类型
func (c Chinese) sayHello() {
	fmt.Println("你好")
}
// 英语
type English struct {
}

func (e English) sayHello() {
	fmt.Println("Hello")
}

// 函数 用来各国人打招呼的函数 接收具备sayheelo接口能力的变量
func hi(s Person) {
	s.sayHello()
}


func demo01() {
	c:=Chinese{}
	hi(c)
	e:=English{}
	hi(e)
}

func main() {
	fmt.Println("--------接口---------")
	demo01()

}
