package service

import (
	"errors"
	"testing"

	"wf-server/internal/config"
)

func TestMergeResultsPreservesPagination(t *testing.T) {
	remote := &CivitaiSearchResult{
		Items:    []CivitaiModel{{ID: 1}},
		Metadata: SearchMetadata{NextCursor: "next-page"},
	}
	local := &LocalSearchResult{Items: []CivitaiModel{{ID: 2}}}

	result := mergeResults(remote, local)
	if result.Metadata.NextCursor != "next-page" {
		t.Fatalf("next cursor was lost: %q", result.Metadata.NextCursor)
	}
}

func TestBuildDownloadManifestSelectsExactFileAndNamesIt(t *testing.T) {
	version := &CivitaiModelVersion{ID: 22, Files: []CivitaiModelFile{
		{ID: 1, Name: "wrong.ckpt", SizeKB: 1, Hashes: CivitaiModelFileHashes{SHA256: string(make([]byte, 64))}},
		{ID: 33, Name: `nested\model.SAFETENSORS`, SizeKB: 1.5, Hashes: CivitaiModelFileHashes{SHA256: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}},
	}}

	manifest, err := buildDownloadManifest("LoRA", version, 33)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.OriginalName != "model.SAFETENSORS" || manifest.InstallName != "33-model.SAFETENSORS" {
		t.Fatalf("unexpected names: %#v", manifest)
	}
	if manifest.SizeBytes != 1536 || manifest.FolderKey != "loras" {
		t.Fatalf("unexpected artifact metadata: %#v", manifest)
	}
	if manifest.SHA256 != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("SHA256 was not normalized: %q", manifest.SHA256)
	}
}

func TestBuildDownloadManifestRejectsInvalidArtifact(t *testing.T) {
	version := &CivitaiModelVersion{ID: 22, Files: []CivitaiModelFile{{
		ID: 33, Name: "model.zip", SizeKB: 1, Hashes: CivitaiModelFileHashes{SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	}}}
	if _, err := buildDownloadManifest("Checkpoint", version, 33); !errors.Is(err, ErrInvalidCivitaiArtifact) {
		t.Fatalf("expected invalid artifact error, got %v", err)
	}
	if _, err := buildDownloadManifest("Checkpoint", version, 99); !errors.Is(err, ErrInvalidCivitaiArtifact) {
		t.Fatalf("expected exact-file error, got %v", err)
	}
}

func TestModelFolderKey(t *testing.T) {
	cases := map[string]string{
		"Checkpoint":        "checkpoints",
		"LoRA":              "loras",
		"Textual Inversion": "embeddings",
		"VAE":               "vae",
		"Controlnet":        "controlnet",
		"Upscaler":          "upscale_models",
	}
	for modelType, want := range cases {
		if got, ok := modelFolderKey(modelType, "Model"); !ok || got != want {
			t.Errorf("modelFolderKey(%q) = %q, %v; want %q, true", modelType, got, ok, want)
		}
	}
	if _, ok := modelFolderKey("Unknown", "Model"); ok {
		t.Fatal("unknown model type must not select an install folder")
	}
}

func TestDownloadURLRestrictedToConfiguredHost(t *testing.T) {
	s := NewCivitaiService(config.CivitaiConfig{BaseURL: "https://civitai.example/api/v1"}, nil)
	got, err := s.downloadURL(22, 33)
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://civitai.example/api/download/models/22?fileId=33" {
		t.Fatalf("unexpected download URL: %q", got)
	}
	if _, err := s.resolveRedirect("https://attacker.example/api/download/models/22?fileId=33"); err == nil {
		t.Fatal("expected non-configured host to be rejected")
	}
}
