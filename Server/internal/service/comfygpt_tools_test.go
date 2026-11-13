package service

import (
	"encoding/json"
	"testing"

	"wf-server/internal/dto"
)

func TestInstalledModelsAndMissingModelValidation(t *testing.T) {
	catalog := map[string]dto.ComfyNodeDefinition{
		"CheckpointLoaderSimple": {
			Input: map[string]map[string]json.RawMessage{
				"required": {"ckpt_name": json.RawMessage(`[["installed.safetensors"]]`)},
			},
		},
	}
	installed := installedModels(catalog)
	if len(installed) != 1 || installed[0].Name != "installed.safetensors" || installed[0].Type != "Checkpoint" {
		t.Fatalf("Unexpected installed models: %#v", installed)
	}
	request := dto.ComfyGPTRequest{
		Action:   "generate",
		Revision: "rev",
		Catalog:  catalog,
		Prompt:   map[string]dto.ComfyPromptNode{},
	}
	proposal := &dto.ComfyGPTProposal{
		Message: "Use a missing model",
		Workflow: map[string]dto.ComfyPromptNode{
			"1": {ClassType: "CheckpointLoaderSimple", Inputs: map[string]any{"ckpt_name": "missing.safetensors"}},
		},
		MissingModels: []dto.MissingModel{{Name: "Missing checkpoint", FileName: "missing.safetensors", Reason: "not installed"}},
	}
	if err := validateProposal(request, proposal); err != nil {
		t.Fatalf("Declared missing model should produce a reviewable proposal: %v", err)
	}
	proposal.MissingModels = nil
	if err := validateProposal(request, proposal); err == nil {
		t.Fatal("Undeclared missing model should be rejected")
	}
}
