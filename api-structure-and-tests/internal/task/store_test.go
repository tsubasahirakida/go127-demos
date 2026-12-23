package task_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"uuid"

	"example.com/api-structure-and-tests/internal/task"
)

// newStore は、テストごとに空のデータベースを作ります。
func newStore(t *testing.T) *task.Store {
	t.Helper()
	store, err := task.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return store
}

func TestStore(t *testing.T) {
	store := newStore(t)
	ctx := t.Context()

	created, err := store.Create(ctx, "牛乳を買う")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	done := true
	if _, err := store.Update(ctx, created.ID, task.Patch{Done: &done}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want := task.Task{ID: created.ID, Title: "牛乳を買う", Done: true}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if err := store.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestStoreErrors(t *testing.T) {
	store := newStore(t)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name string
		run  func() error
		want error
	}{
		{"無い ID の取得", func() error {
			_, err := store.Get(t.Context(), uuid.New())
			return err
		}, task.ErrNotFound},
		{"無い ID の更新", func() error {
			_, err := store.Update(t.Context(), uuid.New(), task.Patch{})
			return err
		}, task.ErrNotFound},
		{"無い ID の削除", func() error {
			return store.Delete(t.Context(), uuid.New())
		}, task.ErrNotFound},
		{"キャンセル済みの context", func() error {
			_, err := store.List(canceled)
			return err
		}, context.Canceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}
