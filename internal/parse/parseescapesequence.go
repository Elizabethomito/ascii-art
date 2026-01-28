package parse

import "strings"

func ParseEscapeSequences(input string) string {
	var result strings.Builder
	for i := 0; i < len(input); i++ {
		if i+1 < len(input) && input[i] == '\\' {
			switch input[i+1] {
			case 'n':
				result.WriteByte('\n')
				i++ // Skip the 'n'
				continue
			case '\\':
				result.WriteByte('\\')
				i++ // Skip the second '\'
				continue
			case 't':
				result.WriteByte('\t')
				i++ // Skip the 't'
				continue
			case 'r':
				result.WriteByte('\r')
				i++ // Skip the 'r'
				continue
			case 'b':
				result.WriteByte('\b')
				i++ // Skip the 'b'
				continue
			case 'f':
				result.WriteByte('\f')
				i++ // Skip the 'f'
				continue
			case 'v':
				result.WriteByte('\v')
				i++ // Skip the 'v'
				continue
			case 'a':
				result.WriteByte('\a')
				i++ // Skip the 'a'
				continue
			default:
				// If not a recognized escape sequence, just write the backslash
				result.WriteByte(input[i])
			}
		} else {
			result.WriteByte(input[i])
		}
	}
	return result.String()
}
