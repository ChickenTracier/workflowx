package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wf-server/internal/config"
)

func TestLLMCompleteAndPersonaFile(t *testing.T) {
	var request map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Unexpected request: %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "summary"}}}})
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "persona.md"), []byte("persona prompt"), 0o600); err != nil {
		t.Fatal(err)
	}
	client := NewLLMService(config.LLMConfig{BaseURL: server.URL + "/v1", APIKey: "test-key", Model: "gpt-test", SummaryPersonaFile: "persona.md"}, dir)
	if !client.Configured() || client.SummaryPrompt() != "persona prompt" {
		t.Fatalf("Persona was not loaded: %q", client.Error())
	}
	answer, err := client.Complete(context.Background(), []ChatMessage{{Role: "user", Content: "hello"}}, client.SummaryModel())
	if err != nil {
		t.Fatal(err)
	}
	if answer != "summary" || request["model"] != "gpt-test" {
		t.Fatalf("Unexpected completion: %q %#v", answer, request)
	}
}

func TestLLMStreamParsesReasoningAndToolCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"checking \"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call-1\",\"type\":\"function\",\"function\":{\"name\":\"list_installed_models\",\"arguments\":\"{\\\"type\\\":\"}}]}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"arguments\":\"\\\"LORA\\\"}\"}}]}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	client := NewLLMService(config.LLMConfig{BaseURL: server.URL, Model: "test", Timeout: 5}, t.TempDir())
	var thinking string
	_, _, calls, err := client.StreamWithTools(context.Background(), []ChatMessage{{Role: "user", Content: "pick a LoRA"}}, "test", []ToolDefinition{{Type: "function", Function: ToolFunctionDefinition{Name: "list_installed_models", Parameters: map[string]any{"type": "object"}}}}, func(event LLMEvent) error {
		if event.Type == "thinking" {
			thinking = event.Text
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if thinking != "checking " || len(calls) != 1 || calls[0].Function.Name != "list_installed_models" || calls[0].Function.Arguments != `{"type":"LORA"}` {
		t.Fatalf("Unexpected stream result: %q %#v", thinking, calls)
	}
}

func TestLLMErrorAndMissingPersona(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad key", http.StatusUnauthorized)
	}))
	defer server.Close()
	client := NewLLMService(config.LLMConfig{BaseURL: server.URL, APIKey: "test-key", Model: "gpt-test"}, t.TempDir())
	if _, err := client.Complete(context.Background(), []ChatMessage{{Role: "user", Content: "hello"}}, "gpt-test"); err == nil || !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("Expected API error, got %v", err)
	}
	missing := NewLLMService(config.LLMConfig{BaseURL: server.URL, Model: "gpt-test", SummaryPersonaFile: "missing.md"}, t.TempDir())
	if missing.Configured() || !strings.Contains(missing.Error(), "missing.md") {
		t.Fatalf("Missing persona was not reported: %q", missing.Error())
	}
}
