package service

import (
	"testing"

	"wf-server/internal/model"
	"wf-server/internal/repository"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestUpdateWorkflowPreservesArtifactReferences(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.AutoMigrate(&model.User{}, &model.Workflow{}, &model.ModelRef{}); err != nil {
		t.Fatal(err)
	}
	user := model.User{Username: "workflow-owner", Email: "workflow-owner@example.invalid", PasswordHash: "test"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	original := `{"version":0.4,"last_node_id":4,"last_link_id":0,"nodes":[{"id":4,"type":"CheckpointLoaderSimple","widgets_values":["model.safetensors"]}],"links":[]}`
	changed := `{"version":0.4,"last_node_id":4,"last_link_id":0,"nodes":[{"id":4,"type":"CheckpointLoaderSimple","widgets_values":["other.safetensors"]}],"links":[]}`
	workflow := model.Workflow{UserID: user.ID, Title: "Workflow", WorkflowJSON: original}
	if err := db.Create(&workflow).Error; err != nil {
		t.Fatal(err)
	}
	reference := model.ModelRef{
		WorkflowID:        workflow.ID,
		NodeID:            "4",
		CivitaiModelID:    9409,
		CivitaiVersionID:  30163,
		CivitaiFileID:     24906,
		FileName:          "model.safetensors",
		WorkflowModelPath: "model.safetensors",
	}
	if err := db.Create(&reference).Error; err != nil {
		t.Fatal(err)
	}

	refs := repository.NewModelRefRepo(db)
	service := NewWorkflowService(repository.NewWorkflowRepo(db), refs, nil, nil, nil, nil)
	for _, json := range []string{original, changed} {
		if _, err := service.Update(user.ID, workflow.ID, nil, nil, &json, nil, nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		remaining, err := refs.ListByWorkflow(workflow.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(remaining) != 1 || remaining[0].CivitaiFileID != reference.CivitaiFileID || remaining[0].SHA256 != reference.SHA256 {
			t.Fatalf("Artifact reference was changed or removed: %#v", remaining)
		}
	}
}
