package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var start time.Time

// logf は、セクションの開始からの経過時間を付けて表示します。
func logf(format string, args ...any) {
	elapsed := time.Since(start).Round(100 * time.Millisecond)
	fmt.Printf("%5v "+format+"\n", append([]any{elapsed}, args...)...)
}

func section(title string) {
	fmt.Println("==", title, "==")
	start = time.Now()
}

func printUnbuffered() {
	section("バッファなし：受け手が来るまで送り手が待つ")
	ch := make(chan string)
	var wg sync.WaitGroup
	wg.Go(func() {
		logf("送る側: 送ります")
		ch <- "牛乳を買う"
		logf("送る側: 送り終えました")
	})

	time.Sleep(100 * time.Millisecond)
	logf("受ける側: 受け取ります")
	v := <-ch
	logf("受ける側: 受け取りました %q", v)
	wg.Wait()
}

func printBuffered() {
	section("バッファあり：空きがある間は待たない")
	ch := make(chan int, 2)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 1; i <= 3; i++ {
			ch <- i
			logf("%d を送りました（len=%d cap=%d）", i, len(ch), cap(ch))
		}
	})

	time.Sleep(100 * time.Millisecond)
	logf("受け取り始めます")
	var got []int
	for range 3 {
		got = append(got, <-ch)
	}
	wg.Wait()
	logf("受け取った値: %v", got)
}

// produce は、タスクを順に送り、送り終えたら channel を閉じます。
func produce(out chan<- string) {
	defer close(out)
	for _, title := range []string{"設計", "実装", "テスト"} {
		out <- title
	}
}

func printRange() {
	section("close と range")
	ch := make(chan string)
	go produce(ch)
	for title := range ch {
		logf("受け取った: %s", title)
	}
	v, ok := <-ch
	logf("閉じた後の受信: v=%q ok=%t", v, ok)
}

// printManySenders は、送り手が複数のときに、全員を待ってから閉じます。
func printManySenders() {
	section("送り手が複数：全員を待って閉じる")
	ch := make(chan string)
	var wg sync.WaitGroup
	for _, title := range []string{"設計", "実装", "テスト"} {
		wg.Go(func() { ch <- title })
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	count := 0
	for v := range ch {
		logf("受け取った: %s", v)
		count++
	}
	logf("閉じられたので終了（%d件）", count)
}

type result struct {
	index int
	value string
	err   error
}

func fetch(name string, d time.Duration, fail bool) (string, error) {
	time.Sleep(d)
	if fail {
		return "", errors.New(name + " の取得に失敗")
	}
	return name, nil
}

// fetchAll は、すべての結果を待ってから、値の一覧とエラーを返します。
func fetchAll() ([]string, error) {
	sources := []struct {
		name string
		d    time.Duration
		fail bool
	}{
		{"ユーザー", 200 * time.Millisecond, false},
		{"タスク", 100 * time.Millisecond, true},
		{"通知", 300 * time.Millisecond, false},
	}

	ch := make(chan result)
	for i, s := range sources {
		go func() {
			v, err := fetch(s.name, s.d, s.fail)
			ch <- result{i, v, err}
		}()
	}

	values := make([]string, len(sources))
	var errs []error
	for range sources {
		r := <-ch
		logf("%d 番目の結果が届いた（err=%v）", r.index, r.err)
		values[r.index] = r.value
		errs = append(errs, r.err)
	}
	return values, errors.Join(errs...)
}

func printAll() {
	section("すべての結果を待つ")
	values, err := fetchAll()
	logf("values=%q", values)
	logf("err=%v", err)
}

// fastest は、最初に届いた結果を返します。
// どれも timeout までに届かなければ false を返します。
func fastest(timeout time.Duration, delays ...time.Duration) (time.Duration, bool) {
	ch := make(chan time.Duration, len(delays)) // 全員が待たずに送れる大きさ
	for _, d := range delays {
		go func() {
			time.Sleep(d)
			ch <- d
		}()
	}

	select {
	case d := <-ch:
		return d, true
	case <-time.After(timeout):
		return 0, false
	}
}

func printSelect() {
	section("select：最初に進めるものを選ぶ")
	d, ok := fastest(time.Second, 300*time.Millisecond, 100*time.Millisecond)
	logf("一番速い: %v ok=%t", d, ok)
	_, ok = fastest(100*time.Millisecond, 300*time.Millisecond)
	logf("100ms の期限内に届いたか: %t", ok)

	ch := make(chan int)
	select {
	case v := <-ch:
		logf("受け取った: %d", v)
	default:
		logf("今は受け取れるものがない")
	}
}

// merge は、2つの channel が両方閉じるまで受け取ります。
func merge(a, b <-chan string) []string {
	var got []string
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil // この case は二度と選ばれない
				continue
			}
			got = append(got, v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			got = append(got, v)
		}
	}
	return got
}

func printNilChannel() {
	section("nil channel で case を止める")
	a := make(chan string)
	b := make(chan string)
	go func() {
		defer close(a)
		a <- "a1"
	}()
	go func() {
		defer close(b)
		time.Sleep(100 * time.Millisecond)
		b <- "b1"
		b <- "b2"
	}()
	logf("%q", merge(a, b))
}

func printLimit() {
	section("同時に動く数を2つに抑える")
	sem := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for range 4 {
		sem <- struct{}{} // 空きができるまで待つ
		wg.Go(func() {
			defer func() { <-sem }()
			time.Sleep(100 * time.Millisecond)
		})
	}
	wg.Wait()
	logf("4件を処理した")
}

func main() {
	printUnbuffered()
	printBuffered()
	printRange()
	printManySenders()
	printAll()
	printSelect()
	printNilChannel()
	printLimit()
}
