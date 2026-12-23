package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"uuid"

	_ "modernc.org/sqlite" // "sqlite" という名前でドライバを登録する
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

const schema = `CREATE TABLE IF NOT EXISTS tasks (
	id    TEXT    PRIMARY KEY,
	title TEXT    NOT NULL,
	done  INTEGER NOT NULL DEFAULT 0
)`

// openDB は、SQLite のファイルを開き、テーブルを用意します。
func openDB(ctx context.Context, path string) (*sql.DB, error) {
	// path は起動する人が決める値で、? # % を含まない前提
	dsn := "file:" + path + "?_busy_timeout=5000&_journal_mode=WAL&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// Open は接続を作らないことがあるので、ここで確かめる
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}
	return db, nil
}

// Store は、タスクをデータベースに保存します。
type Store struct {
	db *sql.DB
}

// List は、全部のタスクを作成順に返します。
func (s *Store) List(ctx context.Context) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, title, done FROM tasks ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			return nil, fmt.Errorf("list tasks: scan: %w", err)
		}
		tasks = append(tasks, t)
	}
	// Next が false になった理由が失敗かどうかを確かめる
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

// Get は、id のタスクを返します。
func (s *Store) Get(ctx context.Context, id uuid.UUID) (Task, error) {
	return getTask(ctx, s.db, id)
}

// Create は、タスクを追加して返します。
func (s *Store) Create(ctx context.Context, title string) (Task, error) {
	t := Task{ID: uuid.NewV7(), Title: title}
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO tasks (id, title, done) VALUES (?, ?, ?)", t.ID, t.Title, t.Done)
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", err)
	}
	return t, nil
}

// Update は、id のタスクを p の内容に変えて返します。
// 読んでから書くので、1つのトランザクションにまとめます。
func (s *Store) Update(ctx context.Context, id uuid.UUID, p TaskPatch) (Task, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, fmt.Errorf("update task %s: begin: %w", id, err)
	}
	defer tx.Rollback() // Commit の後は何もしない

	t, err := getTask(ctx, tx, id)
	if err != nil {
		return Task{}, err
	}
	if p.Title != nil {
		t.Title = *p.Title
	}
	if p.Done != nil {
		t.Done = *p.Done
	}
	_, err = tx.ExecContext(ctx,
		"UPDATE tasks SET title = ?, done = ? WHERE id = ?", t.Title, t.Done, t.ID)
	if err != nil {
		return Task{}, fmt.Errorf("update task %s: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return Task{}, fmt.Errorf("update task %s: commit: %w", id, err)
	}
	return t, nil
}

// Delete は、id のタスクを削除します。
func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete task %s: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete task %s: rows affected: %w", id, err)
	}
	if n == 0 {
		return fmt.Errorf("delete task %s: %w", id, ErrNotFound)
	}
	return nil
}

// queryer は、*sql.DB と *sql.Tx の両方が満たします。
type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getTask(ctx context.Context, q queryer, id uuid.UUID) (Task, error) {
	var t Task
	err := q.QueryRowContext(ctx, "SELECT id, title, done FROM tasks WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &t.Done)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, fmt.Errorf("get task %s: %w", id, ErrNotFound)
	}
	if err != nil {
		return Task{}, fmt.Errorf("get task %s: %w", id, err)
	}
	return t, nil
}
