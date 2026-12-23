package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

// server は、ハンドラが使う依存をまとめます。
type server struct {
	store *Store
}

// newHandler は、ルートとミドルウェアを組み立てます。
func newHandler(store *Store) http.Handler {
	s := &server{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", s.listTasks)
	mux.HandleFunc("POST /tasks", s.createTask)
	mux.HandleFunc("GET /tasks/{id}", s.getTask)
	mux.HandleFunc("DELETE /tasks/{id}", s.deleteTask)

	return logRequests(recoverPanic(mux))
}

func (s *server) listTasks(w http.ResponseWriter, r *http.Request) {
	for _, t := range s.store.List() {
		writeTask(w, t)
	}
}

func (s *server) createTask(w http.ResponseWriter, r *http.Request) {
	title := r.PostFormValue("title")
	if title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	t := s.store.Create(title)
	w.Header().Set("Location", "/tasks/"+t.ID)
	w.WriteHeader(http.StatusCreated)
	writeTask(w, t)
}

func (s *server) getTask(w http.ResponseWriter, r *http.Request) {
	t, err := s.store.Get(r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeTask(w, t)
}

func (s *server) deleteTask(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Delete(r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeTask は、タスクを1行のテキストで書く関数です。
func writeTask(w io.Writer, t Task) {
	fmt.Fprintf(w, "%s\t%t\t%s\n", t.ID, t.Done, t.Title)
}

// writeStoreError は、Store のエラーを応答に変えます。
func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	log.Printf("store: %v", err) // 詳しい内容はログだけに出す
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
