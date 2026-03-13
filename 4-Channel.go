package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	//题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，
	// 另一个协程从通道中接收这些整数并打印出来。
	//考察点 ：通道的基本使用、协程间通信。
	ch1 := make(chan int)
	// 协程里 发送整数到通道
	go func() {
		defer close(ch1)
		for i := 1; i <= 10; i++ {
			ch1 <- i
		}
	}()
	// 在主协程里 接收通道里的整数并打印
	for {
		if i, ok := <-ch1; ok {
			fmt.Println(i)
		} else {
			break
		}
	}
	fmt.Println()
	time.Sleep(time.Second)
	// ================================================
	//题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
	//考察点 ：通道的缓冲机制。
	ch2 := make(chan int, 10)
	var wg sync.WaitGroup // 如果不加等待的话，主协程会提前退出，导致消费协程没有机会执行
	go func() {
		defer close(ch2)
		for i := 1; i <= 100; i++ {
			ch2 <- i
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done() // 消费协程退出时将计数器减一
		for {
			if i, ok := <-ch2; ok {
				fmt.Println(i)
			} else {
				break
			}
		}
	}()
	wg.Wait()
	fmt.Println()
}
