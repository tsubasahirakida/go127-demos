package main

import (
	"fmt"
	"sync"
	"time"
)

// fetch は、時間のかかる処理の代わりです。d だけ待ってから文字列を返します。
func fetch(name string, d time.Duration) string {
	time.Sleep(d)
	return name + " の結果"
}

var sources = []struct {
	name string
	d    time.Duration
}{
	{"ユーザー", 300 * time.Millisecond},
	{"タスク", 200 * time.Millisecond},
	{"通知", 100 * time.Millisecond},
}

func sequential() []string {
	var results []string
	for _, s := range sources {
		results = append(results, fetch(s.name, s.d))
	}
	return results
}

func concurrent() []string {
	results := make([]string, len(sources))
	var wg sync.WaitGroup
	for i, s := range sources {
		wg.Go(func() {
			results[i] = fetch(s.name, s.d)
			fmt.Println("  終わった:", s.name)
		})
	}
	wg.Wait()
	return results
}

func measure(label string, f func() []string) {
	start := time.Now()
	fmt.Println("==", label, "==")
	results := f()
	fmt.Println("結果:", results)
	fmt.Println("時間:", time.Since(start).Round(100*time.Millisecond))
}

// safeRun は、goroutine の中で起きた panic を error に変えます。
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
	fmt.Println("== goroutine の中で recover する ==")
	var wg sync.WaitGroup
	var err error
	wg.Go(func() {
		err = safeRun(func() {
			var tasks []string
			fmt.Println(tasks[3])
		})
	})
	wg.Wait()
	fmt.Println(err)
}

func main() {
	measure("順番に実行", sequential)
	measure("並行に実行", concurrent)
	printRecover()
}
