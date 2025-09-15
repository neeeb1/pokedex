package main

import (
	"fmt"
)

var help_config = Config{
	baseUrl: "https://pokeapi.co/api/v2/location-area/",
	nextUrl: "https://pokeapi.co/api/v2/location-area/",
	prevUrl: "https://pokeapi.co/api/v2/location-area/",
}

func commandHelp(config *Config) error {
	var err error

	fmt.Println("Welcome to the Pokedex!")
	fmt.Println()

	fmt.Println("Usage:")
	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return err
}
