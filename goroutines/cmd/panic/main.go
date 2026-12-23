package main

import (
	"fmt"
	"time"
)

func main() {
	defer func() {
		// ここの recover では、別の goroutine の panic は止まりません。
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()

	go func() {
		panic("goroutine の中の panic")
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Println("main はここに到達しません")
}
