package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	//题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
	//考察点 ： go 关键字的使用、协程的并发执行。
	go func() {
		for i := 1; i <= 10; i += 2 {
			fmt.Println(i)
		}
	}()
	time.Sleep(500 * time.Millisecond)
	go func() {
		for i := 2; i <= 10; i += 2 {
			fmt.Println(i)
		}
	}()
	time.Sleep(500 * time.Millisecond)

	// ====================================
	//题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
	//考察点 ：协程原理、并发任务调度。
	nums := 3
	jobs := make(chan int, nums)
	var wg = sync.WaitGroup{}
	for i := 0; i < nums; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				start := time.Now()
				fmt.Println("worker：", id, "job：", job)
				fmt.Println("worker:", id, "耗时:", time.Since(start))
			}
			fmt.Println("worker:", id, "退出")
		}(i)
	}

	// 发送任务
	for i := 0; i < 20; i++ {
		jobs <- i
	}
	close(jobs) // 这里得先close，再wait，如果先wait的话，那上面的for range jobs就会阻塞，永远不会退出
	wg.Wait()
	fmt.Println()

}
