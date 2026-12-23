// functions-and-packages は、複数の戻り値、クロージャ、defer、ループ変数を確かめるプログラムです。
package main

import (
	"fmt"

	"example.com/functions-and-packages/task"
)

func main() {
	printTitles()
	fmt.Println()
	printCounter()
	fmt.Println()
	printDefer()
	fmt.Println()
	printLoopVariables()
}

func printTitles() {
	fmt.Println("== 複数の戻り値 ==")
	for _, in := range []string{"  牛乳を買う  ", "   "} {
		title, ok := task.NormalizeTitle(in)
		fmt.Printf("%q -> title=%q ok=%t\n", in, title, ok)
	}
}

// newCounter は、呼ぶたびに1ずつ増える数を返す関数を返します。
func newCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func printCounter() {
	fmt.Println("== クロージャ ==")
	a := newCounter()
	b := newCounter()
	fmt.Println("a:", a(), a(), a())
	fmt.Println("b:", b())
}

func printDefer() {
	fmt.Println("== defer ==")
	n := 1
	defer fmt.Println("先に登録した defer（引数に渡した n）:", n)
	defer func() {
		fmt.Println("後に登録した defer（クロージャが見る n）:", n)
	}()
	n = 2
	fmt.Println("関数本体の最後の n:", n)
}

func printLoopVariables() {
	fmt.Println("== ループ変数 ==")
	var funcs []func()
	for _, name := range []string{"設計", "実装", "テスト"} {
		funcs = append(funcs, func() { fmt.Println(name) })
	}
	for _, f := range funcs {
		f()
	}
}
