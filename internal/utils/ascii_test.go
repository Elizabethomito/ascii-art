package utils

import "testing"

func TestGenerateASCII(t *testing.T) {
	banner := map[rune][]string{
		'A': {
			"A1", "A2", "A3", "A4",
			"A5", "A6", "A7", "A8",
		},
		' ': {
			"  ", "  ", "  ", "  ",
			"  ", "  ", "  ", "  ",
		},
	}

	output := GenerateASCII("A", banner)

	expected := "A1\nA2\nA3\nA4\nA5\nA6\nA7\nA8\n"
	if output != expected {
		t.Errorf("unexpected output:\n%q", output)
	}
}
