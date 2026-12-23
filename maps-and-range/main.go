// maps-and-range は、map の取り出し、反復順、渡したときの共有、range over func を確かめるプログラムです。
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Task は1件のタスクです。
type Task struct {
	Title string
	Done  bool
}

func main() {
	printLookup()
	fmt.Println()
	printOrder()
	fmt.Println()
	printPassing()
	fmt.Println()
	printStructValue()
	fmt.Println()
	printDelete()
	fmt.Println()
	printIterator()
}

func printLookup() {
	fmt.Println("== キーがあるかを確かめる ==")
	stock := map[string]int{"りんご": 3, "みかん": 0}
	for _, name := range []string{"りんご", "みかん", "ぶどう"} {
		n, ok := stock[name]
		fmt.Printf("%s: n=%d ok=%t\n", name, n, ok)
	}
}

func printOrder() {
	fmt.Println("== 反復順は決まっていない ==")
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}
	for range 3 {
		for k := range m {
			fmt.Print(k, " ")
		}
		fmt.Println()
	}
	fmt.Println("Println:", m)
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Print(k, "=", m[k], " ")
	}
	fmt.Println()
}

func addApple(m map[string]int) {
	m["りんご"]++
}

func replaceMap(m map[string]int) {
	m = map[string]int{"りんご": 100}
	m["みかん"] = 100
}

func printPassing() {
	fmt.Println("== map を関数に渡す ==")
	stock := map[string]int{"りんご": 3}
	addApple(stock)
	fmt.Println("addApple の後:  ", stock)
	replaceMap(stock)
	fmt.Println("replaceMap の後:", stock)
}

func printStructValue() {
	fmt.Println("== map の値が struct のとき ==")
	tasks := map[int]Task{1: {Title: "設計"}}
	t := tasks[1] // コピーを取り出す
	t.Done = true
	fmt.Println("コピーを書き換えた後:", tasks[1].Done)
	tasks[1] = t // 書き戻す
	fmt.Println("書き戻した後:        ", tasks[1].Done)
}

func printDelete() {
	fmt.Println("== delete と clear ==")
	seen := map[string]bool{"a": true, "b": true, "c": true}
	delete(seen, "a")
	delete(seen, "z") // 無いキーを消しても何も起きない
	fmt.Println(len(seen), seen)
	clear(seen)
	fmt.Println(len(seen), seen)
}

// countdown は、from から 1 までを順に yield に渡すイテレータを返します。
func countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer fmt.Println("countdown を抜ける")
		for i := from; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func printIterator() {
	fmt.Println("== 関数を range する ==")
	for v := range countdown(5) {
		fmt.Println("受け取った:", v)
		if v == 3 {
			break
		}
	}

	m := map[string]int{"b": 2, "a": 1, "c": 3}
	keys := slices.Sorted(maps.Keys(m))
	values := slices.Sorted(maps.Values(m))
	fmt.Println(keys, values)
	for i, k := range slices.All(keys) {
		fmt.Print(i, ":", k, " ")
	}
	fmt.Println()
}
