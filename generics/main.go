// generics は、型ごとに書いた関数を型パラメータで1つにまとめるプログラムです。
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maxString(a, b string) string {
	if a > b {
		return a
	}
	return b
}

// Max は、大きい方を返します。maxInt と maxString を1つにしたものです。
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Number は、Sum が受け付ける型の集まりです。
type Number interface {
	~int | ~float64
}

// Sum は、合計を返します。
func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

// Yen は、int を元にした金額の型です。
type Yen int

// IndexOf は、target が最初に現れる位置を返します。無ければ -1 です。
func IndexOf[T comparable](s []T, target T) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1
}

// Stack は、後に入れたものから取り出す入れ物です。
type Stack[T any] struct {
	items []T
}

// Push は、値を積みます。
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop は、最後に積んだ値を取り出します。空なら ok が false です。
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return v, false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Map は、すべての要素を f で変換した新しい Stack を返します（Go 1.27 のジェネリックメソッド）。
func (s *Stack[T]) Map[U any](f func(T) U) *Stack[U] {
	out := &Stack[U]{}
	for _, v := range s.items {
		out.Push(f(v))
	}
	return out
}

func main() {
	printMax()
	fmt.Println()
	printConstraint()
	fmt.Println()
	printStack()
	fmt.Println()
	printGenericMethod()
}

func printMax() {
	fmt.Println("== 型ごとの関数と、1つにまとめた関数 ==")
	fmt.Println(maxInt(3, 7), maxString("go", "ts"))
	fmt.Println(Max(3, 7), Max("go", "ts"), Max(2.5, 1.5))
	fmt.Println(Max[float64](3, 2.5))
}

func printConstraint() {
	fmt.Println("== 制約 ==")
	fmt.Println(Sum([]int{1, 2, 3}), Sum([]float64{1.5, 2}))
	total := Sum([]Yen{100, 250})
	fmt.Printf("%T %v\n", total, total)
	fmt.Println(IndexOf([]string{"a", "b"}, "b"), slices.Index([]string{"a", "b"}, "z"))
	fmt.Println(slices.MaxFunc([]string{"aaa", "b"}, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}))
}

func printStack() {
	fmt.Println("== ジェネリック型 ==")
	var s Stack[string]
	s.Push("設計")
	s.Push("実装")
	for {
		v, ok := s.Pop()
		if !ok {
			break
		}
		fmt.Println(v)
	}
}

func printGenericMethod() {
	fmt.Println("== ジェネリックメソッド ==")
	s := &Stack[int]{}
	s.Push(1)
	s.Push(2)
	labels := s.Map(strconv.Itoa).Map(func(v string) string {
		return "#" + v
	})
	fmt.Printf("%T %s\n", labels, strings.Join(labels.items, ","))

	var x any = s
	_, ok := x.(interface {
		Map(func(int) string) *Stack[string]
	})
	fmt.Println("Map を持つインターフェースとして扱える:", ok)
}
