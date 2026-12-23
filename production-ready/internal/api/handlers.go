package api

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	"example.com/production-ready/internal/task"
)

// createRequest は、POST /tasks の本文です。
type createRequest struct {
	Title string `json:"title"`
}

func (s *server) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.store.List(r.Context())
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, tasks)
}

func (s *server) createTask(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if !s.readJSON(w, r, &req) {
		return
	}
	title, problem := checkTitle(req.Title)
	if problem != "" {
		s.writeValidationError(w, map[string]string{"title": problem})
		return
	}
	t, err := s.store.Create(r.Context(), title)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/tasks/"+t.ID.String())
	s.writeJSON(w, http.StatusCreated, t)
}

func (s *server) getTask(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r)
	if !ok {
		return
	}
	t, err := s.store.Get(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, t)
}

func (s *server) updateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r)
	if !ok {
		return
	}
	var patch task.Patch
	if !s.readJSON(w, r, &patch) {
		return
	}
	if patch.Title == nil && patch.Done == nil {
		s.writeValidationError(w, map[string]string{"body": "title or done is required"})
		return
	}
	if patch.Title != nil {
		title, problem := checkTitle(*patch.Title)
		if problem != "" {
			s.writeValidationError(w, map[string]string{"title": problem})
			return
		}
		patch.Title = &title
	}
	t, err := s.store.Update(r.Context(), id, patch)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, t)
}

func (s *server) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.Delete(r.Context(), id); err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pathID は、パスの {id} を UUID にします。
// UUID でない ID のタスクは無いので、404 を返します。
func (s *server) pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		s.writeError(w, http.StatusNotFound, "task not found")
		return uuid.UUID{}, false
	}
	return id, true
}

// writeStoreError は、Store のエラーを応答に変えます。
func (s *server) writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return // 利用者が接続を閉じた。応答の届け先がない
	}
	if errors.Is(err, task.ErrNotFound) {
		s.writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		s.logger.Warn("request timeout", "error", err)
		s.writeError(w, http.StatusServiceUnavailable, "request timed out")
		return
	}
	s.logger.Error("store", "error", err) // 詳しい内容はログだけに出す
	s.writeError(w, http.StatusInternalServerError, "internal server error")
}
