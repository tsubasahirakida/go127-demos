package api_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.com/production-ready/internal/api"
	"example.com/production-ready/internal/task"
)

// fakeStore は、List だけを差し替える偽物です。
// ほかのメソッドは、埋め込んだ nil のインターフェースが持っているので、呼ぶと panic します。
type fakeStore struct {
	api.TaskStore
	list func(ctx context.Context) ([]task.Task, error)
}

func (f fakeStore) List(ctx context.Context) ([]task.Task, error) {
	return f.list(ctx)
}

func TestInternalErrorIsHidden(t *testing.T) {
	store := fakeStore{list: func(context.Context) ([]task.Task, error) {
		return nil, errors.New("disk I/O error at /var/lib/tasks.db")
	}}
	srv := httptest.NewTestServer(t, api.NewHandler(store, discard))
	client := srv.Client()

	status, body := do(t, client, "GET", srv.URL+"/tasks", "")
	want := `{"error":"internal server error"}`
	if status != http.StatusInternalServerError || body != want {
		t.Errorf("got %d %s, want 500 %s", status, body, want)
	}
}

func TestPanicBecomes500(t *testing.T) {
	srv := httptest.NewTestServer(t, api.NewHandler(fakeStore{}, discard))
	client := srv.Client()

	// Delete は差し替えていないので panic する
	status, _ := do(t, client, "DELETE", srv.URL+"/tasks/01900000-0000-7000-8000-000000000000", "")
	if status != http.StatusInternalServerError {
		t.Errorf("got %d, want 500", status)
	}
}

func TestClientGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		storeErr := make(chan error, 1)
		store := fakeStore{list: func(ctx context.Context) ([]task.Task, error) {
			<-ctx.Done() // クライアントがやめるまで戻らない
			storeErr <- ctx.Err()
			return nil, ctx.Err()
		}}
		srv := httptest.NewTestServer(t, api.NewHandler(store, discard))
		client := srv.Client()

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, "GET", srv.URL+"/tasks", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}

		start := time.Now()
		res, err := client.Do(req)
		if err == nil {
			res.Body.Close()
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v, want deadline exceeded", err)
		}
		if got := time.Since(start); got != time.Second {
			t.Errorf("got %v, want 1s", got)
		}
		if got := <-storeErr; !errors.Is(got, context.Canceled) {
			t.Errorf("store got %v, want context canceled", got)
		}
	})
}

func TestRequestTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := fakeStore{list: func(ctx context.Context) ([]task.Task, error) {
			<-ctx.Done() // 応答しないデータベースの代わり
			return nil, ctx.Err()
		}}
		srv := httptest.NewTestServer(t, api.NewHandler(store, discard))
		client := srv.Client()

		start := time.Now()
		status, body := do(t, client, "GET", srv.URL+"/tasks", "")
		if status != http.StatusServiceUnavailable {
			t.Errorf("got %d %s, want 503", status, body)
		}
		if got := time.Since(start); got != 5*time.Second {
			t.Errorf("got %v, want 5s", got)
		}
	})
}

func TestCanceledRequestWritesNothing(t *testing.T) {
	store := fakeStore{list: func(context.Context) ([]task.Task, error) {
		return nil, fmt.Errorf("list tasks: %w", context.Canceled)
	}}
	var logs bytes.Buffer
	handler := api.NewHandler(store, slog.New(slog.NewJSONHandler(&logs, nil)))
	req := httptest.NewRequest("GET", "/tasks", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Body.String(); got != "" {
		t.Errorf("got body %q, want empty", got)
	}
	if strings.Contains(logs.String(), `"level":"ERROR"`) {
		t.Errorf("got error log: %s", logs.String())
	}
}
