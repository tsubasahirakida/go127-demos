package api

import (
	"encoding/json/v2"
	"errors"
	"io"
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
func (s *server) readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	err := json.UnmarshalRead(body, dst, json.RejectUnknownMembers(true))
	if err == nil {
		return true
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		s.writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return false
	}
	s.logger.Info("read body", "error", err) // 詳しい内容はログだけに出す
	s.writeError(w, http.StatusBadRequest, "invalid JSON body")
	return false
}

// writeJSON は、v を JSON にして書きます。
func (s *server) writeJSON(w http.ResponseWriter, status int, v any) {
	// ステータスを書く前に変換すると、失敗を 500 にできる
	b, err := json.Marshal(v)
	if err != nil {
		s.logger.Error("marshal response", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := io.WriteString(w, string(b)+"\n"); err != nil {
		s.logger.Info("write response", "error", err)
	}
}

func (s *server) writeError(w http.ResponseWriter, status int, message string) {
	s.writeJSON(w, status, errorResponse{Error: message})
}

func (s *server) writeValidationError(w http.ResponseWriter, fields map[string]string) {
	s.writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "validation failed", Fields: fields})
}
