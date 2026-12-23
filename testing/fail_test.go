//go:build demofail

// このファイルは、失敗の表示を見るためのものです。
// go test -tags demofail を指定したときだけ使われます。
package main

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func checkPlain(t *testing.T, got, want Priority) {
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func checkHelper(t *testing.T, got, want Priority) {
	t.Helper()
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestFailHelper(t *testing.T) {
	checkPlain(t, mustParse(t, "low"), High)
	checkHelper(t, mustParse(t, "low"), High)
}

func TestFailNoCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// キャンセルされない context を渡すので、Remind は戻らない。
		go Remind(context.Background(), time.Minute, func() {})
		time.Sleep(time.Minute)
	})
}
