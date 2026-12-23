package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("goroutine の処理が終わりました")
	}()
	fmt.Println("main が終わります")
}
