package main

import (
	"fmt"
	"goStudy/src/dir13_obj/domain"
)

// 添加map a: map[100:王二 101:李四 102:王五 103:赵六]
// { 0 }

type Teacher struct {
	Name   string
	Age    int
	School string
}

type Student struct {
	Name string
}
type Person struct {
	Name string
}

type Stu Student

// 给Person绑定方法
// 结构体对象p传入，是值对象 传的是副本 变量变更之后 不影响外面的值
func (p Person) Say() {
	p.Name = "baby34"
	fmt.Println("[Say]我是" + p.Name)
}

// 指针传递 修改的就是原来的值
func (p *Person) Say2() {
	(*p).Name = "baby35"
	fmt.Println("[Say2]我是" + (*p).Name) // 这里也可以简化：p.Name
}

// 支持面型对象的特性 但是是弱化的 没有类 是struct，比java简洁 没有重载 构造函数 析构函数 this
// 仍有继承 封装 多态

func main() {
	fmt.Println("---------面向对象--------")
	// objDemo4()
	// objDemo6()
	// objDemo7()
	objDemo8()
}

// 返回指针类型
func objDemo8() {
	// 初始化对象 返回指针类型
	var t *Teacher = &Teacher{Name: "王二", Age: 18, School: "清华大学"}
	fmt.Println("t:", t) // 返回指针类型
	fmt.Printf("%p\n", t) // 打印指针地址
	fmt.Println("t:", *t) // 返回结构体对象的值

}
// -------------------

// 函数 方法最大的区别： 函数的入参 指针类型 值类型检查时严格的。 方法的话不严格，接收指针可传值，接收值可传指针
func objDemo7() {
	var p Person = Person{
		"baby33",
	}
	printPerson1(p)
	printPerson2(&p)
}

func printPerson1(p Person) {
	fmt.Println("[printPerson1]", p.Name)
}
func printPerson2(p *Person) {
	fmt.Println("[printPerson2]", (*p).Name)
}

// -------------------

func objDemo6() {
	// 只能访问大写字母开头的方法
	var compay = domain.Company{
		Name:          "哇哈哈",
		Remark:        "这是一个饮料公司",
		TotalEmployee: 10,
	}
	compay.Say1()
	// 自动调用String方法
	// 如果没有写string方法打印： &{哇哈哈 这是一个饮料公司 10}
	fmt.Println(&compay)
}


// -------------------

// 给基本数据类型 添加自定义方法 先起个别名
type Integer int

func (i Integer) myPrint() {
	i += 10
	fmt.Println("myPrint:", i)
}

func objDemo5() {
	var i Integer = 100
	i.myPrint()
	fmt.Println(i)
}

// -------------------

// 方法的调用 区别于函数 方法的方法名前面需要添加接收者，或者是绑定给哪个结构体
func objDemo4() {
	var p Person = Person{
		"baby33",
	}
	// 用指针调 也不报错
	// (&p).Say()
	p.Say()
	fmt.Println("[main] after say 我是" + p.Name)
	// 可以简化： p.Say2() 语法上没那么严格 编译器优化过
	(&p).Say2()
	fmt.Println("[main] after say2 我是" + p.Name)
}

// -------------------

func objDemo3() {

	var s Student = Student{
		"张三",
	}
	var p Person = Person{
		"张三 p",
	}

	s = Student(p)
	fmt.Println(s)

	// 类型转换
	var stu Stu = Stu{"张三 stu"}
	var student Student = Student{"张三 student"}
	stu = Stu(student)
	fmt.Println(stu)

}

// -------------------

func objDemo2() {
	var t2 Teacher = Teacher{
		"王二",
		18,
		"清华大学",
	}
	fmt.Println(t2)
	fmt.Printf("%p\n", &t2)

	// 方式3 new的方式 返回指针
	var t3 *Teacher = new(Teacher)
	fmt.Printf("%p\n", t3)
	// 给地址指向的对象字符赋值
	(*t3).Name = "花花"
	(*t3).Age = 60
	(*t3).School = "北京大学"
	fmt.Println(*t3)
	// 为了符合程序员的编程习惯 go 简化了赋值方式
	t3.School = "湖南师范大学" // go 编译器对t3.School 做了转化 (*t3).School = "湖南师范大学" 等价
	fmt.Println(*t3)

	// 方式4 赋值参照 t3
	// var t4 *Teacher = &Teacher{}
	var t4 *Teacher = &Teacher{"校花", 11, "航空大学"}
	fmt.Println(*t4)

}

// -------------------

func objDemo1() {

	var t1 Teacher
	fmt.Println(t1)
	t1.Name = "王二"
	t1.Age = 18
	t1.School = "清华大学"
	// 只打印value 不打印key
	fmt.Println(t1)
	// 打印地址
	fmt.Printf("%p", &t1)

}
