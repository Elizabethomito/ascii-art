package utils

import "strings"

func GenerateASCII(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	// Split input on actual newlines
	lines := strings.Split(input, "\n")
	var result strings.Builder

	for i, line := range lines {
		// Handle empty lines specially - just add a newline
		if line == "" {
			// Don't add trailing newline if this is the last line
			if i < len(lines)-1 {
				result.WriteString("\n")
			}
			continue
		}

		output := make([]string, 8)

		// Render ASCII for each character
		for _, r := range line {
			art, ok := banner[r]
			if !ok {
				art = banner[' ']
			}
			for j := 0; j < 8; j++ {
				output[j] += art[j]
			}
		}

		// Write exactly 8 lines
		for j := 0; j < 8; j++ {
			result.WriteString(output[j])
			result.WriteString("\n")
		}
	}

	return result.String()
}
