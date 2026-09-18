package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatReturnsJSONErrorAndPassesConfig(t *testing.T) {
	requests := make(chan ChatRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		requests <- req
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"error","message":"config not found"}`))
	}))
	defer server.Close()

	service := &AstrbotService{baseURL: server.URL, client: server.Client()}
	_, err := service.Chat("user", "", "hello", "config-id", "config-name")
	if err == nil || !strings.Contains(err.Error(), "config not found") {
		t.Fatalf("expected AstrBot error, got %v", err)
	}
	req := <-requests
	if req.ConfigID != "config-id" || req.ConfigName != "config-name" {
		t.Fatalf("config was not passed: %#v", req)
	}
}
