// pool は、*sql.DB が接続プールであることを、メモリ上の SQLite で表示します。
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, "CREATE TABLE tasks (title TEXT)"); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	fmt.Println("== 接続を1つ使っている間に、別の接続で読む ==")
	conn, err := db.Conn(ctx) // プールから接続を1つ借りたままにする
	if err != nil {
		return fmt.Errorf("conn: %w", err)
	}
	count(ctx, db)
	fmt.Println("開いている接続:", db.Stats().OpenConnections)

	fmt.Println("== 開き直して、テーブルを作る前に上限を1にする ==")
	if err := conn.Close(); err != nil { // 閉じるのではなく、プールに返す
		return fmt.Errorf("close conn: %w", err)
	}
	db.Close()

	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, "CREATE TABLE tasks (title TEXT)"); err != nil {
		return fmt.Errorf("create: %w", err)
	}
	count(ctx, db)
	fmt.Println("開いている接続:", db.Stats().OpenConnections)

	fmt.Println("== 上限1で、トランザクション中に db を使う ==")
	tx, err := db.BeginTx(ctx, nil) // 唯一の接続を tx が持つ
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	count(short, db) // 空きを待ち続ける
	return nil
}

func count(ctx context.Context, db *sql.DB) {
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM tasks").Scan(&n); err != nil {
		fmt.Println("読めない:", err)
		return
	}
	fmt.Println("件数:", n)
}
