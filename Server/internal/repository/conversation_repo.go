package repository

import (
	"time"

	"wf-server/internal/model"

	"gorm.io/gorm"
)

type ConversationRepo struct{ db *gorm.DB }

func NewConversationRepo(db *gorm.DB) *ConversationRepo { return &ConversationRepo{db: db} }

func (r *ConversationRepo) Ensure(id string, userID uint, draftID, title string) (*model.Conversation, error) {
	var conversation model.Conversation
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&conversation).Error
	if err == gorm.ErrRecordNotFound {
		conversation = model.Conversation{ID: id, UserID: userID, DraftID: draftID, Title: title, LastMessageAt: time.Now()}
		if err := r.db.Create(&conversation).Error; err != nil {
			return nil, err
		}
		return &conversation, nil
	}
	if err != nil {
		return nil, err
	}
	if conversation.DraftID != draftID || (title != "" && conversation.Title == "") {
		r.db.Model(&conversation).Updates(map[string]any{"draft_id": draftID, "title": title})
	}
	return &conversation, nil
}

func (r *ConversationRepo) List(userID uint, limit int) ([]model.Conversation, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var conversations []model.Conversation
	err := r.db.Where("user_id = ?", userID).Order("last_message_at DESC").Limit(limit).Find(&conversations).Error
	return conversations, err
}

func (r *ConversationRepo) Get(id string, userID uint) (*model.Conversation, error) {
	var conversation model.Conversation
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&conversation).Error
	return &conversation, err
}

func (r *ConversationRepo) Messages(id string) ([]model.ConversationMessage, error) {
	var messages []model.ConversationMessage
	err := r.db.Where("conversation_id = ?", id).Order("seq ASC, id ASC").Find(&messages).Error
	return messages, err
}

func (r *ConversationRepo) Append(conversationID, role, content, thinking, toolCalls, toolResult, proposal, status, problem string) error {
	var last model.ConversationMessage
	r.db.Where("conversation_id = ?", conversationID).Order("seq DESC").First(&last)
	message := model.ConversationMessage{
		ConversationID: conversationID,
		Seq:            last.Seq + 1,
		Role:           role,
		Content:        content,
		Thinking:       thinking,
		ToolCalls:      toolCalls,
		ToolResult:     toolResult,
		Proposal:       proposal,
		Status:         status,
		Error:          problem,
	}
	if err := r.db.Create(&message).Error; err != nil {
		return err
	}
	return r.db.Model(&model.Conversation{}).Where("id = ?", conversationID).Updates(map[string]any{
		"last_message_at": time.Now(),
		"updated_at":      time.Now(),
	}).Error
}

func (r *ConversationRepo) Rename(id string, userID uint, title string) error {
	return r.db.Model(&model.Conversation{}).Where("id = ? AND user_id = ?", id, userID).Update("title", title).Error
}

func (r *ConversationRepo) Delete(id string, userID uint) error {
	var conversation model.Conversation
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&conversation).Error; err != nil {
		return err
	}
	if err := r.db.Where("conversation_id = ?", id).Delete(&model.ConversationMessage{}).Error; err != nil {
		return err
	}
	return r.db.Delete(&conversation).Error
}
