package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Hello, World!")
}

func cleanInput(text string) []string {
	cleanText := strings.Fields(text)

	for i, word := range cleanText {
		cleanText[i] = strings.TrimSpace(word)
		cleanText[i] = strings.ToLower(word)
	}
	return cleanText
}
