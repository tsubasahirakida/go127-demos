// assertpanic は、型アサーションの失敗で panic させるプログラムです。
package main

import "fmt"

func main() {
	var v any = "42"
	n := v.(int) // ここで panic する
	fmt.Println(n)
}
