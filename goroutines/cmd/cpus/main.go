package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// spin は、待たずに計算だけを続ける処理の代わりです。
func spin(n int) int {
	x := 0
	for i := range n {
		x = (x + i) % 1_000_003
	}
	return x
}

func main() {
	fmt.Println("NumCPU:    ", runtime.NumCPU())
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0)) // 0 は変更せずに現在の値を返す

	start := time.Now()
	var wg sync.WaitGroup
	results := make([]int, 8)
	for i := range results {
		wg.Go(func() { results[i] = spin(100_000_000) })
	}
	wg.Wait()
	fmt.Println("結果:      ", results[0])
	fmt.Println("時間:      ", time.Since(start).Round(10*time.Millisecond))
}
