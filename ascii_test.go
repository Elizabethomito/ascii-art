package main

import (
	"testing"
)

// TestFormatInput verifies that we correctly handle newlines in the input string.
func TestFormatInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"Single word", "Hello", []string{"Hello"}},
		{"Split with newline", "Hello\\nWorld", []string{"Hello", "World"}},
		{"Consecutive newlines", "A\\n\\nB", []string{"A", "", "B"}},
		{"Empty input", "", []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatInput(tt.input)
			if !compareSlices(got, tt.want) {
				t.Errorf("FormatInput(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// TestGetCharLines verifies that we correctly calculate the line index in the banner slice.
func TestGetCharLines(t *testing.T) {
	// Create a dummy banner slice representing 1 character (Space, ASCII 32)
	// Lines 0: blank, 1-8: Art, 9: blank (next char start)
	dummyBanner := make([]string, 10)
	for i := 1; i <= 8; i++ {
		dummyBanner[i] = "line"
	}

	t.Run("Extracting space character", func(t *testing.T) {
		got := GetCharLines(' ', dummyBanner)
		if len(got) != 8 || got[0] != "line" {
			t.Errorf("GetCharLines failed to extract correct lines for space")
		}
	})

	t.Run("Handling out of range character", func(t *testing.T) {
		got := GetCharLines(7, dummyBanner) // Bell char
		for _, line := range got {
			if line != "" {
				t.Errorf("Expected empty line for out-of-range char, got %q", line)
			}
		}
	})
}

// Helper function to compare slices of strings
func compareSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}