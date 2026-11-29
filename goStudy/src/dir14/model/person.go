package model

import (
	"fmt"
)

// person 小写 私有 封装
type person struct {
	Name string
	age  int // age 小写 私有 其它包不能直接访问
}

// 定义工厂模式的函数 相当于 java 构造器
func NewPerson(name string) *person {
	return &person{
		Name: name,
	}
}

// 定义 set get 方法 对 age 字段进行封装 方法中可以加一些限制操作 却包被封装的字段的安全合理性
func (p *person) SetAge(age int) {
	if age > 0 && age < 120 {
		p.age = age
	} else {
		fmt.Println("年龄范围错误")
	}
}
func (p *person) GetAge() int {
	return p.age
}
