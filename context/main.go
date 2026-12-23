package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// work は、100ミリ秒かかる手順を n 回繰り返します。
// ctx がキャンセルされたら、途中で戻ります。
func work(ctx context.Context, name string, n int) error {
	for i := 1; i <= n; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s: 手順 %d で中止: %w", name, i, ctx.Err())
		case <-time.After(100 * time.Millisecond):
			fmt.Printf("  %s: 手順 %d が終わった\n", name, i)
		}
	}
	return nil
}

func printTimeout() {
	fmt.Println("== 期限で止める ==")
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	err := work(ctx, "集計", 5)
	fmt.Println(err)
	fmt.Println("期限切れ:", errors.Is(err, context.DeadlineExceeded))
}

func printCancel() {
	fmt.Println("== 呼び出し元から止める ==")
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	var err error
	wg.Go(func() {
		err = work(ctx, "送信", 5)
	})
	time.Sleep(150 * time.Millisecond)
	cancel()
	wg.Wait()

	fmt.Println(err)
	fmt.Println("キャンセル:", errors.Is(err, context.Canceled))
	time.Sleep(10 * time.Millisecond) // 終了処理が済むのを少し待つ
	fmt.Println("goroutine の増加:", runtime.NumGoroutine()-before)
}

func printTree() {
	fmt.Println("== 親子の関係 ==")
	parent, cancelParent := context.WithCancel(context.Background())
	child1, cancel1 := context.WithTimeout(parent, time.Hour)
	defer cancel1()
	child2, cancel2 := context.WithCancel(parent)

	cancel2()
	fmt.Println("child2 を中止した後の parent:", parent.Err())
	fmt.Println("child2 を中止した後の child1:", child1.Err())
	fmt.Println("child2 を中止した後の child2:", child2.Err())

	cancelParent()
	fmt.Println("parent を中止した後の child1:", child1.Err())

	short, cancelShort := context.WithTimeout(context.Background(), time.Second)
	defer cancelShort()
	long, cancelLong := context.WithTimeout(short, time.Hour)
	defer cancelLong()
	deadline, _ := long.Deadline()
	fmt.Println("子の期限までの時間:", time.Until(deadline).Round(time.Second))
}

var errNotFound = errors.New("タスクが見つからない")

// fetch は、d だけかかる通信の代わりです。
func fetch(ctx context.Context, d time.Duration, fail error) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return fail
	}
}

// fetchAll は、どれか1つが失敗したら、残りを中止します。
func fetchAll(ctx context.Context) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	jobs := []struct {
		name string
		d    time.Duration
		fail error
	}{
		{"ユーザー", 300 * time.Millisecond, nil},
		{"タスク", 100 * time.Millisecond, errNotFound},
		{"通知", 200 * time.Millisecond, nil},
	}

	var wg sync.WaitGroup
	errs := make([]error, len(jobs))
	for i, j := range jobs {
		wg.Go(func() {
			if err := fetch(ctx, j.d, j.fail); err != nil {
				errs[i] = err
				cancel(fmt.Errorf("%s の取得: %w", j.name, err))
			}
		})
	}
	wg.Wait()

	for i, j := range jobs {
		fmt.Printf("  %s: %v\n", j.name, errs[i])
	}
	return context.Cause(ctx)
}

func printCause() {
	fmt.Println("== 失敗したら残りを中止する ==")
	start := time.Now()
	err := fetchAll(context.Background())
	fmt.Println("原因:", err)
	fmt.Println("時間:", time.Since(start).Round(100*time.Millisecond))
}

type requestIDKey struct{}

// WithRequestID は、リクエスト ID を持つ context を返します。
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID は、ctx のリクエスト ID を返します。
func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	return id, ok
}

func printValue() {
	fmt.Println("== 値を持たせる ==")
	ctx := WithRequestID(context.Background(), "req-42")
	child, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	id, ok := RequestID(child)
	fmt.Printf("%q %t\n", id, ok)
	id, ok = RequestID(context.Background())
	fmt.Printf("%q %t\n", id, ok)
}

func main() {
	printTimeout()
	printCancel()
	printTree()
	printCause()
	printValue()
}
