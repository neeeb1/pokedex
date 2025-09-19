package main

import (
	"fmt"
	"toothless/boot.dev/pokedexcli/internal/pokeapi"
)

func commandMapf(cfg *config) error {
	var locations pokeapi.JsonLocation
	c := cfg.pokeapiClient

	locations, err := c.ListLocations(cfg.nextURL)
	cfg.nextURL = &locations.Next
	cfg.prevURL = &locations.Previous

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return err
}

func commandMapb(cfg *config) error {
	var locations pokeapi.JsonLocation
	c := cfg.pokeapiClient

	locations, err := c.ListLocations(cfg.prevURL)
	cfg.nextURL = &locations.Next
	cfg.prevURL = &locations.Previous

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return err
}
