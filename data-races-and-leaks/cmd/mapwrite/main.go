package main

import (
	"fmt"
	"sync"
)

func main() {
	counts := make(map[int]int)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			defer func() {
				fmt.Println("recovered:", recover())
			}()
			for i := range 100_000 {
				counts[i]++
			}
		})
	}
	wg.Wait()
	fmt.Println(len(counts))
}
