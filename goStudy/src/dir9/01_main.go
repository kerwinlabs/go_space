package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("-----------------")

	// stringapis3()
	// stringapis4()
	errorapis()

}

func stringapis() {

	str1 := "abc你好" // utf-8 编码 3个字节 1个字符
	fmt.Println(len(str1))

	for i, v := range str1 {
		fmt.Printf("索引是：%d, 字符是：%c\n", i, v)
	}

	// 转成切片遍历
	v := []rune(str1)
	for i := 0; i < len(v); i++ {
		fmt.Printf("变量方式2：索引是：%d, 字符是：%c\n", i, v[i])
	}

	// atoi itoa
	num, _ := strconv.Atoi("123")
	fmt.Println("字符串转整数：", num)
	str := strconv.Itoa(123)
	fmt.Println("整数转字符串：", str)

	// 统计一个字符串有几个子串
	fmt.Println("统计一个字符串有几个子串：", strings.Count("golangandjavaga", "ga"))

	// 不区分大小写
	fmt.Println("不区分大小写比较：", strings.EqualFold("a", "A"))
	// 区分大小写
	fmt.Println("区分大小写比较：", "a" == "A")

	// 返回字符串第一次出现的索引值 如果没有出现返回-1
	fmt.Println("返回字符串第一次出现的索引值：", strings.Index("golangandjavaga", "ga"))

}

func stringapis2() {

	// 字符串替换
	fmt.Println("字符串替换：", strings.ReplaceAll("golangandjavaga", "ga", "GA"))
	// 去除空格
	fmt.Println("去除空格：", strings.TrimSpace("  golang and java  "))
	// 将左右指定字符去掉
	fmt.Println("将左右指定字符去掉：", strings.Trim("**golang and java******", "*"))
	// 判断开头结尾
	fmt.Println("判断开头结尾：", strings.HasPrefix("golangandjavaga", "golang"))
	fmt.Println("判断开头结尾：", strings.HasSuffix("golangandjavaga", "ga"))
}

func stringapis3() {
	// 日期api演示
	now := time.Now()
	fmt.Printf("now的类型是：%T\n", now)
	fmt.Println("当前时间：", now)
	fmt.Println("年份：", now.Year())
	fmt.Println("月份：", now.Month())
	fmt.Println("日期：", now.Day())
	fmt.Println("小时：", now.Hour())
	fmt.Println("分钟：", now.Minute())
	fmt.Println("秒：", now.Second())

	// 格式化时间 后面的格式是固定的 不能改变 中间的分隔符自己定 跟java yyyy-MM-dd HH:mm:ss 一致
	fmt.Println("格式化时间：", now.Format("2006-01-02 15:04:05"))

}

func stringapis4() {
	// 内置函数 builtin 不需要import
	// len 字符串长度
	fmt.Println("字符串长度：", len("golangandjavaga"))

	// new 创建一个指针 分配内存 返回指针 值是对应类型的零值
	p := new(int)
	fmt.Println("new 创建一个指针：", p)
	fmt.Printf("p的类型是: %T ,p的值是: %v ,p指向的内存值是: %v ,p的地址是: %p\n", p, p, *p, &p)

}

func test() int {
	var i int = 10
	var j int = 0
	r := i / j
	return r
}

func test1() int {
	// defer + recover 捕获异常
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("defer recover", r)
		}
	}() // () 调用了匿名函数 在下面的方法全部执行完 触发这个defer的匿名函数的调用
	var i int = 10
	var j int = 0
	r := i / j
	return r
}

// 错误处理机制
func errorapis() {
	// test1 中捕获异常 因此后面可以正常执行
	r := test1()
	fmt.Println("test1 返回值：", r)
	fmt.Println("----自定义错误----")

	err := test3(10, 0)
	if err != nil {
		fmt.Println("test3 错误：", err)
		// 遇到错误后 可以停止执行 并打印错误信息
		panic(err)
	}
	fmt.Println("test3 正常执行")

}

func test3(i int, j int) error {
	if j == 0 {
		return errors.New("除数不能为0")
	}
	r := i / j
	fmt.Println("test3 计算：", r)
	return nil // nil 表示0 无错误
}
