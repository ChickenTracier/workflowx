package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"wf-server/internal/config"
	"wf-server/internal/dto"
	"wf-server/internal/model"
	"wf-server/internal/repository"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestComfyGPTExecutesToolsBeforeProposal(t *testing.T) {
	var mu sync.Mutex
	var requests []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		_ = json.NewDecoder(r.Body).Decode(&request)
		mu.Lock()
		requests = append(requests, request)
		count := len(requests)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if count == 1 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call-1\",\"type\":\"function\",\"function\":{\"name\":\"list_installed_models\",\"arguments\":\"{}\"}}]}}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		answer, _ := json.Marshal(dto.ComfyGPTProposal{Message: "Tools work"})
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", string(answer))
	}))
	defer server.Close()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	if err := db.AutoMigrate(&model.ComfyGPTSettings{}, &model.Conversation{}, &model.ConversationMessage{}); err != nil {
		t.Fatal(err)
	}
	conversations := repository.NewConversationRepo(db)
	llm := NewLLMService(config.LLMConfig{BaseURL: server.URL, Model: "test", Timeout: 5}, t.TempDir())
	svc := NewComfyGPTService(repository.NewComfyGPTRepo(db), llm, nil, &ModelCatalogService{}, conversations)
	if _, err := svc.SaveSettings(dto.ComfyGPTSettingsRequest{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	request := dto.ComfyGPTRequest{Action: "explain", Message: "What models are installed?", DraftID: "draft", ConversationID: "conversation", Revision: "rev", Catalog: testCatalog()}
	var proposalSeen bool
	if err := svc.Chat(context.Background(), 1, request, false, func(event string, value any) error {
		if event == "proposal" {
			proposalSeen = true
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !proposalSeen {
		t.Fatal("Proposal was not emitted")
	}
	stored, err := conversations.Messages("conversation")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) < 2 || stored[len(stored)-1].Content != "Tools work" {
		t.Fatalf("Readable assistant content was not persisted: %#v", stored)
	}
	if !strings.HasPrefix(stored[len(stored)-1].ToolCalls, "[{") {
		t.Fatalf("Tool calls were persisted as strings: %s", stored[len(stored)-1].ToolCalls)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("LLM requests = %d", len(requests))
	}
	if _, ok := requests[0]["tools"]; !ok {
		t.Fatal("Tools were not sent")
	}
	messages, _ := requests[1]["messages"].([]any)
	foundTool := false
	for _, message := range messages {
		if item, ok := message.(map[string]any); ok && item["role"] == "tool" {
			foundTool = true
		}
	}
	if !foundTool {
		t.Fatal("Tool result was not returned to the LLM")
	}
}
