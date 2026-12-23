package api

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 非公開の recoverPanic を使うので、このファイルは package api です。
func TestPanicAfterWriteAbortsResponse(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "partial")
		panic("after write")
	})
	srv := httptest.NewTestServer(t, (&server{logger: slog.New(slog.DiscardHandler)}).recoverPanic(h))

	res, err := srv.Client().Get("http://example.com/")
	if err == nil {
		defer res.Body.Close()
		if body, err := io.ReadAll(res.Body); err == nil {
			t.Errorf("got %s %q, want error", res.Status, body)
		}
	}
}
