package main

import (
	"bufio"
	"fmt"
	"os"
)

// 直接读取文件
func ioDemo() {
	fmt.Println("--------ioDemo---------")
	// 读取文件数据 相对于工作目录 执行 go run 01_main.go 所在目录
	// 文件的open close 封装在了 readFile 中 自动关闭文件
	data, err := os.ReadFile("./test.txt")
	if err != nil {
		fmt.Println("读取文件失败", err)
		return
	}
	fmt.Println("读取到的文件数据:", string(data))
}

// 逐行读取
func ioDemo2() {
	fmt.Println("--------ioDemo2---------")
	// 打开文件
	file, err := os.Open("./test.txt")
	if err != nil {
		fmt.Println("打开文件失败", err)
		return
	}
	// 当函数执行完毕后 关闭文件 防止内存泄漏
	defer file.Close() // 关闭文件

	// 创建一个流
	reader := bufio.NewReader(file)
	// 读取文件内容
	// 循环读取文件内容
	for {
		// 最后一行没有打印出来 因为没有换行符
		// 如何能打印出来 最后一行的换行符会被去掉
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("读取文件失败", err)
			fmt.Println(line)
			return
		}
		fmt.Println("读取到的文件数据:", line)
	}

}

// 写入文件
func ioDemo3() {
	fmt.Println("--------ioDemo3---------")
	// 打开文件
	file, err := os.OpenFile("./WriteDemo1.txt", os.O_RDWR|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("打开文件失败", err)
		return
	}
	defer file.Close() // 关闭文件

	// 创建一个流
	writer := bufio.NewWriter(file)
	// 写入文件内容
	// 写10句·hello world
	for i := 0; i < 10; i++ {
		// 把i拼接到hello world后面
		writer.WriteString(fmt.Sprintf("hello world %d\n", i))
	}
	// 刷新缓冲区
	writer.Flush()

}

// 文件权限
func ioDemo4() {
	fmt.Println("--------ioDemo4---------")
	s := os.FileMode(0644).String()
	fmt.Println(s)
	fmt.Println(os.FileMode(0666).String())
}



// 文件复制 保留源文件 复制文件1 内容 到文件2
func ioDemo5() {
	fmt.Println("--------ioDemo5---------")
	// 重命名文件
	// os.Rename("./test.txt", "./test1.txt")
	// 复制文件
	file1 := "./test1.txt"
	file2 := "./test2.txt"
	// 读取文件1 内容
	data, err := os.ReadFile(file1)
	if err != nil {
		fmt.Println("读取文件失败", err)
		return
	}
	// 写入文件2
	err = os.WriteFile(file2, data, 0644)
	if err != nil {
		fmt.Println("写入文件失败", err)
		return
	}
}



func main() {
	// ioDemo()
	// ioDemo2()
	// ioDemo3()
	// ioDemo4()
	ioDemo5()

	// 获取当前工作目录
	// fmt.Println(os.Getwd())

}
