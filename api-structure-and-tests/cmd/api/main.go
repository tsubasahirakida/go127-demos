package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"example.com/api-structure-and-tests/internal/api"
	"example.com/api-structure-and-tests/internal/task"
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

	store, err := task.Open(context.Background(), *dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	log.Printf("listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, api.NewHandler(store)); err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}
