// Package api は、タスク管理の HTTP API です。
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"example.com/production-ready/internal/task"
)

// TaskStore は、ハンドラが必要とする操作です。*task.Store が満たします。
type TaskStore interface {
	List(ctx context.Context) ([]task.Task, error)
	Get(ctx context.Context, id uuid.UUID) (task.Task, error)
	Create(ctx context.Context, title string) (task.Task, error)
	Update(ctx context.Context, id uuid.UUID, p task.Patch) (task.Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// server は、ハンドラが使う依存をまとめます。
type server struct {
	store  TaskStore
	logger *slog.Logger
}

// requestTimeout は、1件のリクエストの処理にかけてよい時間です。
const requestTimeout = 5 * time.Second

// NewHandler は、ルートとミドルウェアを組み立てます。
func NewHandler(store TaskStore, logger *slog.Logger) http.Handler {
	s := &server{store: store, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", s.listTasks)
	mux.HandleFunc("POST /tasks", s.createTask)
	mux.HandleFunc("GET /tasks/{id}", s.getTask)
	mux.HandleFunc("PATCH /tasks/{id}", s.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", s.deleteTask)

	// ブラウザからの、別オリジンの書き込みを拒否する
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.writeError(w, http.StatusForbidden, "cross-origin request rejected")
	}))

	h := withTimeout(requestTimeout, mux)
	h = protection.Handler(h)
	h = s.recoverPanic(h)
	return s.logRequests(h)
}
