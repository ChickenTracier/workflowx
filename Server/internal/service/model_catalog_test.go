package service

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateKeepsValidUTF8(t *testing.T) {
	input := strings.Repeat("中", 10)
	got := truncate(input, 5)
	if got != strings.Repeat("中", 5) {
		t.Fatalf("truncate returned %q", got)
	}
	if !utf8.ValidString(got) {
		t.Fatal("truncate split a UTF-8 character")
	}
}

func TestTruncateShortAndNegativeLimits(t *testing.T) {
	if got := truncate("  short  ", 80); got != "short" {
		t.Fatalf("truncate trimmed to %q", got)
	}
	if got := truncate("value", 0); got != "" {
		t.Fatalf("truncate with zero limit returned %q", got)
	}
}
