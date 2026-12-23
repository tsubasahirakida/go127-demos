package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/api-structure-and-tests/internal/api"
	"example.com/api-structure-and-tests/internal/task"
)

// newTestAPI は、本物の SQLite を使うサーバを作り、クライアントと URL を返します。
func newTestAPI(t *testing.T) (*http.Client, string) {
	t.Helper()
	store, err := task.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	srv := httptest.NewTestServer(t, api.NewHandler(store))
	client := srv.Client() // srv.URL は、Client を呼んだ後に入る
	return client, srv.URL
}

// do は、リクエストを送り、ステータスと本文を返します。
func do(t *testing.T, client *http.Client, method, url, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res.StatusCode, strings.TrimSpace(string(b))
}

func TestCreateTaskErrors(t *testing.T) {
	client, url := newTestAPI(t)

	tests := []struct {
		name     string
		body     string
		status   int
		wantBody string
	}{
		{"壊れた JSON", `{"title":`, 400, `{"error":"invalid JSON body"}`},
		{"重複キー", `{"title":"a","title":"b"}`, 400, `{"error":"invalid JSON body"}`},
		{"未知の項目", `{"title":"a","admin":true}`, 400, `{"error":"invalid JSON body"}`},
		{"後ろに余分な値", `{"title":"a"} {}`, 400, `{"error":"invalid JSON body"}`},
		{"大きすぎる", `{"title":"` + strings.Repeat("a", 5000) + `"}`, 413, `{"error":"request body too large"}`},
		{"空白だけ", `{"title":"  "}`, 422, `{"error":"validation failed","fields":{"title":"required"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := do(t, client, "POST", url+"/tasks", tt.body)
			if status != tt.status || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.status, tt.wantBody)
			}
		})
	}

	// どの失敗でも、何も保存されていない
	if _, body := do(t, client, "GET", url+"/tasks", ""); body != "[]" {
		t.Errorf("got %s, want []", body)
	}
}

func TestCreateAndUpdate(t *testing.T) {
	client, url := newTestAPI(t)

	req, err := http.NewRequestWithContext(t.Context(), "POST", url+"/tasks", strings.NewReader(`{"title":"牛乳を買う"}`))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("got status %d, want %d", res.StatusCode, http.StatusCreated)
	}
	location := res.Header.Get("Location")

	status, body := do(t, client, "PATCH", url+location, `{"done":true}`)
	if status != http.StatusOK || !strings.Contains(body, `"done":true`) {
		t.Errorf("got %d %s", status, body)
	}
}
