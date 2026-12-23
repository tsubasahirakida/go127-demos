// Package api は、タスク管理の HTTP API です。
package api

import (
	"context"
	"net/http"
	"uuid"

	"example.com/api-structure-and-tests/internal/task"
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
	store TaskStore
}

// NewHandler は、ルートとミドルウェアを組み立てます。
func NewHandler(store TaskStore) http.Handler {
	s := &server{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", s.listTasks)
	mux.HandleFunc("POST /tasks", s.createTask)
	mux.HandleFunc("GET /tasks/{id}", s.getTask)
	mux.HandleFunc("PATCH /tasks/{id}", s.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", s.deleteTask)

	return logRequests(recoverPanic(mux))
}
