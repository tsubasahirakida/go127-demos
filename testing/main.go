package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Priority はタスクの優先度です。
type Priority int

const (
	Low Priority = iota + 1
	Normal
	High
)

var ErrUnknownPriority = errors.New("unknown priority")

// ParsePriority は、文字列を優先度に変換します。空文字は Normal です。
func ParsePriority(s string) (Priority, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "low":
		return Low, nil
	case "", "normal":
		return Normal, nil
	case "high":
		return High, nil
	}
	return 0, fmt.Errorf("parse priority %q: %w", s, ErrUnknownPriority)
}

// WaitApproval は、承認者の名前が届くのを最大1時間待ちます。
func WaitApproval(ctx context.Context, approved <-chan string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()

	select {
	case name := <-approved:
		return name, nil
	case <-ctx.Done():
		return "", fmt.Errorf("wait approval: %w", ctx.Err())
	}
}

// Remind は、ctx がキャンセルされるまで、interval ごとに notify を呼びます。
func Remind(ctx context.Context, interval time.Duration, notify func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			notify()
		}
	}
}

func run() error {
	p, err := ParsePriority("High")
	if err != nil {
		return err
	}
	fmt.Println(p)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
