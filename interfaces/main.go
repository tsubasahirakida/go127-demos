// interfaces は、インターフェースの値が型と値の組であることを確かめるプログラムです。
package main

import (
	"fmt"
	"strings"
)

// Notifier は、通知を1件送れるものです。
type Notifier interface {
	Notify(msg string) string
}

// Email は、値レシーバで Notify を持ちます。
type Email struct{ To string }

// Notify は、メールで送る内容を返します。
func (e Email) Notify(msg string) string {
	return "mail " + e.To + ": " + msg
}

// Slack は、ポインタレシーバで Notify を持ちます。
type Slack struct {
	Channel string
	sent    int
}

// Notify は、送った件数を数えて、送る内容を返します。
func (s *Slack) Notify(msg string) string {
	s.sent++
	return fmt.Sprintf("slack %s: %s (%d件目)", s.Channel, msg, s.sent)
}

func notifyAll(list []Notifier, msg string) {
	for _, n := range list {
		fmt.Println(n.Notify(msg))
	}
}

func main() {
	printSatisfy()
	fmt.Println()
	printPair()
	fmt.Println()
	printNil()
	fmt.Println()
	printAssert()
	fmt.Println()
	printSwitch()
}

func printSatisfy() {
	fmt.Println("== implements を書かずに満たす ==")
	slack := &Slack{Channel: "#dev"}
	list := []Notifier{Email{To: "you@example.com"}, slack}
	notifyAll(list, "デプロイ完了")
	notifyAll(list, "テスト失敗")
}

func printPair() {
	fmt.Println("== インターフェースの値は型と値の組 ==")
	var n Notifier
	fmt.Printf("%T %v\n", n, n)
	n = Email{To: "you@example.com"}
	fmt.Printf("%T %v\n", n, n)
	n = &Slack{Channel: "#dev"}
	fmt.Printf("%T %v\n", n, n)
}

func printNil() {
	fmt.Println("== nil でない nil ==")
	var empty Notifier
	var p *Slack
	var n Notifier = p
	fmt.Println("p == nil:    ", p == nil)
	fmt.Println("empty == nil:", empty == nil)
	fmt.Println("n == nil:    ", n == nil)
	fmt.Printf("n の型と値:   %T %v\n", n, n)
}

func printAssert() {
	fmt.Println("== 型アサーション ==")
	var n Notifier = &Slack{Channel: "#dev"}
	s, ok := n.(*Slack)
	fmt.Println(ok, s.Channel)
	e, ok := n.(Email)
	fmt.Printf("%t %q\n", ok, e.To)
}

func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int: %d", x+1)
	case string:
		return "string: " + strings.ToUpper(x)
	case Notifier:
		return "Notifier: " + x.Notify("test")
	default:
		return fmt.Sprintf("その他: %T", x)
	}
}

func printSwitch() {
	fmt.Println("== 型 switch ==")
	for _, v := range []any{nil, 41, "go", Email{To: "a@example.com"}, 1.5} {
		fmt.Println(describe(v))
	}
}
