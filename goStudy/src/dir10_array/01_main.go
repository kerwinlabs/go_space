package main

import (
	"fmt"
)
func main() {
	fmt.Println("--------数组---------")
	array_study1()
	// array_init()
}

func array_init(){
	var nums [3]int16
	fmt.Println("数组长度:", len(nums))
	fmt.Println("数组默认值:", nums)
	fmt.Printf("数组的地址: %p\n", &nums)
	// int16 占2字节 地址是连续间隔2字节
	fmt.Printf("第一个元素的地址: %p\n", &nums[0]) // &nums+0*2
	fmt.Printf("第二个元素的地址: %p\n", &nums[1]) // &nums+1*2
	fmt.Printf("第三个元素的地址: %p\n", &nums[2]) // &nums+2*2

	// 赋值
	nums[0] = 100
	fmt.Println("数组赋值后:", nums)


}

func array_study1() {
	// 给出6个学生成绩
	var scores [6]int = [6]int{80, 90, 75, 95, 88, 92}
	fmt.Println("成绩:", scores)
	// 求和
	var sum int = 0
	for _, v := range scores {
		sum += v
	}
	// 求平均值
	var avg float64 = float64(sum) / float64(len(scores))
	fmt.Println("平均值:", avg)
	fmt.Println("总和:", sum)

	// 第二种初始化
	var arr2 = [3]int16{1, 2, 3}
	fmt.Println("数组2:", arr2)
	// 第三种初始化
	var arr3 = [...]int16{4, 5, 6}
	fmt.Println("数组3:", arr3)
	// 第四种初始化
	var arr4 = [...]int16{2: 100, 1: 20,4: 400}
	fmt.Println("数组4:", arr4)

	// 数组是值传递 如果在函数中修改数组的元素，不会影响原数组
	// 如果要修改 数组的元素，需要传递数组的指针
	updateArray(&arr2)
	fmt.Println("数组2:", arr2)
}

func updateArray(arr *[3]int16) {
	(*arr)[0] = 100
}
