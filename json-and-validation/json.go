package main

import (
	"encoding/json/v2"
	"errors"
	"io"
	"log"
	"net/http"
)

// maxBodyBytes は、受け付ける本文の上限です。
const maxBodyBytes = 4 << 10 // 4 KiB

// errorResponse は、エラーの応答の形です。
type errorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// readJSON は、本文を dst に読み込みます。失敗したら応答を書いて false を返します。
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	err := json.UnmarshalRead(body, dst, json.RejectUnknownMembers(true))
	if err == nil {
		return true
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return false
	}
	log.Printf("read body: %v", err) // 詳しい内容はログだけに出す
	writeError(w, http.StatusBadRequest, "invalid JSON body")
	return false
}

// writeJSON は、v を JSON にして書きます。
func writeJSON(w http.ResponseWriter, status int, v any) {
	// ステータスを書く前に変換すると、失敗を 500 にできる
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("marshal response: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := io.WriteString(w, string(b)+"\n"); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeValidationError(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "validation failed", Fields: fields})
}
