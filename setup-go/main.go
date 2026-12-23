// setup-go は、go run と go build の違いを確かめるプログラムです。
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	// 実行中のバイナリがどこに置かれているかを調べる
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find executable: %w", err)
	}

	name := "Go"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	fmt.Println(greeting(name))
	fmt.Printf("%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Println(exe)
	return nil
}

func greeting(name string) string {
	return "Hello, " + name + "!"
}
