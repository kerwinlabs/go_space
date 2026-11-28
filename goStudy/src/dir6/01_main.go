package main

import (
	"fmt"
)

func sumAndSub(i int, j int) (int,int) {
	
	return i+j ,i-j;
}

func exchange(i int, j int) (int,int) {
	temp := i
	i = j
	j = temp
	return i,j
}

// 不支持重载
func myAdd(i int, j int) int {
	return i+j
}
// 不支持重载
// func myAdd(i int, j int, k int) int {
// 	return i+j+k
// }

// 支持可变参数
func myAdd2(args ...int) int {
	sum := 0
	for _, v := range args {
		sum += v
	}
	return sum
}

func changeVal(i *int) {
	*i = 100
}

func test(i int) {
	fmt.Println("test",i)
}
func test2(i int) {
	fmt.Println("test2",i)
}

func printTest(i int, f func(int)) {
	f(i)
}

// 函数别名
type myFun func(int)
func printTest2(i int, f myFun) {
	f(i)
}

// 全局匿名函数， 跟上面printTest2 的区别: 
var func3 = func(i int, j int) int {
	return i * j
}


// 传统写法：函数返回多个值，返回的顺序不能改变
// 支持对函数返回值命名，自动根据命名返回对应的值
func myAdd3(i int, j int) (sum int, sub int) {
	sum = i + j
	sub = i - j
	return
}


func main() {
	// fmt.Println(myAdd(10,5))
	// fmt.Println(myAdd2(10,5,10))

	// i := 10
	// changeVal(&i)
	// fmt.Println(i)

	a := test
	fmt.Printf("a的类型是：%T， test函数的类型是：%T\n",a,test)
	// 奇数调用test 偶数调用test2
	printTest(1,test)
	printTest(2,test2)

	// 自定义数据类型 给int类型起个别名myInt
	type myInt int
	var num1 myInt = 100
	fmt.Println(num1)

	var num2 int = 60
	fmt.Printf("num1的数据类型是%T, num2的数据类型是%T\n",num1,num2)
	num1 = myInt(num2) // 不能直接赋值 需要强制类型转换
	fmt.Println(num1)


	// 匿名函数 定义的同时调用
	result := func(i int, j int) int {
		return i + j
	}(100,200)
	fmt.Println("匿名函数的result:",result)

	func2 := func(i int, j int) int {
		return i * j
	}
	result2 := func2(20,10)
	fmt.Println("匿名函数的result2:",result2)
	result3 := func3(20,10)
	fmt.Println("全局函数的result3:",result3)

	// 闭包

}
