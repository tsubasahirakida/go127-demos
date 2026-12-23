// Package task は、タスクの型と、SQLite への保存を扱います。
package task

import (
	"errors"
	"uuid"
)

// Task は、1件のタスクです。
type Task struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Done  bool      `json:"done"`
}

// Patch は、タスクの変更内容です。nil の項目は変えません。
type Patch struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

// ErrNotFound は、タスクが無いことを表します。
var ErrNotFound = errors.New("task not found")
