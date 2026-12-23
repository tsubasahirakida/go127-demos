// panic は、ハンドラで panic が起きたときの net/http の動きを表示します。
package main

import (
	"flag"
	"fmt"
	"io"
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
	inGoroutine := flag.Bool("goroutine", false, "ハンドラが始めた goroutine で panic する")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		var tasks []string
		if *inGoroutine {
			go func() { fmt.Println(tasks[0]) }()
			time.Sleep(100 * time.Millisecond)
			return
		}
		fmt.Fprintln(w, tasks[0])
	})
	// 本体と同じ recoverPanic で包んだ、書く前と後の panic
	mux.Handle("GET /before", recoverPanic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("before write")
	})))
	mux.Handle("GET /after", recoverPanic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "1件目")
		panic("after write")
	})))
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0") // 空いているポートを使う
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: mux}
	defer srv.Close()
	go srv.Serve(ln)

	// 接続を使い回すと、失敗した GET をクライアントが送り直すことがあるので、毎回つなぐ
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for _, path := range []string{"/panic", "/before", "/after", "/ok"} {
		res, err := client.Get("http://" + ln.Addr().String() + path)
		if err != nil {
			fmt.Printf("クライアント %s: %v\n", path, err)
			continue
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			return fmt.Errorf("read body: %w", err)
		}
		fmt.Printf("クライアント %s: %s %q\n", path, res.Status, body)
	}
	return nil
}
