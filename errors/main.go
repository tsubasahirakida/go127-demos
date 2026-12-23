// errors は、エラーを3段で包み、errors.Is と errors.AsType で調べるプログラムです。
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// ErrNotFound は、タスクが無いことを表します。
var ErrNotFound = errors.New("task not found")

// ValidationError は、入力のどの項目が不正かを持つエラーです。
type ValidationError struct {
	Field string
	Value string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %q", e.Field, e.Value)
}

var titles = map[int]string{1: "牛乳を買う"}

// findTitle は、いちばん下の段です。
func findTitle(id int) (string, error) {
	title, ok := titles[id]
	if !ok {
		return "", ErrNotFound
	}
	return title, nil
}

// getTask は、中間の段です。入力を確かめ、下の段のエラーに文脈を足します。
func getTask(input string) (string, error) {
	id, err := strconv.Atoi(input)
	if err != nil {
		return "", &ValidationError{Field: "id", Value: input}
	}
	title, err := findTitle(id)
	if err != nil {
		return "", fmt.Errorf("find task %d: %w", id, err)
	}
	return title, nil
}

// show は、いちばん上の段です。
func show(input string) (string, error) {
	title, err := getTask(input)
	if err != nil {
		return "", fmt.Errorf("show %q: %w", input, err)
	}
	return title, nil
}

func printInspect() {
	fmt.Println("== 3段で包んで調べる ==")
	for _, input := range []string{"1", "2", "abc"} {
		title, err := show(input)
		if errors.Is(err, ErrNotFound) {
			fmt.Println("見つからない:", err)
		} else if ve, ok := errors.AsType[*ValidationError](err); ok {
			fmt.Printf("入力の誤り:   %v (項目=%s)\n", err, ve.Field)
		} else if err != nil {
			fmt.Println("その他:", err)
		} else {
			fmt.Println("成功:", title)
		}
	}
}

func printWrapVerb() {
	fmt.Println("== wrap する場合としない場合 ==")
	wrapped := fmt.Errorf("find task 2: %w", ErrNotFound)
	copied := fmt.Errorf("find task 2: %v", ErrNotFound)
	fmt.Println(wrapped)
	fmt.Println(copied)
	fmt.Println("==:       ", wrapped == ErrNotFound, copied == ErrNotFound)
	fmt.Println("errors.Is:", errors.Is(wrapped, ErrNotFound), errors.Is(copied, ErrNotFound))
}

// validateBad は、型付き nil を返してしまう失敗例です。
func validateBad(title string) error {
	var err *ValidationError // nil ポインタ
	if title == "" {
		err = &ValidationError{Field: "title"}
	}
	return err
}

// validate は、成功のときに nil そのものを返します。
func validate(title string) error {
	if title == "" {
		return &ValidationError{Field: "title"}
	}
	return nil
}

func printTypedNil() {
	fmt.Println("== 型付き nil ==")
	bad := validateBad("牛乳を買う")
	good := validate("牛乳を買う")
	fmt.Println("validateBad != nil:", bad != nil)
	fmt.Printf("validateBad の型と値: %T %v\n", bad, bad)
	fmt.Println("validate != nil:   ", good != nil)
}

// safeRun は、f の中の panic を error に変えます。
func safeRun(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	f()
	return nil
}

func printRecover() {
	fmt.Println("== panic と recover ==")
	var s []int
	index := 3
	err := safeRun(func() { fmt.Println(s[index]) })
	fmt.Println(err)
	fmt.Println(safeRun(func() {}))
}

func run() error {
	printInspect()
	fmt.Println()
	printWrapVerb()
	fmt.Println()
	printTypedNil()
	fmt.Println()
	printRecover()
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
