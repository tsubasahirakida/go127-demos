package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	close(ch)
	fmt.Println("閉じた channel に送ります")
	ch <- 1 // ここで panic する
}
