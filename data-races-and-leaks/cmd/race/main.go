package main

import (
	"fmt"
	"sync"
)

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			count++ // 同期せずに読んで書く
		})
	}
	wg.Wait()
	fmt.Println(count)
}
