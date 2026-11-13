package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"wf-server/internal/config"
)

func TestOpenAIEmbeddingIndicesAndAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			t.Errorf("Wrong endpoint: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Missing embedding API key: %q", r.Header.Get("Authorization"))
		}
		var request struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		if request.Model != "text-embedding-3-small" || len(request.Input) != 2 {
			t.Errorf("Unexpected embedding request: %#v", request)
		}
		fmt.Fprint(w, `{"data":[{"index":1,"embedding":[0,1]},{"index":0,"embedding":[1,0]}]}`)
	}))
	defer server.Close()
	service := NewEmbeddingService(config.ComfyGPTConfig{EmbeddingBaseURL: server.URL, EmbeddingAPIKey: "test-key"})
	vectors, err := service.Embed(context.Background(), []string{"first", "second"})
	if err != nil {
		t.Fatal(err)
	}
	if vectors[0][0] != 1 || vectors[1][1] != 1 {
		t.Fatal("Embedding order did not follow indices")
	}
	if _, err := NewEmbeddingService(config.ComfyGPTConfig{}).Embed(context.Background(), []string{"test"}); err == nil {
		t.Fatal("Unconfigured embedding attempted an implicit local connection")
	}
}

func TestEmbeddingEndpointNormalization(t *testing.T) {
	for base, want := range map[string]string{
		"https://api.openai.com":                "https://api.openai.com/v1/embeddings",
		"https://api.openai.com/v1":             "https://api.openai.com/v1/embeddings",
		"https://api.openai.com/v1/":            "https://api.openai.com/v1/embeddings",
		"https://gateway.example/openai":        "https://gateway.example/openai/v1/embeddings",
		"https://gateway.example/v1/embeddings": "https://gateway.example/v1/embeddings",
	} {
		if got := embeddingEndpoint(base); got != want {
			t.Fatalf("embeddingEndpoint(%q) = %q, want %q", base, got, want)
		}
	}
}
