// types-and-zero-values は、ゼロ値、日本語の文字列の長さ、iota の定数を確かめるプログラムです。
package main

import (
	"fmt"
	"unicode/utf8"
)

// Task は1件のタスクです。
type Task struct {
	ID    int
	Title string
	Done  bool
	Tags  []string
}

// Status はタスクの状態です。
type Status int

const (
	StatusTodo  Status = iota // 0
	StatusDoing               // 1
	StatusDone                // 2
)

func statusName(s Status) string {
	switch s {
	case StatusTodo:
		return "todo"
	case StatusDoing:
		return "doing"
	case StatusDone:
		return "done"
	default:
		return "unknown"
	}
}

func main() {
	printZeroValues()
	fmt.Println()
	printString("Go言語")
	fmt.Println()
	printStatus()
}

func printZeroValues() {
	var (
		i   int
		f   float64
		b   bool
		s   string
		p   *int
		sl  []int
		m   map[string]int
		fn  func()
		ch  chan int
		a   any
		arr [3]int
		t   Task
	)
	fmt.Println("== ゼロ値 ==")
	fmt.Printf("int       %#v\n", i)
	fmt.Printf("float64   %#v\n", f)
	fmt.Printf("bool      %#v\n", b)
	fmt.Printf("string    %#v\n", s)
	fmt.Printf("pointer   %#v\n", p)
	fmt.Printf("slice     %#v\n", sl)
	fmt.Printf("map       %#v\n", m)
	fmt.Println("func      nil かどうか:", fn == nil) // 関数は %#v で表示できない
	fmt.Printf("channel   %#v\n", ch)
	fmt.Printf("any       %#v\n", a)
	fmt.Printf("array     %#v\n", arr)
	fmt.Printf("struct    %#v\n", t)
}

func printString(s string) {
	fmt.Println("== 文字列 ==")
	fmt.Println("len(s)                   ", len(s))
	fmt.Println("utf8.RuneCountInString(s)", utf8.RuneCountInString(s))
	fmt.Println("s[2]                     ", s[2])
	fmt.Println("string([]rune(s)[2])     ", string([]rune(s)[2]))
	for i, r := range s {
		fmt.Printf("index=%d rune=%c (%U)\n", i, r, r)
	}
}

func printStatus() {
	var s Status // ゼロ値は 0 なので StatusTodo と同じになる
	fmt.Println("== iota の定数 ==")
	for _, v := range []Status{s, StatusDoing, StatusDone, Status(99)} {
		fmt.Println(int(v), statusName(v))
	}
}
