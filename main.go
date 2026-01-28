package main

import (
	"asciiart/internal/parse"
	"asciiart/utils"

	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		fmt.Println("EX: go run . \"something\" standard")
		return
	}

	input := parse.ParseEscapeSequences(os.Args[1])
	bannerFile := "standard"

	if len(os.Args) >= 3 {
		bannerFile = os.Args[2]
	}

	// Map banner names to file paths
	bannerPaths := map[string]string{
		"standard":   "banners/standard.txt",
		"shadow":     "banners/shadow.txt",
		"thinkertoy": "banners/thinkertoy.txt",
	}

	filePath, ok := bannerPaths[bannerFile]
	if !ok {
		// Try to use the argument as a direct file path
		filePath = bannerFile
	}

	banner, err := parse.ParseBanner(filePath)
	if err != nil {
		// Try with .txt extension
		filePath = bannerFile + ".txt"
		banner, err = parse.ParseBanner(filePath)
		if err != nil {
			fmt.Println("Error: Banner file not found or invalid format")
			fmt.Println("Available banners: standard, shadow, thinkertoy")
			return
		}
	}

	output := utils.GenerateASCII(input, banner)
	fmt.Print(output)
}
