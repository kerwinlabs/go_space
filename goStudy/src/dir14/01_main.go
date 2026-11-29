package main

import (
	"fmt"
	"goStudy/src/dir14/model"
)

func main() {
	fmt.Println("-----------------")
	// objDemo1()
	// objDemo2()
	// objDemo3()
	// objDemo5()
	objDemo4()

}

// ----------------- 多继承
// go是支持多继承的 建议不要用 保留简洁性 避免引起混乱

func objDemo5() {
	child := &model.Child{P: model.Performance{Name: "张三", Age: 23},
		C:      model.Chinese{Color: "黄色", Cap: "北京"},
		Length: 100}

	fmt.Println("child:", child.P.Name)
	fmt.Println("child:", child.C.Color)
	fmt.Println("child:", child.Length)

	// 组合的方式，所以调用不到 Chinese 类的方法
	// child.Speak()
	//
	// child.C.Speak()
}

func objDemo4() {
	m := &model.Man{}
	m.Name = "张三"
	m.Age = 23
	m.Color = "黄色"
	m.Cap = "北京"
	m.ShowInfo()

	// 第二种方式
	m2 := model.Man{Performance: model.Performance{Name: "李四", Age: 88},
		Chinese: model.Chinese{Color: "白色", Cap: "天津"}}
	m2.ShowInfo()

	// 女子
	w := &model.Woman{Performance: &model.Performance{Name: "张柏芝", Age: 22},
		Chinese: &model.Chinese{Color: "黄色", Cap: "香港"}, HairColor: "黑色"}
	// w.Age = 25
	// w.Color = "黄色"
	// w.Cap = "北京"
	// w.HairColor = "黄色"
	w.ShowInfo()
	fmt.Println("w.Performance:", w.Performance)
	fmt.Println("w.Chinese:", *w.Chinese)
	// 可以调用到父类的方法
	w.Speak()

}

// ----------------- 继承

func objDemo3() {
	c := &model.Cat{}
	c.Name = "小白"
	c.Age = 1
	c.Animal.Age = 2
	c.Weight = 10.0
	c.Color = "黄色"
	c.Scratch()
	// 调用父类的方法
	c.Sleep()
	// 子类有的方法 优先调用子类的
	c.ShowInfo()
	// 子类字段 优先调用子类的字段 也能访问到父类的字段
	fmt.Println("c.Animal.Age:", c.Animal.Age)
}

// ----------------- 封装的概念
// 不像java 那么严格，go 中的封装是通过命名规范来实现的
// 大写字母开头的字段是公开的，小写字母开头的字段是私有的

func objDemo2() {
	p := model.NewPerson("花花")
	p.SetAge(200)
	fmt.Println("p:", *p)
	fmt.Println("p.GetAge():", p.GetAge())
	fmt.Println("p.Name:", p.Name)
}

// -----------------

// 访问其它包的结构体
func objDemo1() {
	var u model.User = model.User{
		Name: "张三",
		Age:  18,
	}
	// 类型推断 初始化时可以省略类型 不需要var 关键字
	u2 := model.User{
		Name: "谢霆锋",
		Age:  20,
	}
	fmt.Println("u:", u)
	fmt.Println("u2:", u2)
	// 工厂模式
	t1 := model.NewTeacher("孙悟空", "数学")
	fmt.Println(*t1)

}
