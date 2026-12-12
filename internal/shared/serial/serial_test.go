package serial

import (
	"strings"
	"testing"
)

func TestGenerateWithAlphabetUsesConfiguredPrefixAndContent(t *testing.T) {
	got, err := GenerateWithAlphabet("SHOP", "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz", 24)
	if err != nil {
		t.Fatalf("GenerateWithAlphabet returned error: %v", err)
	}
	prefix, content, ok := strings.Cut(got, "-")
	if !ok || prefix != "SHOP" {
		t.Fatalf("generated serial has invalid prefix: %q", got)
	}
	if len(content) != 24 {
		t.Fatalf("generated content length = %d, want 24", len(content))
	}
	for _, character := range content {
		if !strings.ContainsRune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz", character) {
			t.Fatalf("generated content contains unsupported character %q", character)
		}
	}
}

func TestGenerateWithAlphabetRejectsInvalidConfiguration(t *testing.T) {
	testCases := []struct {
		name     string
		prefix   string
		alphabet string
		length   int
	}{
		{name: "empty prefix", alphabet: "0123456789", length: 12},
		{name: "short alphabet", prefix: "DJ", alphabet: "0", length: 12},
		{name: "duplicate alphabet", prefix: "DJ", alphabet: "001", length: 12},
		{name: "zero length", prefix: "DJ", alphabet: "01", length: 0},
		{name: "excessive length", prefix: "DJ", alphabet: "01", length: 65},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := GenerateWithAlphabet(testCase.prefix, testCase.alphabet, testCase.length); err == nil {
				t.Fatal("expected invalid serial configuration error")
			}
		})
	}
}
