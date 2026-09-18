package repository

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"wf-server/internal/model"
)

func TestModelSummaryUpsertKeepsExistingIDAndResetsStatus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.ModelSummary{}); err != nil {
		t.Fatal(err)
	}

	existing := &model.ModelSummary{CivitaiModelID: 1, Status: "completed", SummarizedBy: 1}
	if err := db.Create(existing).Error; err != nil {
		t.Fatal(err)
	}

	summary := &model.ModelSummary{CivitaiModelID: 1, Status: "pending", SummarizedBy: 1}
	if err := NewModelSummaryRepo(db).Upsert(summary); err != nil {
		t.Fatal(err)
	}
	if summary.ID != existing.ID {
		t.Fatalf("expected ID %d, got %d", existing.ID, summary.ID)
	}

	var saved model.ModelSummary
	if err := db.First(&saved, existing.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != "pending" {
		t.Fatalf("expected pending status, got %q", saved.Status)
	}
}
