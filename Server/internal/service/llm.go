package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wf-server/internal/config"
)

type ChatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

type ToolDefinition struct {
	Type     string                 `json:"type"`
	Function ToolFunctionDefinition `json:"function"`
}

type ToolFunctionDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type LLMEvent struct {
	Type string    `json:"type"`
	Text string    `json:"text,omitempty"`
	Call *ToolCall `json:"call,omitempty"`
}

type LLMService struct {
	baseURL        string
	apiKey         string
	model          string
	summaryModel   string
	comfygptModel  string
	summaryPrompt  string
	comfygptPrompt string
	configErr      error
	client         *http.Client
}

func NewLLMService(cfg config.LLMConfig, configDir string) *LLMService {
	if configDir == "" {
		configDir = "."
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 300
	}
	service := &LLMService{
		baseURL: strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		apiKey:  strings.TrimSpace(cfg.APIKey),
		model:   strings.TrimSpace(cfg.Model),
		client:  &http.Client{Timeout: time.Duration(timeout) * time.Second},
	}
	service.summaryModel = strings.TrimSpace(cfg.SummaryModel)
	if service.summaryModel == "" {
		service.summaryModel = service.model
	}
	service.comfygptModel = strings.TrimSpace(cfg.ComfyGPTModel)
	if service.comfygptModel == "" {
		service.comfygptModel = service.model
	}
	if service.baseURL == "" || service.model == "" {
		service.configErr = fmt.Errorf("llm.base_url and llm.model are required")
		return service
	}
	summaryPrompt, err := loadPrompt(configDir, cfg.SummaryPersonaFile)
	if err != nil {
		service.configErr = err
		return service
	}
	comfygptPrompt, err := loadPrompt(configDir, cfg.ComfyGPTPersonaFile)
	if err != nil {
		service.configErr = err
		return service
	}
	service.summaryPrompt = summaryPrompt
	service.comfygptPrompt = comfygptPrompt
	return service
}

func loadPrompt(configDir, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(configDir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read persona %s: %w", path, err)
	}
	return strings.TrimSpace(string(data)), nil
}

func (s *LLMService) Configured() bool { return s != nil && s.configErr == nil }
func (s *LLMService) Error() string {
	if s == nil || s.configErr == nil {
		return ""
	}
	return s.configErr.Error()
}
func (s *LLMService) Model() string          { return s.model }
func (s *LLMService) SummaryModel() string   { return s.summaryModel }
func (s *LLMService) ComfyGPTModel() string  { return s.comfygptModel }
func (s *LLMService) SummaryPrompt() string  { return s.summaryPrompt }
func (s *LLMService) ComfyGPTPrompt() string { return s.comfygptPrompt }

func (s *LLMService) Complete(ctx context.Context, messages []ChatMessage, model string) (string, error) {
	if err := s.ready(); err != nil {
		return "", err
	}
	resp, err := s.request(ctx, messages, model, false, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var response chatResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&response); err != nil {
		return "", fmt.Errorf("LLM returned invalid JSON: %w", err)
	}
	if response.Error != nil && response.Error.Message != "" {
		return "", fmt.Errorf("LLM: %s", response.Error.Message)
	}
	for _, choice := range response.Choices {
		if text := contentText(choice.Message.Content); text != "" {
			return text, nil
		}
		if text := strings.TrimSpace(choice.Text); text != "" {
			return text, nil
		}
	}
	return "", fmt.Errorf("LLM returned no text")
}

func (s *LLMService) Stream(ctx context.Context, messages []ChatMessage, model string, emit func(string) error) (string, error) {
	answer, _, _, err := s.StreamWithTools(ctx, messages, model, nil, func(event LLMEvent) error {
		if event.Type == "text" && emit != nil {
			return emit(event.Text)
		}
		return nil
	})
	return answer, err
}

func (s *LLMService) StreamWithTools(ctx context.Context, messages []ChatMessage, model string, tools []ToolDefinition, emit func(LLMEvent) error) (string, string, []ToolCall, error) {
	if err := s.ready(); err != nil {
		return "", "", nil, err
	}
	resp, err := s.request(ctx, messages, model, true, tools)
	if err != nil {
		return "", "", nil, err
	}
	defer resp.Body.Close()
	var answer, thinking string
	toolCalls := map[int]*ToolCall{}
	if !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		var response chatResponse
		if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&response); err != nil {
			return "", "", nil, fmt.Errorf("LLM returned invalid JSON: %w", err)
		}
		if response.Error != nil && response.Error.Message != "" {
			return "", "", nil, fmt.Errorf("LLM: %s", response.Error.Message)
		}
		for _, choice := range response.Choices {
			answer = mergeText(answer, contentText(choice.Message.Content))
			thinking = mergeText(thinking, choice.Message.ReasoningContent+choice.Message.Reasoning)
			mergeToolCalls(toolCalls, choice.Message.ToolCalls)
			if answer != "" && emit != nil {
				if err := emit(LLMEvent{Type: "text", Text: answer}); err != nil {
					return "", "", nil, err
				}
			}
		}
	} else {
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 8192), 4<<20)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			value := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if value == "" {
				continue
			}
			if value == "[DONE]" {
				break
			}
			var event chatResponse
			if err := json.Unmarshal([]byte(value), &event); err != nil {
				return "", "", nil, fmt.Errorf("invalid LLM SSE event: %w", err)
			}
			if event.Error != nil && event.Error.Message != "" {
				return "", "", nil, fmt.Errorf("LLM: %s", event.Error.Message)
			}
			for _, choice := range event.Choices {
				reasoning := choice.Delta.ReasoningContent
				if reasoning == "" {
					reasoning = choice.Delta.Reasoning
				}
				if reasoning != "" {
					thinking = mergeText(thinking, reasoning)
					if emit != nil {
						if err := emit(LLMEvent{Type: "thinking", Text: thinking}); err != nil {
							return "", "", nil, err
						}
					}
				}
				mergeToolCalls(toolCalls, choice.Delta.ToolCalls)
				mergeToolCalls(toolCalls, choice.Message.ToolCalls)
				chunk := contentText(choice.Delta.Content)
				if chunk == "" {
					chunk = contentText(choice.Message.Content)
				}
				if chunk != "" {
					answer = mergeText(answer, chunk)
					if emit != nil {
						if err := emit(LLMEvent{Type: "text", Text: answer}); err != nil {
							return "", "", nil, err
						}
					}
				}
			}
		}
		if err := scanner.Err(); err != nil {
			return "", "", nil, err
		}
	}
	calls := make([]ToolCall, 0, len(toolCalls))
	for index := 0; index < len(toolCalls); index++ {
		if call, ok := toolCalls[index]; ok {
			if call.ID == "" {
				call.ID = fmt.Sprintf("call_%d", index)
			}
			calls = append(calls, *call)
		}
	}
	if strings.TrimSpace(answer) == "" && len(calls) == 0 {
		return "", "", nil, fmt.Errorf("LLM returned no text")
	}
	return answer, thinking, calls, nil
}

func mergeText(current, chunk string) string {
	if chunk == "" {
		return current
	}
	if strings.HasPrefix(chunk, current) {
		return chunk
	}
	return current + chunk
}

func mergeToolCalls(target map[int]*ToolCall, deltas []chatToolCall) {
	for _, delta := range deltas {
		index := delta.Index
		if index < 0 {
			index = len(target)
		}
		call, ok := target[index]
		if !ok {
			call = &ToolCall{Type: delta.Type}
			target[index] = call
		}
		if delta.ID != "" {
			call.ID = delta.ID
		}
		if delta.Type != "" {
			call.Type = delta.Type
		}
		if delta.Function.Name != "" {
			if strings.HasPrefix(delta.Function.Name, call.Function.Name) {
				call.Function.Name = delta.Function.Name
			} else {
				call.Function.Name += delta.Function.Name
			}
		}
		if delta.Function.Arguments != "" {
			if strings.HasPrefix(delta.Function.Arguments, call.Function.Arguments) {
				call.Function.Arguments = delta.Function.Arguments
			} else {
				call.Function.Arguments += delta.Function.Arguments
			}
		}
	}
}

func (s *LLMService) ready() error {
	if s == nil {
		return fmt.Errorf("LLM is not configured")
	}
	if s.configErr != nil {
		return s.configErr
	}
	return nil
}

func (s *LLMService) request(ctx context.Context, messages []ChatMessage, model string, stream bool, tools []ToolDefinition) (*http.Response, error) {
	if model == "" {
		model = s.model
	}
	payload := map[string]any{"model": model, "messages": messages, "stream": stream}
	if len(tools) > 0 {
		payload["tools"] = tools
		payload["tool_choice"] = "auto"
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chatEndpoint(s.baseURL), bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("LLM request failed: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		resp.Body.Close()
		message := strings.TrimSpace(string(data))
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return nil, fmt.Errorf("LLM API error %d: %s", resp.StatusCode, message)
	}
	return resp, nil
}

func chatEndpoint(baseURL string) string {
	baseURL = strings.TrimRight(baseURL, "/")
	if strings.HasSuffix(baseURL, "/chat/completions") {
		return baseURL
	}
	if strings.HasSuffix(baseURL, "/v1") {
		return baseURL + "/chat/completions"
	}
	return baseURL + "/v1/chat/completions"
}

type chatResponse struct {
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
	Choices []struct {
		Text         string              `json:"text"`
		FinishReason string              `json:"finish_reason"`
		Message      chatResponseMessage `json:"message"`
		Delta        chatResponseMessage `json:"delta"`
	} `json:"choices"`
}

type chatResponseMessage struct {
	Content          any            `json:"content"`
	ReasoningContent string         `json:"reasoning_content"`
	Reasoning        string         `json:"reasoning"`
	ToolCalls        []chatToolCall `json:"tool_calls"`
}

type chatToolCall struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func contentText(value any) string {
	switch content := value.(type) {
	case string:
		return content
	case []any:
		var text strings.Builder
		for _, item := range content {
			switch part := item.(type) {
			case string:
				text.WriteString(part)
			case map[string]any:
				if value, ok := part["text"].(string); ok {
					text.WriteString(value)
				}
			}
		}
		return text.String()
	default:
		return ""
	}
}
