package model

import (
	"fmt"
)
// 匿名结构体
type Animal struct {
	Age int
	Weight float32
	Name string
}

// 方法
func (a *Animal) Sleep() {
	fmt.Println("Sleep:", a.Name, "在睡")
}

// 自我展示
func (a *Animal) ShowInfo() {
	fmt.Println("Animal showInfo:", a.Name, "的年龄是", a.Age, "的体重是", a.Weight)
}

type Dog struct {
	Animal
}

type Cat struct {
	Animal
	Color string
	Age int
}

func (a *Cat) ShowInfo() {
	fmt.Println("Cat showInfo:", a.Name, "的年龄是", a.Age, "的体重是", a.Weight, "的颜色是", a.Color)
}

func (c *Cat) Scratch() {
	fmt.Println("Scratch: ", c.Name, "在抓")
}

