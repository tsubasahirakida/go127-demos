package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
)

func TestServeWaitsForRequest(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release // テストが許すまで処理中のまま
		io.WriteString(w, "done")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	served := make(chan error, 1)
	go func() {
		logger := slog.New(slog.DiscardHandler)
		served <- serve(ctx, logger, newServer(handler, logger), ln)
	}()

	body := make(chan string, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			body <- err.Error()
			return
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil {
			body <- err.Error()
			return
		}
		body <- string(b)
	}()

	<-started
	cancel() // シグナルが届いたのと同じ
	close(release)

	if got := <-body; got != "done" {
		t.Errorf("got %q, want %q", got, "done")
	}
	if err := <-served; err != nil {
		t.Errorf("serve: %v", err)
	}
}
