package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 3 {
		fmt.Println("usage: go run . \"text\" banner")
		return
	}

	text := os.Args[1]
	style := os.Args[2]

	_, err := ValidateInput(text)
	if err != nil {
		fmt.Println(err)
		return
	}

	banner, err := LoadBanner(style + ".txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	art := GenerateArt(text, banner)

	fmt.Print(art)
}