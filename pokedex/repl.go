package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		command, valid := getCommands()[input[0]]
		if valid {
			command.callback(&command.config)
		} else {
			fmt.Println("Unknown command")
		}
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

type cliCommand struct {
	name        string
	description string
	config      Config
	callback    func(*Config) error
}

type Config struct {
	baseUrl string
	nextUrl string
	prevUrl string
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
			config:      exit_config,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
			config:      help_config,
		},
		"map": {
			name:        "map",
			description: "Lists next 20 locations from pokeapi",
			callback:    commandMap,
			config:      map_config,
		},
		"mapb": {
			name:        "mapb",
			description: "Lists previous 20 locations from pokeapi",
			callback:    commandMapb,
			config:      map_config,
		},
	}
}
