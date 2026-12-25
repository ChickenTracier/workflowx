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

func TestDeclaredMissingModelsBypassValidation(t *testing.T) {
	catalog := map[string]dto.ComfyNodeDefinition{
		"CheckpointLoaderSimple": {
			Input: map[string]map[string]json.RawMessage{
				"required": {"ckpt_name": json.RawMessage(`[["installed.safetensors"]]`)},
			},
		},
	}
	cases := []struct {
		name    string
		value   string
		missing dto.MissingModel
	}{
		{
			name:    "exact filename",
			value:   "missing.safetensors",
			missing: dto.MissingModel{FileName: "missing.safetensors", Reason: "not installed"},
		},
		{
			name:    "different directory and case",
			value:   `Sub\Model.SAFETENSORS`,
			missing: dto.MissingModel{FileName: "model.safetensors", Reason: "not installed"},
		},
		{
			name:    "declared by model name without extension",
			value:   "foo.safetensors",
			missing: dto.MissingModel{Name: "FOO", Reason: "not installed"},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			proposal := &dto.ComfyGPTProposal{
				Message: "Use a model that is not installed",
				Workflow: map[string]dto.ComfyPromptNode{
					"1": {ClassType: "CheckpointLoaderSimple", Inputs: map[string]any{"ckpt_name": test.value}},
				},
				MissingModels: []dto.MissingModel{test.missing},
			}
			request := dto.ComfyGPTRequest{Action: "generate", Revision: "rev", Catalog: catalog}
			if err := validateProposal(request, proposal); err != nil {
				t.Fatalf("declared missing model should bypass validation: %v", err)
			}
			if len(proposal.Diagnostics) != 0 {
				t.Fatalf("declared missing model should not add diagnostics: %#v", proposal.Diagnostics)
			}
		})
	}
}

func TestSameModelFileMatchesDownloaderInstallName(t *testing.T) {
	cases := []struct {
		wanted    string
		installed string
		match     bool
	}{
		{"model.safetensors", "123-model.safetensors", true},
		{`sub\model.safetensors`, "123-model.safetensors", true},
		{"model.safetensors", "v2-model.safetensors", false},
		{"other.safetensors", "123-model.safetensors", false},
	}
	for _, test := range cases {
		if got := sameModelFile(test.wanted, test.installed); got != test.match {
			t.Fatalf("sameModelFile(%q, %q) = %v, want %v", test.wanted, test.installed, got, test.match)
		}
	}
}
