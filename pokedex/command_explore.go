package main

import (
	"fmt"
	"toothless/boot.dev/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *config, location *string) error {
	var locationDetails pokeapi.LocationDetailJson
	c := cfg.pokeapiClient

	if location == nil {
		fmt.Println("Please input a location!")
		return nil
	}

	locationDetails, err := c.ListEncounters(location)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %v...\n", *location)
	for _, encounter := range locationDetails.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return err
}
