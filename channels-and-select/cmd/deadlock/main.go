package main

import "fmt"

func main() {
	ch := make(chan string)
	ch <- "牛乳を買う" // 受け手がいないので、ここから進めない
	fmt.Println(<-ch)
}
