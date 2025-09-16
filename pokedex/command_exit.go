package main

import (
	"fmt"
	"os"
)

func commandExit(cfg *config) error {
	var err error
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return err
}
