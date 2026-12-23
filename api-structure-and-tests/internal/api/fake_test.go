package api_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"example.com/api-structure-and-tests/internal/api"
	"example.com/api-structure-and-tests/internal/task"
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
	srv := httptest.NewTestServer(t, api.NewHandler(store))
	client := srv.Client()

	status, body := do(t, client, "GET", srv.URL+"/tasks", "")
	want := `{"error":"internal server error"}`
	if status != http.StatusInternalServerError || body != want {
		t.Errorf("got %d %s, want 500 %s", status, body, want)
	}
}

func TestPanicBecomes500(t *testing.T) {
	srv := httptest.NewTestServer(t, api.NewHandler(fakeStore{}))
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
		srv := httptest.NewTestServer(t, api.NewHandler(store))
		client := srv.Client()

		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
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
		if got := time.Since(start); got != time.Minute {
			t.Errorf("got %v, want 1m0s", got)
		}
		if got := <-storeErr; !errors.Is(got, context.Canceled) {
			t.Errorf("store got %v, want context canceled", got)
		}
	})
}

func TestCanceledRequestWritesNothing(t *testing.T) {
	store := fakeStore{list: func(context.Context) ([]task.Task, error) {
		return nil, fmt.Errorf("list tasks: %w", context.Canceled)
	}}
	req := httptest.NewRequest("GET", "/tasks", nil)
	rec := httptest.NewRecorder()

	api.NewHandler(store).ServeHTTP(rec, req)

	if got := rec.Body.String(); got != "" {
		t.Errorf("got body %q, want empty", got)
	}
}
