// cancel は、クライアントが待つのをやめると、実行中の SQL まで中断されることを表示します。
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

// slowQuery は、時間がかかるように作った SQL です。
const slowQuery = `WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c WHERE x < 1000000000)
SELECT count(*) FROM c`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()

	done := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /report", func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		start := time.Now()
		var n int
		err := db.QueryRowContext(r.Context(), slowQuery).Scan(&n)
		fmt.Printf("サーバ: %s で戻った: %v\n", time.Since(start).Round(100*time.Millisecond), err)
		fmt.Println("サーバ: context.Canceled か:", errors.Is(err, context.Canceled))
		fmt.Println("サーバ: r.Context().Err():", r.Context().Err())
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: mux}
	defer srv.Close()
	go srv.Serve(ln)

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
