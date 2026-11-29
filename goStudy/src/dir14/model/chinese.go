package model

import (
	"fmt"
)

type Chinese struct {
	Color string
	// 首都
	Cap string
}

func (c *Chinese) Speak() {
	fmt.Println("讲中国话")
}

type Performance struct {
	Name string
	Age  int
}

type Man struct {
	Performance
	Chinese
}

// 也可以引入指针 继承
type Woman struct {
	*Performance
	*Chinese
	HairColor string
}

// 组合模式
type Child struct {
	// 起了个别名 组合的方式 这就不是继承了？
	P Performance
	C Chinese
	Length int
}

func (m *Man) ShowInfo() {
	fmt.Println("Name:", m.Name, "Age:", m.Age, "Color:", m.Color, "Cap:", m.Cap)
}

func (w *Woman) ShowInfo() {
	fmt.Println("Name:", w.Name, "Age:", w.Age, "Color:", w.Color, "Cap:", w.Cap, "HairColor:", w.HairColor)
}
