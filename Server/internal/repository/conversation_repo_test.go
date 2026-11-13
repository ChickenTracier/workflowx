package repository

import (
	"testing"

	"wf-server/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestConversationPersistenceIsUserScoped(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	if err := db.AutoMigrate(&model.Conversation{}, &model.ConversationMessage{}); err != nil {
		t.Fatal(err)
	}
	repo := NewConversationRepo(db)
	if _, err := repo.Ensure("conversation-1", 1, "draft-1", "First chat"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Append("conversation-1", "user", "hello", "", "", "", "", "completed", ""); err != nil {
		t.Fatal(err)
	}
	if err := repo.Append("conversation-1", "assistant", "hi", "thinking", "[]", "[]", "{}", "completed", ""); err != nil {
		t.Fatal(err)
	}
	messages, err := repo.Messages("conversation-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].Seq != 1 || messages[1].Seq != 2 || messages[1].Thinking != "thinking" {
		t.Fatalf("Unexpected messages: %#v", messages)
	}
	if _, err := repo.Get("conversation-1", 2); err == nil {
		t.Fatal("Conversation leaked to another user")
	}
	if err := repo.Delete("conversation-1", 2); err == nil {
		t.Fatal("Delete ignored ownership")
	}
	if err := repo.Delete("conversation-1", 1); err != nil {
		t.Fatal(err)
	}
	if messages, err := repo.Messages("conversation-1"); err != nil || len(messages) != 0 {
		t.Fatalf("Messages were not deleted: %#v %v", messages, err)
	}
}
