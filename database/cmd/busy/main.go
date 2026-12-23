// busy は、同時に書き込むときに、接続の設定で結果がどう変わるかを表示します。
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "busy")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	configs := []struct {
		name   string
		params string
	}{
		{"指定なし", "?_journal_mode=WAL"},
		{"busy_timeout", "?_journal_mode=WAL&_busy_timeout=5000"},
		{"busy_timeout + immediate", "?_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate"},
	}
	for i, c := range configs {
		dsn := "file:" + filepath.Join(dir, fmt.Sprintf("%d.db", i)) + c.params
		if err := increment(ctx, c.name, dsn); err != nil {
			return err
		}
	}
	return nil
}

// increment は、50個の goroutine が「読んで、1足して、書く」を1回ずつ行います。
func increment(ctx context.Context, name, dsn string) error {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, "CREATE TABLE counter (n INTEGER); INSERT INTO counter VALUES (0)"); err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		failures int
		first    error
	)
	for range 50 {
		wg.Go(func() {
			if err := addOne(ctx, db); err != nil {
				mu.Lock()
				defer mu.Unlock()
				failures++
				if first == nil {
					first = err
				}
			}
		})
	}
	wg.Wait()

	var n int
	if err := db.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n); err != nil {
		return fmt.Errorf("read: %w", err)
	}
	fmt.Printf("%s: 値=%d 失敗=%d\n", name, n, failures)
	if first != nil {
		fmt.Println("  最初のエラー:", first)
	}
	return nil
}

func addOne(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, "SELECT n FROM counter").Scan(&n); err != nil {
		return fmt.Errorf("select: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE counter SET n = ?", n+1); err != nil {
		return fmt.Errorf("update: %w", err)
	}
	return tx.Commit()
}
