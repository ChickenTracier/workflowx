package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"wf-server/internal/config"
)

func TestOpenAIEmbeddingIndicesAndNoImplicitLocalService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			t.Errorf("Wrong endpoint: %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"data":[{"index":1,"embedding":[0,1]},{"index":0,"embedding":[1,0]}]}`)
	}))
	defer server.Close()
	service := NewEmbeddingService(config.ComfyGPTConfig{EmbeddingBaseURL: server.URL})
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
