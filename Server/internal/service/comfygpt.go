package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"wf-server/internal/dto"
	"wf-server/internal/model"
	"wf-server/internal/repository"
)

type comfySession struct {
	userID uint
	used   time.Time
	busy   bool
}

type ComfyGPTService struct {
	repo      *repository.ComfyGPTRepo
	llm       *LLMService
	embedding *EmbeddingService
	mu        sync.Mutex
	sessions  map[string]*comfySession
}

func NewComfyGPTService(repo *repository.ComfyGPTRepo, llm *LLMService, embedding *EmbeddingService) *ComfyGPTService {
	return &ComfyGPTService{repo: repo, llm: llm, embedding: embedding, sessions: make(map[string]*comfySession)}
}

func (s *ComfyGPTService) Settings() (*model.ComfyGPTSettings, error) { return s.repo.Get() }

func (s *ComfyGPTService) SaveSettings(request dto.ComfyGPTSettingsRequest) (*model.ComfyGPTSettings, error) {
	settings := &model.ComfyGPTSettings{Enabled: request.Enabled}
	if err := s.repo.Save(settings); err != nil {
		return nil, err
	}
	return settings, nil
}

type ComfyGPTStatus struct {
	LLMConfigured       bool   `json:"llm_configured"`
	LLMError            string `json:"llm_error,omitempty"`
	LLMModel            string `json:"llm_model"`
	EmbeddingConfigured bool   `json:"embedding_configured"`
	EmbeddingModel      string `json:"embedding_model"`
	EmbeddingError      string `json:"embedding_error,omitempty"`
}

func (s *ComfyGPTService) Status(ctx context.Context) ComfyGPTStatus {
	status := ComfyGPTStatus{LLMModel: s.llm.Model(), EmbeddingModel: s.embedding.Model()}
	status.LLMConfigured = s.llm.Configured()
	status.LLMError = s.llm.Error()
	status.EmbeddingConfigured = s.embedding.Configured()
	status.EmbeddingError = s.embedding.Error()
	return status
}

func decodeComfyProposal(text string) (*dto.ComfyGPTProposal, error) {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```") {
		_, body, ok := strings.Cut(text, "\n")
		if ok {
			text = strings.TrimSpace(strings.TrimSuffix(body, "```"))
		}
	}
	var proposal dto.ComfyGPTProposal
	if err := json.Unmarshal([]byte(text), &proposal); err != nil {
		return nil, fmt.Errorf("LLM did not return valid workflow JSON: %w", err)
	}
	if strings.TrimSpace(proposal.Message) == "" {
		return nil, fmt.Errorf("LLM returned an empty explanation")
	}
	return &proposal, nil
}

func (s *ComfyGPTService) Chat(ctx context.Context, userID uint, request dto.ComfyGPTRequest, testing bool, emit func(string, any) error) error {
	if s.llm == nil || !s.llm.Configured() {
		return fmt.Errorf("LLM is not configured: %s", s.llm.Error())
	}
	settings, err := s.repo.Get()
	if err != nil {
		return err
	}
	if !settings.Enabled && !testing {
		return fmt.Errorf("ComfyGPT is not enabled")
	}
	if len(request.Catalog) == 0 || len(request.Catalog) > 10000 || len(request.Prompt) > 512 || len(request.History) > 12 {
		return fmt.Errorf("Invalid or oversized graph context")
	}
	for _, turn := range request.History {
		if (turn.Role != "user" && turn.Role != "assistant") || len(turn.Content) > 12000 {
			return fmt.Errorf("Invalid conversation history")
		}
	}
	identity, _ := json.Marshal([]any{userID, request.DraftID, request.ConversationID})
	key := string(identity)
	s.mu.Lock()
	active, userActive := 0, 0
	for id, session := range s.sessions {
		if session.busy {
			active++
			if session.userID == userID {
				userActive++
			}
		}
		if !session.busy && time.Since(session.used) > 30*time.Minute {
			delete(s.sessions, id)
		}
	}
	// ponytail: per-process limits; use a shared queue for multi-server deployments.
	if active >= 8 || userActive >= 2 {
		s.mu.Unlock()
		return fmt.Errorf("ComfyGPT is busy; try again after an active request completes")
	}
	session := s.sessions[key]
	if session != nil && session.busy {
		s.mu.Unlock()
		return fmt.Errorf("This conversation already has a request in progress")
	}
	if session == nil {
		if len(s.sessions) >= 512 {
			s.mu.Unlock()
			return fmt.Errorf("Conversation capacity reached; try again later")
		}
		session = &comfySession{userID: userID}
		s.sessions[key] = session
	}
	session.busy, session.used = true, time.Now()
	s.mu.Unlock()
	defer func() { s.mu.Lock(); session.busy, session.used = false, time.Now(); s.mu.Unlock() }()
	if err := emit("progress", map[string]string{"phase": "retrieving"}); err != nil {
		return err
	}
	selected := map[string]dto.ComfyNodeDefinition{}
	if request.Action == "explain" {
		for _, node := range request.Prompt {
			if def, ok := request.Catalog[node.ClassType]; ok {
				selected[node.ClassType] = def
			}
		}
		if len(selected) == 0 {
			for name, def := range request.Catalog {
				selected[name] = def
				if len(selected) >= 16 {
					break
				}
			}
		}
	} else {
		selected, err = s.embedding.Retrieve(ctx, request.Message, request.Catalog, request.Prompt)
		if err != nil {
			return err
		}
	}
	contextData, err := json.Marshal(map[string]any{"action": request.Action, "request": request.Message, "current_workflow": request.Prompt, "selected_nodes": request.Selected, "execution_error": request.ExecutionError, "catalog": selected})
	if err != nil {
		return err
	}
	messages := []ChatMessage{{Role: "system", Content: s.llm.ComfyGPTPrompt()}}
	for _, turn := range request.History {
		messages = append(messages, ChatMessage{Role: turn.Role, Content: turn.Content})
	}
	messages = append(messages, ChatMessage{Role: "user", Content: "TASK DATA:\n" + string(contextData)})
	for attempt := 0; attempt < 3; attempt++ {
		phase := "generating"
		if attempt > 0 {
			phase = "repairing"
		}
		if err := emit("progress", map[string]string{"phase": phase}); err != nil {
			return err
		}
		answer, err := s.llm.Stream(ctx, messages, s.llm.ComfyGPTModel(), func(text string) error {
			return emit("text", map[string]string{"text": text})
		})
		if err != nil {
			return err
		}
		if strings.TrimSpace(answer) == "" {
			return fmt.Errorf("LLM returned no text")
		}
		proposal, problem := decodeComfyProposal(answer)
		if problem == nil {
			problem = validateProposal(request, proposal)
		}
		if problem == nil {
			return emit("proposal", proposal)
		}
		if attempt == 2 {
			return fmt.Errorf("Workflow validation failed: %w", problem)
		}
		for _, node := range proposalWorkflow(proposal) {
			if def, ok := request.Catalog[node.ClassType]; ok {
				selected[node.ClassType] = def
			}
		}
		definitions, _ := json.Marshal(selected)
		messages = append(messages,
			ChatMessage{Role: "assistant", Content: answer},
			ChatMessage{Role: "user", Content: "Repair the previous JSON response using this validation error: " + problem.Error() + "\nInstalled node definitions: " + string(definitions) + "\nKeep the original task and return the same JSON response contract."},
		)
	}
	return nil
}

func proposalWorkflow(proposal *dto.ComfyGPTProposal) map[string]dto.ComfyPromptNode {
	if proposal == nil {
		return nil
	}
	return proposal.Workflow
}
