// slices は、長さ、容量、先頭要素のアドレスを表示して、スライスが配列を共有する様子を確かめるプログラムです。
package main

import (
	"fmt"
	"slices"
)

func main() {
	printSharing()
	fmt.Println()
	printAppend()
	fmt.Println()
	printFullSlice()
	fmt.Println()
	printClone()
	fmt.Println()
	printNilAndEmpty()
	fmt.Println()
	printGrowth()
}

// show は、スライスの中身、長さ、容量、先頭要素のアドレスを表示します。
func show(name string, s []string) {
	var first *string // 長さが 0 なら nil のまま
	if len(s) > 0 {
		first = &s[0]
	}
	fmt.Printf("%-5s len=%d cap=%d &[0]=%p %q\n", name, len(s), cap(s), first, s)
}

func printSharing() {
	fmt.Println("== 切り出しは配列を共有する ==")
	base := []string{"a", "b", "c", "d"}
	head := base[:2]
	tail := base[2:]
	show("base", base)
	show("head", head)
	show("tail", tail)
}

func printAppend() {
	fmt.Println("== append で共有が続く場合と切れる場合 ==")
	base := []string{"a", "b", "c"}
	head := base[:2]

	x := append(head, "X") // 容量が足りるので、base の3番目を上書きする
	show("base", base)
	show("x", x)

	y := append(x, "Y") // 容量が足りないので、新しい配列にコピーされる
	y[0] = "Z"
	show("x", x)
	show("y", y)
}

func printFullSlice() {
	fmt.Println("== 3つ目の添字で容量を制限する ==")
	base := []string{"a", "b", "c"}
	head := base[:2:2]
	show("head", head)
	x := append(head, "X")
	show("base", base)
	show("x", x)
}

func printClone() {
	fmt.Println("== slices.Clone でコピーする ==")
	base := []string{"a", "b", "c"}
	c := slices.Clone(base[:2])
	c[0] = "Z"
	show("base", base)
	show("c", c)
}

func printNilAndEmpty() {
	fmt.Println("== nil と空 ==")
	var nilSlice []string
	empty := []string{}
	for _, s := range [][]string{nilSlice, empty} {
		fmt.Printf("len=%d cap=%d nil=%t %#v\n", len(s), cap(s), s == nil, s)
	}
}

func printGrowth() {
	fmt.Println("== 容量の増え方（Go 1.27.5 の実装の動き） ==")
	var s []int
	last := -1
	for range 2000 {
		s = append(s, 0)
		if cap(s) != last {
			fmt.Print(cap(s), " ")
			last = cap(s)
		}
	}
	fmt.Println()
}
