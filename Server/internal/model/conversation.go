package model

import "time"

type Conversation struct {
	ID            string    `gorm:"primaryKey;size:80" json:"id"`
	UserID        uint      `gorm:"index;not null" json:"user_id"`
	DraftID       string    `gorm:"index;size:80" json:"draft_id"`
	Title         string    `gorm:"size:512" json:"title"`
	BackendURL    string    `gorm:"size:1024" json:"backend_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	LastMessageAt time.Time `gorm:"index" json:"last_message_at"`
}

func (Conversation) TableName() string { return "conversations" }

type ConversationMessage struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ConversationID string    `gorm:"index;size:80;not null" json:"conversation_id"`
	Seq            int       `gorm:"index;not null" json:"seq"`
	Role           string    `gorm:"size:16;not null" json:"role"`
	Content        string    `gorm:"type:longtext" json:"content"`
	Thinking       string    `gorm:"type:longtext" json:"thinking,omitempty"`
	ToolCalls      string    `gorm:"type:longtext" json:"tool_calls,omitempty"`
	ToolResult     string    `gorm:"type:longtext" json:"tool_result,omitempty"`
	Proposal       string    `gorm:"type:longtext" json:"proposal,omitempty"`
	Status         string    `gorm:"size:32;index" json:"status"`
	Error          string    `gorm:"type:text" json:"error,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

func (ConversationMessage) TableName() string { return "conversation_messages" }
