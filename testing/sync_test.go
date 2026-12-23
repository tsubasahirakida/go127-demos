package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitApprovalTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err := WaitApproval(t.Context(), make(chan string))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got err %v, want %v", err, context.DeadlineExceeded)
		}
		t.Log("経過:", time.Since(start))
	})
}

func TestWaitApprovalInTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		approved := make(chan string)
		go func() {
			time.Sleep(59 * time.Minute)
			approved <- "佐藤"
		}()

		got, err := WaitApproval(t.Context(), approved)
		if err != nil {
			t.Fatalf("got err %v, want nil", err)
		}
		if got != "佐藤" {
			t.Errorf("got %q, want %q", got, "佐藤")
		}
	})
}

func TestRemind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		count := 0
		go Remind(ctx, time.Minute, func() { count++ })

		synctest.Sleep(3 * time.Minute)
		if count != 3 {
			t.Errorf("got %d, want %d", count, 3)
		}

		cancel()
		synctest.Wait() // Remind が戻るのを待つ
	})
}
