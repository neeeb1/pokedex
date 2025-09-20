package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"toothless/boot.dev/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient pokeapi.Client
	nextURL       *string
	prevURL       *string
	pokedex       map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, *string) error
}

func startRepl(cfg *config) {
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
			if len(input) > 1 {
				command.callback(cfg, &input[1])
			} else {
				command.callback(cfg, nil)
			}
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

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Lists next 20 locations from pokeapi",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Lists previous 20 locations from pokeapi",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a specfic location for pokemon",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon in your pokedex",
			callback:    commandInspect,
		},
	}
}
