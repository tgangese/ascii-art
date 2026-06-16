package main

import (
	"fmt"
	"os"
	"strings"
)
func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: go run . \"text\" [banner]")
		return
	}

	text := os.Args[1]

	style := "standard"
	if len(os.Args) == 3 {
		style = os.Args[2]
	}
	if !strings.HasSuffix(style, ".txt") {
		style += ".txt"
	}
	if _, err := ValidateInput(text); err != nil {
		fmt.Println(err)
		return
	}
	banner, err := LoadBanner(style)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(GenerateArt(text, banner))
}