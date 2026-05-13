package main

import (
	"fmt"
	"os"
)

func main() {
	
	bannerFile := "standard.txt"

	args := os.Args[1:]

	switch len(args) {
	case 0:
		fmt.Fprintln(os.Stderr, "Usage: go run . [STRING] [BANNER]")
		os.Exit(1)
	case 1:
		// Only text provided, use default banner
	case 2:
		bannerFile = args[1] + ".txt"
	default:
		fmt.Fprintln(os.Stderr, "Usage: go run . [STRING] [BANNER]")
		os.Exit(1)
	}

	text := args[0]

	if invalidRune, err := ValidateInput(text); err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid character %q in input\n", invalidRune)
		os.Exit(1)
	}

	banner, err := LoadBanner(bannerFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not load banner file %q: %v\n", bannerFile, err)
		os.Exit(1)
	}
	result := GenerateArt(text, banner)
	fmt.Print(result)
}