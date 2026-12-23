package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// run100 は、100個の goroutine から inc を1000回ずつ呼びます。
func run100(inc func()) {
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 1000 {
				inc()
			}
		})
	}
	wg.Wait()
}

// Counter は、複数の goroutine から安全に使えるカウンタです。
type Counter struct {
	mu     sync.Mutex
	counts map[string]int // mu で守る
}

func NewCounter() *Counter {
	return &Counter{counts: make(map[string]int)}
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[key]++
}

func (c *Counter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[key]
}

func printMutex() {
	fmt.Println("== Mutex で守る ==")
	c := NewCounter()
	run100(func() { c.Inc("done") })
	fmt.Println(c.Get("done"))
}

func printAtomic() {
	fmt.Println("== atomic で数える ==")
	var n atomic.Int64
	run100(func() { n.Add(1) })
	fmt.Println(n.Load())
}

// countByChannel は、数を1つの goroutine だけが持ちます。
func countByChannel() int {
	incs := make(chan struct{})
	total := make(chan int)
	go func() {
		n := 0
		for range incs {
			n++
		}
		total <- n
	}()
	run100(func() { incs <- struct{}{} })
	close(incs)
	return <-total
}

func printChannel() {
	fmt.Println("== channel で1つの goroutine に任せる ==")
	fmt.Println(countByChannel())
}

func send(ch chan<- time.Duration, d time.Duration) {
	time.Sleep(d)
	ch <- d
}

// first は、最初に届いた結果を返します。
// バッファがあるので、残りの goroutine も送って終了できます。
func first(delays ...time.Duration) time.Duration {
	ch := make(chan time.Duration, len(delays))
	for _, d := range delays {
		go send(ch, d)
	}
	return <-ch
}

func printNoLeak() {
	fmt.Println("== バッファを用意してリークを防ぐ ==")
	before := runtime.NumGoroutine()
	d := first(100*time.Millisecond, 200*time.Millisecond, 300*time.Millisecond)
	fmt.Println("結果:", d)
	fmt.Println("直後の増加:  ", runtime.NumGoroutine()-before)
	time.Sleep(500 * time.Millisecond)
	fmt.Println("500ms 後の増加:", runtime.NumGoroutine()-before)
}

func main() {
	printMutex()
	printAtomic()
	printChannel()
	printNoLeak()
}
