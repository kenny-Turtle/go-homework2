package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ： sync.Mutex 的使用、并发数据安全。
type Counter struct {
	count int
	mu    sync.Mutex
}

func (c *Counter) Increment() {
	defer c.mu.Unlock()
	c.mu.Lock()
	c.count++

}

// 题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ：原子操作、并发数据安全。
type AtomicCounter struct {
	count int64
}

func (a *AtomicCounter) Increment() {
	atomic.AddInt64(&a.count, 1)
}
func (a *AtomicCounter) GetCount() int64 {
	return atomic.LoadInt64(&a.count)
}

func main() {
	counter := Counter{}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				counter.Increment()
			}
		}()
	}
	wg.Wait()
	fmt.Println(counter.count)
	time.Sleep(time.Second)
	// =================================================

	atomicCounter := AtomicCounter{}
	var wg2 sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			for j := 0; j < 1000; j++ {
				atomicCounter.Increment()
			}
		}()
	}
	wg2.Wait()
	fmt.Println(atomicCounter.GetCount())

}
