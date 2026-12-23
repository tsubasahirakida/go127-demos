// mux は、ServeMux がどのパターンを選ぶかを表示します。
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	for _, pattern := range []string{
		"GET /tasks",
		"GET /tasks/{id}",
		"DELETE /tasks/{id}",
		"GET /tasks/stats",
		"GET /files/{path...}",
		"GET /{$}",
	} {
		// 選ばれたパターンと、取り出した値を返すハンドラを登録する
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "pattern=%q id=%q path=%q", r.Pattern, r.PathValue("id"), r.PathValue("path"))
		})
	}

	for _, req := range []string{
		"GET /",
		"GET /tasks",
		"HEAD /tasks",
		"GET /tasks/",
		"GET /tasks/7",
		"GET /tasks/stats",
		"DELETE /tasks/stats",
		"GET /files/a/b.txt",
		"GET /files",
		"PUT /tasks/7",
		"GET /unknown",
	} {
		method, path, _ := strings.Cut(req, " ")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))

		fmt.Printf("%-20s %d %s", req, rec.Code, strings.TrimSpace(rec.Body.String()))
		for _, name := range []string{"Allow", "Location"} {
			if v := rec.Header().Get(name); v != "" {
				fmt.Printf(" [%s: %s]", name, v)
			}
		}
		fmt.Println()
	}

	fmt.Println("== どちらが具体的か決められない組 ==")
	register(mux, "GET /{kind}/new")
}

// register は、登録時の panic を表示します。
func register(mux *http.ServeMux, pattern string) {
	defer func() {
		if v := recover(); v != nil {
			fmt.Println(v)
		}
	}()
	mux.HandleFunc(pattern, func(http.ResponseWriter, *http.Request) {})
}
