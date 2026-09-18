package service

import "testing"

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
