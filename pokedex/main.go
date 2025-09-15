package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleaned := cleanInput(input)
		fmt.Printf("Your command was: %s\n", cleaned[0])
	}
}

func cleanInput(text string) []string {
	cleanText := strings.Fields(text)

	for i, word := range cleanText {
		cleanText[i] = strings.TrimSpace(word)
		cleanText[i] = strings.ToLower(word)
	}
	return cleanText
}
