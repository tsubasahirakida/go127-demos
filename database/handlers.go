package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"uuid"
)

// server は、ハンドラが使う依存をまとめます。
type server struct {
	store *Store
}

// createRequest は、POST /tasks の本文です。
type createRequest struct {
	Title string `json:"title"`
}

// newHandler は、ルートとミドルウェアを組み立てます。
func newHandler(store *Store) http.Handler {
	s := &server{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", s.listTasks)
	mux.HandleFunc("POST /tasks", s.createTask)
	mux.HandleFunc("GET /tasks/{id}", s.getTask)
	mux.HandleFunc("PATCH /tasks/{id}", s.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", s.deleteTask)

	return logRequests(recoverPanic(mux))
}

func (s *server) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.store.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (s *server) createTask(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if !readJSON(w, r, &req) {
		return
	}
	title, problem := checkTitle(req.Title)
	if problem != "" {
		writeValidationError(w, map[string]string{"title": problem})
		return
	}
	t, err := s.store.Create(r.Context(), title)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/tasks/"+t.ID.String())
	writeJSON(w, http.StatusCreated, t)
}

func (s *server) getTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	t, err := s.store.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *server) updateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var patch TaskPatch
	if !readJSON(w, r, &patch) {
		return
	}
	if patch.Title == nil && patch.Done == nil {
		writeValidationError(w, map[string]string{"body": "title or done is required"})
		return
	}
	if patch.Title != nil {
		title, problem := checkTitle(*patch.Title)
		if problem != "" {
			writeValidationError(w, map[string]string{"title": problem})
			return
		}
		patch.Title = &title
	}
	t, err := s.store.Update(r.Context(), id, patch)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *server) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.Delete(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pathID は、パスの {id} を UUID にします。
// UUID でない ID のタスクは無いので、404 を返します。
func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return uuid.UUID{}, false
	}
	return id, true
}

// writeStoreError は、Store のエラーを応答に変えます。
func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return // 利用者が接続を閉じた。応答の届け先がない
	}
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	log.Printf("store: %v", err) // 詳しい内容はログだけに出す
	writeError(w, http.StatusInternalServerError, "internal server error")
}
