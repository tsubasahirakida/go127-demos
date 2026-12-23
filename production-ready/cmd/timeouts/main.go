// timeouts は、http.Server の4つのタイムアウトが切れたときの動きを表示します。
// 待たずに済むように、値を短くしています。
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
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
	mux := http.NewServeMux()
	mux.HandleFunc("POST /upload", func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		fmt.Println("  ハンドラの本文読み込み:", errorKind(err))
	})
	handlerDone := make(chan struct{})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		defer close(handlerDone)
		time.Sleep(700 * time.Millisecond)
		fmt.Println("  ハンドラは続いている。r.Context().Err():", r.Context().Err())
		_, err := io.WriteString(w, "ok")
		fmt.Println("  Write のエラー:", err)
	})
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 200 * time.Millisecond,
		ReadTimeout:       400 * time.Millisecond,
		WriteTimeout:      500 * time.Millisecond,
		IdleTimeout:       300 * time.Millisecond,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	defer srv.Close()
	go srv.Serve(ln)
	addr := ln.Addr().String()

	cases := []struct {
		name    string
		request string
	}{
		{"ReadHeaderTimeout: ヘッダーを送り終えない", "GET /ok HTTP/1.1\r\nHost: x\r\n"},
		{"ReadTimeout: 本文を送り終えない", "POST /upload HTTP/1.1\r\nHost: x\r\nContent-Length: 10\r\n\r\nabc"},
		{"IdleTimeout: 応答を受けた後、何も送らない", "GET /ok HTTP/1.1\r\nHost: x\r\n\r\n"},
	}
	for _, c := range cases {
		fmt.Println(c.name)
		if err := send(addr, c.request); err != nil {
			return err
		}
	}

	fmt.Println("WriteTimeout: 処理が長い")
	res, err := http.Get("http://" + addr + "/slow")
	if err == nil {
		res.Body.Close()
		fmt.Println("  クライアント:", res.Status)
	} else {
		fmt.Println("  クライアント: 応答を受け取れない")
	}
	<-handlerDone
	return nil
}

// send は、text をそのまま送り、サーバが接続を閉じるまでの時間を表示します。
func send(addr, text string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()
	start := time.Now()
	if _, err := io.WriteString(conn, text); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	r := bufio.NewReader(conn)
	status, err := r.ReadString('\n')
	if err != nil {
		status = "（応答なし）"
	}
	if _, err := io.Copy(io.Discard, r); err != nil {
		return fmt.Errorf("read: %w", err)
	}
	fmt.Printf("  %s後に接続が閉じた: %q\n", time.Since(start).Round(100*time.Millisecond), status)
	return nil
}

func errorKind(err error) string {
	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return "タイムアウト"
	}
	return fmt.Sprint(err)
}
