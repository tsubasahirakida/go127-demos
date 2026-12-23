package main

import (
	"errors"
	"slices"
	"sync"
	"uuid"
)

// Task は、1件のタスクです。
type Task struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Done  bool      `json:"done"`
}

// TaskPatch は、タスクの変更内容です。nil の項目は変えません。
type TaskPatch struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

// ErrNotFound は、タスクが無いことを表します。
var ErrNotFound = errors.New("task not found")

// Store は、タスクをメモリに持ちます。ゼロ値のまま使えます。
type Store struct {
	mu    sync.Mutex
	tasks []Task
}

// List は、全部のタスクのコピーを返します。
func (s *Store) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tasks)
}

// Get は、id のタスクを返します。
func (s *Store) Get(id uuid.UUID) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return Task{}, ErrNotFound
	}
	return s.tasks[i], nil
}

// Create は、タスクを追加して返します。
func (s *Store) Create(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{ID: uuid.NewV7(), Title: title}
	s.tasks = append(s.tasks, t)
	return t
}

// Update は、id のタスクを p の内容に変えて返します。
func (s *Store) Update(id uuid.UUID, p TaskPatch) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return Task{}, ErrNotFound
	}
	if p.Title != nil {
		s.tasks[i].Title = *p.Title
	}
	if p.Done != nil {
		s.tasks[i].Done = *p.Done
	}
	return s.tasks[i], nil
}

// Delete は、id のタスクを削除します。
func (s *Store) Delete(id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return ErrNotFound
	}
	s.tasks = slices.Delete(s.tasks, i, i+1)
	return nil
}

// index は、呼び出し元がロックした状態で使います。
func (s *Store) index(id uuid.UUID) int {
	return slices.IndexFunc(s.tasks, func(t Task) bool { return t.ID == id })
}
