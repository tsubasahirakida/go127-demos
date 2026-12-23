// nilpanic は、nil ポインタの指す先を読んで panic させるプログラムです。
package main

import "fmt"

type Task struct {
	Title string
}

func main() {
	var t *Task // ゼロ値は nil
	fmt.Println("t == nil:", t == nil)
	fmt.Println(t.Title) // ここで panic する
}
