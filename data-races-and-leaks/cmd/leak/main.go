package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

func send(ch chan<- time.Duration, d time.Duration) {
	time.Sleep(d)
	ch <- d
}

// firstLeaky は、最初に届いた結果だけを受け取ります。
// 残りの goroutine は、受け手のいない送信で止まり続けます。
func firstLeaky(delays ...time.Duration) time.Duration {
	ch := make(chan time.Duration)
	for _, d := range delays {
		go send(ch, d)
	}
	return <-ch
}

var events = make(chan string) // パッケージ変数の channel

func waitForever() {
	<-events // 送る人がいない
}

// report は、goroutine の数と、リークプロファイルを表示します。
func report(label string, before int) error {
	time.Sleep(500 * time.Millisecond)
	fmt.Println("==", label, "==")
	fmt.Println("goroutine の増加:", runtime.NumGoroutine()-before)
	if err := pprof.Lookup("goroutineleak").WriteTo(os.Stdout, 1); err != nil {
		return fmt.Errorf("write goroutineleak profile: %w", err)
	}
	return nil
}

func run() error {
	before := runtime.NumGoroutine()
	firstLeaky(100*time.Millisecond, 200*time.Millisecond, 300*time.Millisecond)
	if err := report("ローカルの channel で止まる", before); err != nil {
		return err
	}

	before = runtime.NumGoroutine()
	go waitForever()
	return report("パッケージ変数の channel で止まる", before)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
