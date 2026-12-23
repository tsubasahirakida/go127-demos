package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:8080", "待ち受けるアドレス")
	dbPath := flag.String("db", "tasks.db", "SQLite のファイル")
	flag.Parse()

	db, err := openDB(context.Background(), *dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	log.Printf("listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, newHandler(&Store{db: db})); err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}
