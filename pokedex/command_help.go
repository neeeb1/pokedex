package main

import (
	"fmt"
)

func commandHelp(config *config, param *string) error {
	var err error

	fmt.Println("Welcome to the Pokedex!")
	fmt.Println()

	fmt.Println("Usage:")
	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return err
}
