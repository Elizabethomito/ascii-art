package parse

import (
	"bufio"
	"os"
	"strings"
)

func ParseBanner(filePath string) (map[rune][]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimRight(line, "\r")
		lines = append(lines, line)
	}

	banner := make(map[rune][]string)
	ascii := 32

	for i := 0; i+8 < len(lines) && ascii <= 126; i += 9 {
		// skip separator line (i)
		banner[rune(ascii)] = lines[i+1 : i+9]
		ascii++
	}

	return banner, nil
}
