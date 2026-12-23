// tx は、SQL の組み立て方と、トランザクションの取り消しを表示します。
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "tx")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	defer os.RemoveAll(dir)
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "demo.db"))
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `CREATE TABLE tasks (owner TEXT, title TEXT NOT NULL);
		INSERT INTO tasks VALUES ('alice', '牛乳を買う'), ('bob', '給与を確認する')`)
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	owner := "alice' OR '1'='1" // 利用者が送ってきた値
	fmt.Println("== 文字列をつなげる ==")
	// 悪い例：入力を SQL の文字列につなげている（実際のコードでは書かない）
	if err := printTitles(ctx, db, "SELECT title FROM tasks WHERE owner = '"+owner+"'"); err != nil {
		return err
	}
	fmt.Println("== プレースホルダ ==")
	if err := printTitles(ctx, db, "SELECT title FROM tasks WHERE owner = ?", owner); err != nil {
		return err
	}

	fmt.Println("== 2件目が失敗するトランザクション ==")
	if err := addBoth(ctx, db, "本を返す", nil); err != nil {
		fmt.Println("失敗:", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM tasks").Scan(&n); err != nil {
		return fmt.Errorf("count: %w", err)
	}
	fmt.Println("件数:", n)
	return nil
}

func printTitles(ctx context.Context, db *sql.DB, query string, args ...any) error {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("query: %w", err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
		fmt.Println(" ", title)
		n++
	}
	fmt.Println("  件数:", n)
	return rows.Err()
}

// addBoth は、2件をまとめて追加します。片方でも失敗したら、どちらも残しません。
func addBoth(ctx context.Context, db *sql.DB, first, second any) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	for _, title := range []any{first, second} {
		if _, err := tx.ExecContext(ctx, "INSERT INTO tasks VALUES ('alice', ?)", title); err != nil {
			return fmt.Errorf("insert: %w", err)
		}
	}
	return tx.Commit()
}
