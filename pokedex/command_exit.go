package main

import (
	"fmt"
	"os"
)

var exit_config = Config{
	baseUrl: "https://pokeapi.co/api/v2/location-area/",
	nextUrl: "https://pokeapi.co/api/v2/location-area/",
	prevUrl: "https://pokeapi.co/api/v2/location-area/",
}

func commandExit(config *Config) error {
	var err error
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return err
}
