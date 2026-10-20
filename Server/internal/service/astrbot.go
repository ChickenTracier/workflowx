package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"wf-server/internal/config"
)

type AstrbotService struct {
	baseURL  string
	apiKey   string
	username string
	client   *http.Client
}

type ConfInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

func NewAstrbotService(cfg config.AstrbotConfig) *AstrbotService {
	username := cfg.Username
	if username == "" {
		username = "workflowx-admin"
	}
	timeout := 120
	if cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}
	return &AstrbotService{
		baseURL:  cfg.BaseURL,
		apiKey:   cfg.APIKey,
		username: username,
		client:   &http.Client{Timeout: time.Duration(timeout) * time.Second},
	}
}

func (s *AstrbotService) Username() string {
	return s.username
}

func (s *AstrbotService) ListConfigs() ([]ConfInfo, error) {
	body, err := s.doGet("/api/v1/config-profiles")
	if err != nil {
		return nil, err
	}

	var resp struct {
		Status string `json:"status"`
		Data   struct {
			InfoList []ConfInfo `json:"info_list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Status != "ok" {
		return nil, fmt.Errorf("astrbot config list failed")
	}
	return resp.Data.InfoList, nil
}

type PersonaInfo struct {
	PersonaID    string   `json:"persona_id"`
	SystemPrompt string   `json:"system_prompt"`
	BeginDialogs []string `json:"begin_dialogs"`
}

func (s *AstrbotService) ListPersonas() ([]PersonaInfo, error) {
	body, err := s.doGet("/api/v1/personas")
	if err != nil {
		return nil, err
	}

	var resp struct {
		Status string        `json:"status"`
		Data   []PersonaInfo `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Status != "ok" {
		return nil, fmt.Errorf("astrbot persona list failed")
	}
	return resp.Data, nil
}

type sseEvent struct {
	Type      string `json:"type"`
	Data      string `json:"data"`
	SessionID string `json:"session_id"`
}

type AstrbotEvent = sseEvent

func (s *AstrbotService) ChatStream(ctx context.Context, payload ChatRequest, receive func(AstrbotEvent) error) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/api/v1/chat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("astrbot request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 || strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		var problem struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &problem)
		if problem.Message == "" {
			problem.Message = string(data)
		}
		return fmt.Errorf("astrbot api error %d: %s", resp.StatusCode, problem.Message)
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 8192), 4<<20)
	var data []string
	var eventName string
	dispatch := func() error {
		if len(data) == 0 {
			eventName = ""
			return nil
		}
		var event AstrbotEvent
		err := json.Unmarshal([]byte(strings.Join(data, "\n")), &event)
		data = nil
		if err != nil {
			return fmt.Errorf("invalid AstrBot SSE event: %w", err)
		}
		if event.Type == "" {
			event.Type = eventName
		}
		eventName = ""
		if event.Type == "error" {
			return fmt.Errorf("astrbot: %s", event.Data)
		}
		return receive(event)
	}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if err := dispatch(); err != nil {
				return err
			}
		} else if value, ok := strings.CutPrefix(line, "data:"); ok {
			value = strings.TrimPrefix(value, " ")
			if value == "[DONE]" {
				return dispatch()
			}
			data = append(data, value)
		} else if value, ok := strings.CutPrefix(line, "event:"); ok {
			eventName = strings.TrimSpace(value)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return dispatch()
}

func (s *AstrbotService) NewPersonaSession(ctx context.Context, username, configID, configName, personaID string) (string, error) {
	request := ChatRequest{Username: username, ConfigID: configID, ConfigName: configName, Message: "/new"}
	var sessionID string
	if err := s.ChatStream(ctx, request, func(event AstrbotEvent) error {
		if event.SessionID != "" {
			sessionID = event.SessionID
		}
		return nil
	}); err != nil {
		return "", err
	}
	if sessionID == "" {
		return "", fmt.Errorf("AstrBot did not return a session_id")
	}
	request.SessionID = sessionID
	request.Message = "persona " + personaID
	if err := s.ChatStream(ctx, request, func(event AstrbotEvent) error { return nil }); err != nil {
		return "", err
	}
	return sessionID, nil
}

func (s *AstrbotService) doGet(path string) ([]byte, error) {
	req, err := http.NewRequest("GET", s.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("astrbot request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("astrbot api error %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (s *AstrbotService) doPost(path string, payload any) ([]byte, error) {
	bodyJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	bodyReader := bytes.NewReader(bodyJSON)
	req, err := http.NewRequest("POST", s.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("astrbot request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("astrbot api error %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (s *AstrbotService) doPostReadSSE(path string, payload any) ([]byte, error) {
	bodyJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	bodyReader := bytes.NewReader(bodyJSON)
	req, err := http.NewRequest("POST", s.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("astrbot request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("astrbot api error %d: %s", resp.StatusCode, string(errBody))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if trimmed := bytes.TrimSpace(body); json.Valid(trimmed) {
		var apiResp struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(trimmed, &apiResp)
		if apiResp.Message == "" {
			apiResp.Message = string(trimmed)
		}
		return nil, fmt.Errorf("astrbot api error: %s", apiResp.Message)
	}
	return body, nil
}

func ParseSSEPlain(body []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(body))
	var result string
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var evt sseEvent
		jsonData := line[6:]
		if err := json.Unmarshal([]byte(jsonData), &evt); err != nil {
			continue
		}
		if evt.Type == "plain" {
			result = evt.Data
		}
	}
	return result
}

func ParseSSESessionID(body []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(body))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var evt sseEvent
		jsonData := line[6:]
		if err := json.Unmarshal([]byte(jsonData), &evt); err != nil {
			continue
		}
		if evt.Type == "session_id" && evt.SessionID != "" {
			return evt.SessionID
		}
	}
	return ""
}

type ChatRequest struct {
	Username        string `json:"username"`
	Message         string `json:"message"`
	SessionID       string `json:"session_id,omitempty"`
	ConfigID        string `json:"config_id,omitempty"`
	ConfigName      string `json:"config_name,omitempty"`
	EnableStreaming bool   `json:"enable_streaming"`
}

func (s *AstrbotService) Chat(username, sessionID, message, configID, configName string) (string, error) {
	body, err := s.doPostReadSSE("/api/v1/chat", ChatRequest{
		Username:        username,
		Message:         message,
		SessionID:       sessionID,
		ConfigID:        configID,
		ConfigName:      configName,
		EnableStreaming: false,
	})
	if err != nil {
		return "", err
	}
	return ParseSSEPlain(body), nil
}

func (s *AstrbotService) ChatRaw(username, sessionID, message, configID, configName string) ([]byte, error) {
	return s.doPostReadSSE("/api/v1/chat", ChatRequest{
		Username:        username,
		Message:         message,
		SessionID:       sessionID,
		ConfigID:        configID,
		ConfigName:      configName,
		EnableStreaming: false,
	})
}
