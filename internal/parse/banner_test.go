package parse

import (
	"os"
	"testing"
)

func TestParseBanner(t *testing.T) {
	// Create temporary banner file
	content := "\n" +
		" \n \n \n \n \n \n \n \n" + // space
		"\n" +
		"!\n!\n!\n!\n!\n!\n!\n!\n" // !

	tmpFile, err := os.CreateTemp("", "banner_test_*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write banner: %v", err)
	}
	tmpFile.Close()

	banner, err := ParseBanner(tmpFile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(banner) == 0 {
		t.Fatal("expected banner map, got empty")
	}

	if _, ok := banner[' ']; !ok {
		t.Error("space character not parsed")
	}

	if _, ok := banner['!']; !ok {
		t.Error("! character not parsed")
	}
}
