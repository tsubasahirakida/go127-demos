// structs-and-methods は、値レシーバとポインタレシーバの違いと、埋め込みの動きを確かめるプログラムです。
package main

import (
	"fmt"
	"strings"
)

// Task は1件のタスクです。
type Task struct {
	Meta
	Title string
	done  bool
}

// Meta は、複数の型で共通に持たせる情報です。
type Meta struct {
	ID    int
	Owner string
}

// Label は、ログに出す短い名前を返します。
func (m Meta) Label() string {
	return fmt.Sprintf("#%d", m.ID)
}

// Describe は、Label を使った説明文を返します。
func (m Meta) Describe() string {
	return m.Label() + " (" + m.Owner + ")"
}

// Label は、埋め込んだ Meta の Label より浅い位置にあるので優先されます。
func (t *Task) Label() string {
	return t.Meta.Label() + " " + t.Title
}

// NewTask は、タイトルが空でなければ Task を作ります。
func NewTask(id int, title string) (*Task, bool) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, false
	}
	return &Task{ID: id, Owner: "you", Title: title}, true
}

// CompleteByValue は、コピーを書き換えるだけの失敗例です。
func (t Task) CompleteByValue() {
	t.done = true
}

// Complete は、呼び出し元の Task を完了にします。
func (t *Task) Complete() {
	t.done = true
}

// Done は、完了しているかを返します。
func (t Task) Done() bool {
	return t.done
}

func main() {
	printReceiver()
	fmt.Println()
	printMethodValue()
	fmt.Println()
	printEmbedding()
	fmt.Println()
	printConstructor()
}

func printReceiver() {
	fmt.Println("== 値レシーバとポインタレシーバ ==")
	task := Task{Title: "牛乳を買う"}
	task.CompleteByValue()
	fmt.Println("CompleteByValue の後:", task.Done())
	task.Complete() // (&task).Complete() と同じ
	fmt.Println("Complete の後:       ", task.Done())
}

func printMethodValue() {
	fmt.Println("== メソッドを値として取り出す ==")
	task := Task{Title: "牛乳を買う"}
	before := task.Done       // 値レシーバ：この時点の task がコピーされる
	complete := task.Complete // ポインタレシーバ：&task が保存される
	complete()
	fmt.Println("before():   ", before())
	fmt.Println("task.Done():", task.Done())
}

func printEmbedding() {
	fmt.Println("== 埋め込み ==")
	task := &Task{ID: 7, Owner: "you", Title: "設計"}
	fmt.Println("task.ID:        ", task.ID) // task.Meta.ID と同じ
	fmt.Println("task.Label():   ", task.Label())
	fmt.Println("task.Describe():", task.Describe())
}

func printConstructor() {
	fmt.Println("== コンストラクタ関数 ==")
	for _, title := range []string{"  実装  ", "   "} {
		task, ok := NewTask(1, title)
		if !ok {
			fmt.Printf("%q: 作れない\n", title)
			continue
		}
		fmt.Printf("%q: %s\n", title, task.Label())
	}
}
