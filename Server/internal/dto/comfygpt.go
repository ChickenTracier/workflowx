package dto

import "encoding/json"

type ComfyNodeDefinition struct {
	DisplayName string                                `json:"display_name,omitempty"`
	Description string                                `json:"description,omitempty"`
	Input       map[string]map[string]json.RawMessage `json:"input"`
	Output      []string                              `json:"output"`
	OutputName  []string                              `json:"output_name,omitempty"`
}

type ComfyPromptNode struct {
	ClassType string         `json:"class_type"`
	Inputs    map[string]any `json:"inputs"`
}

type ComfyGraphOperation struct {
	Op         string `json:"op"`
	NodeID     string `json:"node_id"`
	ClassType  string `json:"class_type,omitempty"`
	WidgetName string `json:"widget_name,omitempty"`
	Value      any    `json:"value,omitempty"`
	FromID     string `json:"from_id,omitempty"`
	Output     int    `json:"output"`
	Input      string `json:"input,omitempty"`
}

type ComfyDiagnostic struct {
	Severity   string `json:"severity"`
	NodeID     string `json:"node_id,omitempty"`
	WidgetName string `json:"widget_name,omitempty"`
	Message    string `json:"message"`
}

type ComfyChatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ComfyGPTRequest struct {
	Action         string                         `json:"action" binding:"required,oneof=generate edit explain diagnose"`
	Message        string                         `json:"message" binding:"required,max=12000"`
	DraftID        string                         `json:"draft_id" binding:"required,max=80"`
	ConversationID string                         `json:"conversation_id" binding:"required,max=80"`
	Revision       string                         `json:"revision" binding:"required,max=128"`
	Prompt         map[string]ComfyPromptNode     `json:"prompt"`
	Catalog        map[string]ComfyNodeDefinition `json:"catalog" binding:"required"`
	Selected       []string                       `json:"selected,omitempty"`
	ExecutionError json.RawMessage                `json:"execution_error,omitempty"`
	History        []ComfyChatTurn                `json:"history,omitempty"`
}

type ComfyGPTProposal struct {
	Action       string                     `json:"action"`
	BaseRevision string                     `json:"base_revision"`
	Message      string                     `json:"message"`
	Workflow     map[string]ComfyPromptNode `json:"workflow,omitempty"`
	Operations   []ComfyGraphOperation      `json:"operations,omitempty"`
	Diagnostics  []ComfyDiagnostic          `json:"diagnostics,omitempty"`
}

type ComfyGPTSettingsRequest struct {
	Enabled   bool   `json:"enabled"`
	ConfigID  string `json:"config_id" binding:"max=256"`
	PersonaID string `json:"persona_id" binding:"max=256"`
}
