// values-and-pointers は、struct を値とポインタで渡したときの違いを、アドレスを表示して確かめるプログラムです。
package main

import "fmt"

// Task は1件のタスクです。
type Task struct {
	Title string
	Done  bool
	Tags  []string
}

func completeValue(t Task) {
	fmt.Printf("  completeValue の t のアドレス:   %p\n", &t)
	t.Done = true
}

func completePointer(t *Task) {
	fmt.Printf("  completePointer の t が指す先:   %p\n", t)
	fmt.Printf("  completePointer の t 自体の場所: %p\n", &t)
	t.Done = true
}

func replace(t *Task) {
	t = &Task{Title: "別のタスク"} // 手元のコピーの指す先を変えるだけ
	t.Done = true
}

func overwrite(t *Task) {
	*t = Task{Title: "別のタスク"} // 指す先の中身を書き換える
}

// newTask は、ローカル変数のアドレスを返します。
func newTask(title string) *Task {
	t := Task{Title: title}
	return &t
}

func main() {
	printPassing()
	fmt.Println()
	printReassign()
	fmt.Println()
	printCopies()
	fmt.Println()
	printNew()
}

func printPassing() {
	fmt.Println("== 値で渡す、ポインタで渡す ==")
	task := Task{Title: "牛乳を買う"}
	p := &task
	fmt.Printf("呼び出し元の task のアドレス:      %p\n", p)

	completeValue(task)
	fmt.Println("completeValue の後の task.Done:  ", task.Done)

	completePointer(p)
	fmt.Println("completePointer の後の task.Done:", task.Done)
}

func printReassign() {
	fmt.Println("== ポインタの付け替えと、指す先の書き換え ==")
	task := newTask("牛乳を買う")
	replace(task)
	fmt.Println("replace の後:  ", task.Title, task.Done)
	overwrite(task)
	fmt.Println("overwrite の後:", task.Title, task.Done)
}

func printCopies() {
	fmt.Println("== コピーされる範囲 ==")
	original := Task{Title: "牛乳を買う", Tags: []string{"家"}}
	copied := original
	copied.Title = "パンを買う"
	copied.Tags[0] = "仕事"
	fmt.Println("original:", original.Title, original.Tags)
	fmt.Println("copied:  ", copied.Title, copied.Tags)

	tasks := []Task{{Title: "設計"}, {Title: "実装"}}
	for _, t := range tasks {
		t.Done = true
	}
	fmt.Println("range の値を書き換えた後:    ", tasks[0].Done, tasks[1].Done)
	for i := range tasks {
		tasks[i].Done = true
	}
	fmt.Println("添字で書き換えた後:          ", tasks[0].Done, tasks[1].Done)
}

func printNew() {
	fmt.Println("== new ==")
	zero := new(int)
	limit := new(10)
	var unset *int
	fmt.Println(*zero, *limit, unset)
}
