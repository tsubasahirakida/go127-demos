package main

import (
	"errors"
	"testing"
)

func TestParsePriority(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Priority
		wantErr error
	}{
		{name: "小文字", in: "low", want: Low},
		{name: "大文字と前後の空白", in: " HIGH ", want: High},
		{name: "空文字は Normal", in: "", want: Normal},
		{name: "知らない値", in: "urgent", wantErr: ErrUnknownPriority},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePriority(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got err %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// mustParse は、変換に失敗したらテストを止めるヘルパーです。
func mustParse(t *testing.T, s string) Priority {
	t.Helper()
	p, err := ParsePriority(s)
	if err != nil {
		t.Fatalf("ParsePriority(%q): %v", s, err)
	}
	return p
}

func TestPriorityOrder(t *testing.T) {
	low, high := mustParse(t, "low"), mustParse(t, "high")
	if low >= high {
		t.Errorf("got low=%d high=%d, want low < high", low, high)
	}
}

func FuzzParsePriority(f *testing.F) {
	f.Add("high")
	f.Add(" Low ")
	f.Fuzz(func(t *testing.T, s string) {
		p, err := ParsePriority(s)
		if err == nil && (p < Low || p > High) {
			t.Errorf("ParsePriority(%q) = %d, want %d..%d", s, p, Low, High)
		}
	})
}

func BenchmarkParsePriority(b *testing.B) {
	for b.Loop() {
		ParsePriority(" HIGH ")
	}
}
