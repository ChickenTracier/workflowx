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

func TestValidateProposalUsesInstalledDownloaderAlias(t *testing.T) {
	catalog := map[string]dto.ComfyNodeDefinition{
		"CheckpointLoaderSimple": {
			Input: map[string]map[string]json.RawMessage{
				"required": {"ckpt_name": json.RawMessage(`[["100-model.safetensors","200-model.safetensors"]]`)},
			},
		},
	}
	proposal := &dto.ComfyGPTProposal{
		Message: "Use the installed file",
		Workflow: map[string]dto.ComfyPromptNode{
			"1": {ClassType: "CheckpointLoaderSimple", Inputs: map[string]any{"ckpt_name": "model.safetensors"}},
		},
	}
	request := dto.ComfyGPTRequest{Action: "generate", Revision: "revision-1", Catalog: catalog}
	if err := validateProposal(request, proposal); err != nil {
		t.Fatal(err)
	}
	if got := proposal.Workflow["1"].Inputs["ckpt_name"]; got != "200-model.safetensors" {
		t.Fatalf("Installed alias was not applied: %#v", got)
	}
}

func TestValidateProposalCanonicalizesEditWidget(t *testing.T) {
	catalog := map[string]dto.ComfyNodeDefinition{
		"CheckpointLoaderSimple": {
			Input: map[string]map[string]json.RawMessage{
				"required": {"ckpt_name": json.RawMessage(`[["123-model.safetensors"]]`)},
			},
		},
	}
	request := dto.ComfyGPTRequest{
		Action:   "edit",
		Revision: "revision-1",
		Catalog:  catalog,
		Prompt: map[string]dto.ComfyPromptNode{
			"1": {ClassType: "CheckpointLoaderSimple", Inputs: map[string]any{"ckpt_name": "old-model.safetensors"}},
		},
	}
	proposal := &dto.ComfyGPTProposal{
		Message: "Change the checkpoint",
		Operations: []dto.ComfyGraphOperation{
			{Op: "set_widget", NodeID: "1", WidgetName: "ckpt_name", Value: "model.safetensors"},
		},
	}
	if err := validateProposal(request, proposal); err != nil {
		t.Fatal(err)
	}
	if got := proposal.Operations[0].Value; got != "123-model.safetensors" {
		t.Fatalf("Edit alias was not applied: %#v", got)
	}
}

func TestConnectedInputRequiresDisconnect(t *testing.T) {
	catalog := map[string]dto.ComfyNodeDefinition{
		"PrimitiveInt":     {Input: map[string]map[string]json.RawMessage{"required": {"value": json.RawMessage(`["INT"]`)}}, Output: []string{"INT"}},
		"EmptyLatentImage": {Input: map[string]map[string]json.RawMessage{"required": {"width": json.RawMessage(`["INT"]`), "height": json.RawMessage(`["INT"]`), "batch_size": json.RawMessage(`["INT"]`)}}, Output: []string{"LATENT"}},
	}
	prompt := map[string]dto.ComfyPromptNode{
		"1": {ClassType: "PrimitiveInt", Inputs: map[string]any{"value": float64(512)}},
		"2": {ClassType: "EmptyLatentImage", Inputs: map[string]any{"width": []any{"1", float64(0)}, "height": float64(512), "batch_size": float64(1)}},
	}
	request := dto.ComfyGPTRequest{Action: "edit", Revision: "revision-1", Prompt: prompt, Catalog: catalog}
	linked := &dto.ComfyGPTProposal{Message: "Change width", Operations: []dto.ComfyGraphOperation{{Op: "set_widget", NodeID: "2", WidgetName: "width", Value: float64(768)}}}
	if validateProposal(request, linked) == nil {
		t.Fatal("Connected input accepted a widget edit")
	}
	disconnected := &dto.ComfyGPTProposal{Message: "Disconnect then change width", Operations: []dto.ComfyGraphOperation{
		{Op: "disconnect", NodeID: "2", Input: "width"},
		{Op: "set_widget", NodeID: "2", WidgetName: "width", Value: float64(768)},
	}}
	if err := validateProposal(request, disconnected); err != nil {
		t.Fatal(err)
	}
	projected, err := projectOperations(prompt, disconnected.Operations, catalog)
	if err != nil {
		t.Fatal(err)
	}
	if projected["2"].Inputs["width"] != float64(768) {
		t.Fatalf("Disconnect was not applied before set_widget: %#v", projected["2"].Inputs["width"])
	}
}

func TestLLMStreamLargeResponseAndCancellation(t *testing.T) {
	seen := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		data, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": strings.Repeat("x", 100000)}}}})
		fmt.Fprintf(w, "data: %s\n\n", data)
	}))
	defer server.Close()
	client := NewLLMService(config.LLMConfig{BaseURL: server.URL, Model: "test", Timeout: 5}, t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- func() error {
			_, err := client.Stream(ctx, []ChatMessage{{Role: "user", Content: "hello"}}, "test", func(answer string) error {
				if answer == "x" {
					close(seen)
				}
				return nil
			})
			return err
		}()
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
	if _, err := client.Stream(canceled, []ChatMessage{{Role: "user", Content: "hello"}}, "test", nil); err == nil {
		t.Fatal("Canceled request was sent")
	}
}

func TestComfyGPTHistoryEmbeddingAndRepair(t *testing.T) {
	var mu sync.Mutex
	var requests []map[string]any
	var embeddings int
	chat := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Unexpected LLM request: %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		mu.Lock()
		requests = append(requests, request)
		count := len(requests)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		answer, _ := json.Marshal(dto.ComfyGPTProposal{Message: "Generated workflow", Workflow: testPrompt()})
		first, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": string(answer[:len(answer)/2])}}}})
		last, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": string(answer[len(answer)/2:])}}}})
		if count%2 == 0 {
			last, _ = json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": string(answer)}}}})
		}
		fmt.Fprintf(w, "data: %s\n\ndata: %s\n\n", first, last)
	}))
	defer chat.Close()
	embed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Unexpected embedding request: %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		var request struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		mu.Lock()
		embeddings++
		mu.Unlock()
		data := make([]map[string]any, len(request.Input))
		for i := range data {
			data[i] = map[string]any{"index": i, "embedding": []float64{1, float64(i + 1)}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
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
	llm := NewLLMService(config.LLMConfig{BaseURL: chat.URL, APIKey: "test-key", Model: "test", Timeout: 5}, t.TempDir())
	svc := NewComfyGPTService(repository.NewComfyGPTRepo(db), llm, NewEmbeddingService(config.ComfyGPTConfig{EmbeddingBaseURL: embed.URL, EmbeddingAPIKey: "test-key"}), nil, nil)
	if _, err := svc.SaveSettings(dto.ComfyGPTSettingsRequest{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][2]string{{"draft-a", "conversation-a"}, {"draft-a", "conversation-a"}, {"draft-b", "conversation-b"}} {
		request := dto.ComfyGPTRequest{Action: "generate", Message: "Generate", DraftID: ids[0], ConversationID: ids[1], Revision: "revision", Catalog: testCatalog(), History: []dto.ComfyChatTurn{{Role: "user", Content: "prior turn"}}}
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
	if len(requests) != 3 {
		t.Fatalf("LLM requests = %d", len(requests))
	}
	for _, request := range requests {
		messages, ok := request["messages"].([]any)
		if !ok || len(messages) < 3 {
			t.Fatalf("Messages missing: %#v", request["messages"])
		}
		foundHistory := false
		for _, message := range messages {
			if messageMap, ok := message.(map[string]any); ok && messageMap["content"] == "prior turn" {
				foundHistory = true
			}
		}
		if !foundHistory {
			t.Fatal("Conversation history was not sent to the LLM")
		}
	}
}

func TestComfyGPTRepairLoop(t *testing.T) {
	var mu sync.Mutex
	var requests []map[string]any
	chat := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		_ = json.NewDecoder(r.Body).Decode(&request)
		mu.Lock()
		requests = append(requests, request)
		count := len(requests)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if count == 1 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"not json\"}}]}\n\n")
			return
		}
		answer, _ := json.Marshal(dto.ComfyGPTProposal{Message: "Fixed workflow", Workflow: testPrompt()})
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", string(answer))
	}))
	defer chat.Close()
	embed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		data := make([]map[string]any, len(request.Input))
		for index := range data {
			data[index] = map[string]any{"index": index, "embedding": []float64{1, float64(index + 1)}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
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
	llm := NewLLMService(config.LLMConfig{BaseURL: chat.URL, Model: "test", Timeout: 5}, t.TempDir())
	svc := NewComfyGPTService(repository.NewComfyGPTRepo(db), llm, NewEmbeddingService(config.ComfyGPTConfig{EmbeddingBaseURL: embed.URL}), nil, nil)
	if _, err := svc.SaveSettings(dto.ComfyGPTSettingsRequest{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	request := dto.ComfyGPTRequest{Action: "generate", Message: "Generate", DraftID: "draft", ConversationID: "conversation", Revision: "revision", Catalog: testCatalog()}
	if err := svc.Chat(context.Background(), 1, request, false, func(string, any) error { return nil }); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("Repair attempts = %d", len(requests))
	}
	messages, _ := requests[1]["messages"].([]any)
	foundRepair := false
	for _, message := range messages {
		if messageMap, ok := message.(map[string]any); ok {
			if content, ok := messageMap["content"].(string); ok && strings.Contains(content, "Repair the previous JSON response") {
				foundRepair = true
			}
		}
	}
	if !foundRepair {
		t.Fatal("Repair instruction was not sent")
	}
}

func TestChatEndpoint(t *testing.T) {
	cases := map[string]string{
		"https://api.openai.com":                   "https://api.openai.com/v1/chat/completions",
		"https://api.openai.com/v1":                "https://api.openai.com/v1/chat/completions",
		"https://api.openai.com/v1/":               "https://api.openai.com/v1/chat/completions",
		"https://gateway.example/chat/completions": "https://gateway.example/chat/completions",
	}
	for base, want := range cases {
		if got := chatEndpoint(base); got != want {
			t.Fatalf("chatEndpoint(%q) = %q, want %q", base, got, want)
		}
	}
}
