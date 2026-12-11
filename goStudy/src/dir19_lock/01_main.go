package main

import (
	"fmt"
	"sync"
	"time"
)

var num int
var wg sync.WaitGroup
// 互斥锁
var mu sync.Mutex
// 读写锁
var rwmu sync.RWMutex

func Add() {
	defer wg.Done()
	for i:=0;i<100000;i++{
		num +=1
	}
}

func sub() {
	defer wg.Done()
	for i:=0;i<100000;i++{
		num -=1
	}
}

func Addwithlock() {
	defer wg.Done()
	for i:=0;i<100000;i++{
		mu.Lock()
		num +=1
		mu.Unlock()
	}
}

func subwithlock() {
	defer wg.Done()
	for i:=0;i<100000;i++{
		mu.Lock()
		num -=1
		mu.Unlock()
	}
}


func read() {
	defer wg.Done()
	rwmu.RLock()
	fmt.Println("开始读取num:",num)
	time.Sleep(time.Millisecond*300)
	fmt.Println("结束读取num:",num)
	rwmu.RUnlock()
}

func write() {
	defer wg.Done()
	// 写入时，其他读取线程会被阻塞
	rwmu.Lock()
	fmt.Println("开始写入num:",num)
	time.Sleep(time.Second*3)
	fmt.Println("结束写入num:",num)
	rwmu.Unlock()
}



func main() {
	// wg.Add(2)
	// go Add()
	// go sub()

	// 互斥锁
	// wg.Add(2)
	// go Addwithlock()
	// go subwithlock()

	// 读写锁 模拟读多写少
	wg.Add(6)
	for i:=0;i<5;i++{
		go read()
	}
	go write()

	wg.Wait()
	// 理论上结果应该0
	fmt.Println(num)
}
