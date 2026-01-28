package parse

import "testing"

func TestParseEscapeSequences(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello\\nworld", "hello\nworld"},
		{"tab\\tspace", "tab\tspace"},
		{"\\\\", "\\"},
		{"noescape", "noescape"},
	}

	for _, test := range tests {
		result := ParseEscapeSequences(test.input)
		if result != test.expected {
			t.Errorf("expected %q, got %q", test.expected, result)
		}
	}
}
