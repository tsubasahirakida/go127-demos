// nilmap は、nil の map に書き込んで panic させるプログラムです。
package main

import "fmt"

func main() {
	var counts map[string]int // ゼロ値は nil
	fmt.Println("読み取り:", counts["a"], "長さ:", len(counts))
	counts["a"]++ // ここで panic する
}
