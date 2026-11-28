package main

import (
	"fmt"
)
func main() {
	fmt.Println("---------切片：引用类型--------")
	
	// sliceDemo()
	// sliceDemo2()
	// sliceDemo3()
	// 切片的拷贝
	sliceDemo4()

}

func sliceDemo4(){
	var slice1 []int16 = []int16{1, 2, 3, 4, 5}
	var slice2 = make([]int16, 10)
	copy(slice2, slice1)
	fmt.Println("slice1:", slice1)
	fmt.Println("slice2:", slice2)
}


// 追加切片元素
func sliceDemo3() {
	var arr [5]int16 = [5]int16{1, 2, 3, 4, 5}
	fmt.Println("数组:", arr)
	fmt.Println("arr的地址是：", &arr[0])
	fmt.Println("arr的地址是：", &arr[1])
	// 切片
	var slice []int16 = arr[1:4]
	fmt.Println("切片的地址:", &slice[0])
	slice[1] = 22
	fmt.Println("切片:", slice)
	fmt.Println("数组:", arr)
	// slice追加
	// slice = append(slice, 6)
	slice = append(slice, 6,7,8,9) // 只追加1个元素的效果不一样 因为slice的容量是5 所以只能追加4个元素
	fmt.Println("追加后新切片的地址:", &slice[0])
	fmt.Println("切片:", slice)
	fmt.Println("数组:", arr)
}

func sliceDemo2() {

	// make 定义切片 三个参数
	// 底层创建了数组 对外不可见 不能直接操作数组 通过slice间接操作
	slice := make([]int16, 3, 5)
	fmt.Println("切片:", slice)
	fmt.Println("切片的长度:", len(slice))
	fmt.Println("切片的容量:", cap(slice))	
	slice[0] = 100
	fmt.Println("切片:", slice)

	// 方式3 定一个切片 直接就指定具体数组
	slice2 := []int16{100, 200, 300}
	fmt.Printf("slice2的类型是%T\n", slice2) // []int16
	fmt.Println("slice2`切片:", slice2)
	fmt.Println("slice2`切片的长度:", len(slice2))
	fmt.Println("slice2`切片的容量:", cap(slice2))
	// 数组第三种初始化
	var arr3 = [...]int16{4, 5, 6}
	fmt.Printf("arr3的类型是%T\n", arr3) // [3]int16


}

func sliceDemo() {
	// 定义数组
	var nums [6]int16 = [6]int16{1, 2, 3, 4, 5, 6}
	// 不写长度
	var slice []int16 = nums[1:4]
	fmt.Println("切片:", slice)
	// 切片的长度
	fmt.Println("切片的长度:", len(slice))
	// 切片的容量
	fmt.Println("切片的容量:", cap(slice))

	// 数组第0个元素的地址
	fmt.Println("数组第1个元素的地址:", &nums[1])
	// 切片第1个元素的地址
	fmt.Println("切片第1个元素的地址:", &slice[0])
	// 切片的地址 这里为什么是&[2 3 4]
	fmt.Println("切片的地址:", &slice)
	
}
