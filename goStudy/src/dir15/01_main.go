package main

import (
	"fmt"
	"goStudy/src/dir15/services"
)
// 接口
type Person interface {
	sayHello()

	// 如果接口还有其它接口 那么多态的使用 接口接收一个实现类 检测到实现类没有实现所有接口方法 编译就不通过
	// showInfo()

}
// 实现类
type Chinese struct {
	Name string
}
// 实现接口的方法 为什么这里不能用指针类型 ？ 因为接口是值类型 而指针类型是引用类型
func (c Chinese) sayHello() {
	fmt.Println("你好")
}
func (c Chinese) eatNoodle() {
	fmt.Println("我是", c.Name, "在吃面")
}

// 英语
type English struct {
	Name string
}

func (e English) sayHello() {
	fmt.Println("Hello")
}

func (e English) eatHanbao() {
	fmt.Println("我是", e.Name, "在吃汉堡")
}

// 函数 用来各国人打招呼的函数 接收具备sayheelo接口能力的变量
func hi(s Person) {
	s.sayHello()
}

func hi2(s Person) {
	s.sayHello()
	// 调用实现类的方法
	// 断言 判断 如果是中国人类型 调用特有的方法
	if c, ok := s.(Chinese); ok {
		c.eatNoodle()
	} else {
		fmt.Println("不是中国人")
	}
	
	fmt.Println("--------换一种写法 switch---------")
	switch s.(type) {
	case Chinese:
		s.(Chinese).eatNoodle()
	case English:
		s.(English).eatHanbao()
	default:
		fmt.Println("不是中国人也不是美国人")
	}


	// 类型转换
	// c2 := s.(Chinese)
	// c2.eatNoodle()
}


func demo01() {
	c:=Chinese{}
	hi(c)
	e:=English{}
	hi(e)
}

func demo02() {
	// 类似java的接口 和 接口实现类
	var commonService services.CommonService
	// 接口类型 = 实现类的对象
	commonService = services.CommonServiceImpl{}
	commonService.CheckStatus()
	commonService.TriggerEdd()
	commonService.TriggerKyc()

	// 空接口可以接受任何类型的对象  这？？？有啥用呢？？？
	var complianceService services.ComplianceService
	complianceService = services.CommonServiceImpl{}
	fmt.Println(complianceService)
	// 另一种空接口的使用
	var complianceService2 interface{}
	complianceService2 = services.CommonServiceImpl{}
	fmt.Println(complianceService2)
	// 另一种空接口的使用
	var num float64 = 123.456
	var e3 interface{} = num
	fmt.Println(e3)

}


func demo03() {
	// demo1 多态的使用
	// 定义一个Person接口数组 里面存放Chinese和English的实现类
	var arr [3]Person
	arr[0] = Chinese{Name: "张三"}
	arr[1] = English{Name: "Tom"}
	arr[2] = Chinese{Name: "李四"}
	fmt.Println(arr)
}

func demo04() {
	// 断言
	c := Chinese{Name: "张三"}
	hi2(c)
	e := English{Name: "Tom"}
	hi2(e)
}


func main() {
	fmt.Println("--------接口---------")
	// demo01()
	// demo02()
	// demo03()
	demo04()
}
