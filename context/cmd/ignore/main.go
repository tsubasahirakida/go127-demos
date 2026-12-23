package main

import (
	"context"
	"fmt"
	"time"
)

// slow は ctx を受け取りますが、中で一度も確認しません。
func slow(ctx context.Context) error {
	time.Sleep(500 * time.Millisecond)
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := slow(ctx)
	fmt.Println("戻るまで:", time.Since(start).Round(100*time.Millisecond))
	fmt.Println("slow の戻り値:", err)
	fmt.Println("ctx.Err():", ctx.Err())
}
