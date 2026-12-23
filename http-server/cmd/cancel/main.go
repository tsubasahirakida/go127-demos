// cancel は、クライアントが待つのをやめると r.Context() がキャンセルされることを表示します。
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	done := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /report", func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		start := time.Now()
		select {
		case <-r.Context().Done():
			fmt.Printf("サーバ: %s で中止: %v\n", time.Since(start).Round(100*time.Millisecond), r.Context().Err())
		case <-time.After(5 * time.Second): // 時間のかかる処理の代わり
			fmt.Fprintln(w, "report")
		}
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: mux}
	defer srv.Close()
	go srv.Serve(ln)

	// クライアントは 300 ミリ秒で待つのをやめる
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+ln.Addr().String()+"/report", nil)
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err == nil {
		res.Body.Close()
		return errors.New("want timeout error, got response")
	}
	fmt.Println("クライアント: 期限切れ:", errors.Is(err, context.DeadlineExceeded))
	<-done
	return nil
}
