package dto

import "time"

type ConversationSummary struct {
	ID            string    `json:"id"`
	DraftID       string    `json:"draft_id"`
	Title         string    `json:"title"`
	UpdatedAt     time.Time `json:"updated_at"`
	LastMessageAt time.Time `json:"last_message_at"`
}

type ConversationMessageResponse struct {
	ID         uint      `json:"id"`
	Role       string    `json:"role"`
	Content    string    `json:"content"`
	Thinking   string    `json:"thinking,omitempty"`
	ToolCalls  string    `json:"tool_calls,omitempty"`
	ToolResult string    `json:"tool_result,omitempty"`
	Proposal   string    `json:"proposal,omitempty"`
	Status     string    `json:"status"`
	Error      string    `json:"error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type ConversationDetail struct {
	ConversationSummary
	Messages []ConversationMessageResponse `json:"messages"`
}
