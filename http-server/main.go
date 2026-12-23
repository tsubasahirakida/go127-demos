package main

import (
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
	flag.Parse()

	store := &Store{}
	store.Create("牛乳を買う")

	log.Printf("listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, newHandler(store)); err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}
