package main

import (
	"fmt"
	"math/rand/v2"
	"toothless/boot.dev/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, name *string) error {
	var pokemon pokeapi.Pokemon
	c := cfg.pokeapiClient

	pokemon, err := c.GetPokemon(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", *name)
	rng := rand.IntN(750)

	if float32(rng) < float32(pokemon.BaseExperience) {
		fmt.Printf("%v escaped!\n", pokemon.Name)
	} else {
		fmt.Printf("%v was caught!\n", pokemon.Name)

		if _, ok := cfg.pokedex[*name]; !ok {
			fmt.Printf("%v was added to the pokedex\n", pokemon.Name)
			cfg.pokedex[*name] = pokemon
		}
	}

	return err
}
