package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

/*
Go语言基础：并发编程

这个文件展示Go中的并发特性：

1. goroutine
   - 轻量级线程
   - go关键字
   - 并发执行

2. channel
   - 通信机制
   - 无缓冲channel
   - 缓冲channel

3. select语句
   - 多路复用
   - 超时处理
   - default case

4. sync包
   - WaitGroup
   - Mutex
   - Once
   - Pool

5. 并发安全
   - 竞态条件
   - 原子操作
   - 互斥锁

6. context包
   - 取消信号
   - 超时控制
   - 值传递
*/

func main() {
	// 1. goroutine基础
	go func() {
		fmt.Println("这是一个goroutine")
	}()
	time.Sleep(time.Millisecond) // 等待goroutine执行

	// 2. channel通信
	ch := make(chan string)
	go func() {
		ch <- "通过channel传递的消息"
	}()
	msg := <-ch
	fmt.Println("收到:", msg)

	// 3. 缓冲channel
	bufCh := make(chan int, 2)
	bufCh <- 1
	bufCh <- 2
	fmt.Println("缓冲channel:", <-bufCh, <-bufCh)

	// 4. select多路复用
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() { ch1 <- "channel 1" }()
	go func() { ch2 <- "channel 2" }()

	for i := 0; i < 2; i++ {
		select {
		case v := <-ch1:
			fmt.Println("从ch1收到:", v)
		case v := <-ch2:
			fmt.Println("从ch2收到:", v)
		case <-time.After(time.Second): // 超时
			fmt.Println("超时")
		}
	}

	// 5. WaitGroup等待goroutine完成
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Worker %d 完成\n", id)
		}(i)
	}
	wg.Wait()

	// 6. Mutex互斥锁
	var counter int
	var mu sync.Mutex
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("最终计数器:", counter)

	// 7. context包
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	select {
	case <-time.After(200 * time.Millisecond):
		fmt.Println("操作完成")
	case <-ctx.Done():
		fmt.Println("操作超时:", ctx.Err())
	}
}

/*
运行方法：
go run 07_concurrency.go

学习要点：
1. goroutine比线程更轻量
2. channel是goroutine间的通信管道
3. select可以监听多个channel
4. 使用sync包同步goroutine
5. 共享资源需要加锁
6. context用于控制goroutine生命周期
7. 使用-race标志检测竞态条件: go run -race 07_concurrency.go
*/
