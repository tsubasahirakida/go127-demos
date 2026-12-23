package main

import (
	"errors"
	"slices"
	"strconv"
	"sync"
)

// Task は、1件のタスクです。
type Task struct {
	ID    string
	Title string
	Done  bool
}

// ErrNotFound は、タスクが無いことを表します。
var ErrNotFound = errors.New("task not found")

// Store は、タスクをメモリに持ちます。ゼロ値のまま使えます。
type Store struct {
	mu     sync.Mutex
	tasks  []Task
	lastID int
}

// List は、全部のタスクのコピーを返します。
func (s *Store) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tasks)
}

// Get は、id のタスクを返します。
func (s *Store) Get(id string) (Task, error) {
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
	s.lastID++
	t := Task{ID: strconv.Itoa(s.lastID), Title: title}
	s.tasks = append(s.tasks, t)
	return t
}

// Delete は、id のタスクを削除します。
func (s *Store) Delete(id string) error {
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
func (s *Store) index(id string) int {
	return slices.IndexFunc(s.tasks, func(t Task) bool { return t.ID == id })
}
