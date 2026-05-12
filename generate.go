package main

import "strings"

func GenerateArt(text string, bannerMap map[rune][]string) string {
	if text == "" {
		return ""
	}

	text = strings.ReplaceAll(text, "\n", "\\n")

	slice := SplitInput(text)

	var line strings.Builder

	for i, word := range slice {
		if word == "" {
			if i == len(slice)-1 {
				continue
			}
			line.WriteString("\n")
			continue
		}
		renderLine := RenderLine(word, bannerMap)
		for i := 0; i < 8; i++ {
			
			line.WriteString(renderLine[i] + "\n")

		}

	}
	return line.String()

}
