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
	"time"

	"wf-server/internal/config"
	"wf-server/internal/dto"
	"wf-server/internal/model"
	"wf-server/internal/repository"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func testCatalog() map[string]dto.ComfyNodeDefinition {
	return map[string]dto.ComfyNodeDefinition{
		"Source": {Input: map[string]map[string]json.RawMessage{"required": {"filename": json.RawMessage(`[["model.safetensors"]]`)}}, Output: []string{"MODEL"}},
		"Sink":   {Input: map[string]map[string]json.RawMessage{"required": {"model": json.RawMessage(`["MODEL"]`), "strength": json.RawMessage(`["FLOAT",{"min":0,"max":1}]`)}}, Output: []string{}},
	}
}

func testPrompt() map[string]dto.ComfyPromptNode {
	return map[string]dto.ComfyPromptNode{
		"1": {ClassType: "Source", Inputs: map[string]any{"filename": "model.safetensors"}},
		"2": {ClassType: "Sink", Inputs: map[string]any{"model": []any{"1", float64(0)}, "strength": float64(0.5)}},
	}
}

func TestComfyGraphOperationsAndValidation(t *testing.T) {
	catalog, original := testCatalog(), testPrompt()
	proposal := &dto.ComfyGPTProposal{Message: "Changed strength", Operations: []dto.ComfyGraphOperation{{Op: "set_widget", NodeID: "2", WidgetName: "strength", Value: float64(0.8)}}}
	request := dto.ComfyGPTRequest{Action: "edit", Revision: "revision-1", Prompt: original, Catalog: catalog}
	if err := validateProposal(request, proposal); err != nil {
		t.Fatal(err)
	}
	if original["2"].Inputs["strength"] != float64(0.5) || proposal.BaseRevision != "revision-1" {
		t.Fatal("Validation mutated the original or lost the revision")
	}
	for _, operation := range []dto.ComfyGraphOperation{
		{Op: "set_widget", NodeID: "2", WidgetName: "strength", Value: float64(2)},
		{Op: "connect", NodeID: "2", Input: "model", FromID: "missing", Output: 0},
		{Op: "connect", NodeID: "2", Input: "model", FromID: "1", Output: 3},
		{Op: "set_widget", NodeID: "1", WidgetName: "filename", Value: "wrong.safetensors"},
		{Op: "add_node", NodeID: "1", ClassType: "Source"},
		{Op: "execute_code", NodeID: "1"},
	} {
		p := &dto.ComfyGPTProposal{Message: "Edit", Operations: []dto.ComfyGraphOperation{operation}}
		if validateProposal(request, p) == nil {
			t.Fatalf("Invalid operation accepted: %#v", operation)
		}
	}
	encoded, err := json.Marshal(dto.ComfyGraphOperation{Op: "connect", NodeID: "2", Input: "model", FromID: "1", Output: 0})
	if err != nil || !strings.Contains(string(encoded), `"output":0`) {
		t.Fatal("Output slot zero was lost on the wire")
	}
}

func TestAstrbotStreamLargeResponseAndCancellation(t *testing.T) {
	seen := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"type\":\"session_id\",\"session_id\":\"session-1\"}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		data, _ := json.Marshal(AstrbotEvent{Type: "plain", Data: strings.Repeat("x", 100000)})
		fmt.Fprintf(w, "data: %s\n\n", data)
	}))
	defer server.Close()
	client := &AstrbotService{baseURL: server.URL, client: server.Client()}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- client.ChatStream(ctx, ChatRequest{}, func(event AstrbotEvent) error {
			if event.Type == "session_id" {
				close(seen)
			}
			if event.Type == "plain" && len(event.Data) != 100000 {
				return fmt.Errorf("Large response was truncated")
			}
			return nil
		})
	}()
	select {
	case <-seen:
		close(release)
	case <-ctx.Done():
		t.Fatal("First event was buffered until completion")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	canceled, stop := context.WithCancel(context.Background())
	stop()
	if err := client.ChatStream(canceled, ChatRequest{}, func(AstrbotEvent) error { return nil }); err == nil {
		t.Fatal("Canceled request was sent")
	}
}

func TestComfyGPTPersonaIsolationAndEmbeddingCache(t *testing.T) {
	var mu sync.Mutex
	var requests []ChatRequest
	var embeddings int
	astrbot := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if strings.HasSuffix(r.URL.Path, "config-profiles") {
				fmt.Fprint(w, `{"status":"ok","data":{"info_list":[{"id":"cfg","name":"GPT"}]}}`)
			} else {
				fmt.Fprint(w, `{"status":"ok","data":[{"persona_id":"ComfyGPT"}]}`)
			}
			return
		}
		var request ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		mu.Lock()
		requests = append(requests, request)
		count := len(requests)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if request.Message == "/new" {
			fmt.Fprintf(w, "data: {\"type\":\"session_id\",\"session_id\":\"session-%d\"}\n\n", count)
			return
		}
		if strings.HasPrefix(request.Message, "persona ") {
			fmt.Fprint(w, "data: {\"type\":\"plain\",\"data\":\"Persona switched\"}\n\n")
			return
		}
		answer, _ := json.Marshal(dto.ComfyGPTProposal{Message: "Generated workflow", Workflow: testPrompt()})
		first, _ := json.Marshal(AstrbotEvent{Type: "plain", Data: string(answer[:len(answer)/2])})
		last := string(answer[len(answer)/2:])
		if count%2 == 0 {
			last = string(answer)
		}
		event, _ := json.Marshal(AstrbotEvent{Type: "plain", Data: last})
		fmt.Fprintf(w, "data: %s\n\ndata: %s\n\n", first, event)
	}))
	defer astrbot.Close()
	embed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Input   []string       `json:"input"`
			Options map[string]int `json:"options"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		if request.Options["num_gpu"] != 0 {
			t.Error("Embedding did not request CPU execution")
		}
		mu.Lock()
		embeddings++
		mu.Unlock()
		vectors := make([][]float64, len(request.Input))
		for i := range vectors {
			vectors[i] = []float64{1, float64(i + 1)}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vectors})
	}))
	defer embed.Close()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	if err := db.AutoMigrate(&model.ComfyGPTSettings{}); err != nil {
		t.Fatal(err)
	}
	client := &AstrbotService{baseURL: astrbot.URL, client: astrbot.Client()}
	svc := NewComfyGPTService(repository.NewComfyGPTRepo(db), client, NewEmbeddingService(config.ComfyGPTConfig{EmbeddingBaseURL: embed.URL, EmbeddingFormat: "ollama"}))
	if _, err := svc.SaveSettings(dto.ComfyGPTSettingsRequest{Enabled: true, ConfigID: "cfg", PersonaID: "ComfyGPT"}); err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][2]string{{"draft-a", "conversation-a"}, {"draft-a", "conversation-a"}, {"draft-b", "conversation-b"}} {
		request := dto.ComfyGPTRequest{Action: "generate", Message: "Generate", DraftID: ids[0], ConversationID: ids[1], Revision: "revision", Catalog: testCatalog()}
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
			t.Fatal("Validated proposal was not delivered")
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if embeddings != 4 {
		t.Fatalf("Catalog was not cached: embedding requests = %d", embeddings)
	}
	var usernames []string
	for _, request := range requests {
		if request.Message == "/new" {
			usernames = append(usernames, request.Username)
		}
		if request.ConfigID != "cfg" || request.ConfigName != "GPT" {
			t.Fatal("Profile was lost")
		}
		if request.Message == "persona ComfyGPT" && request.SessionID == "" {
			t.Fatal("Persona switched without a private session")
		}
	}
	if len(usernames) != 2 || usernames[0] == usernames[1] {
		t.Fatal("Draft conversations share an AstrBot identity")
	}
}
