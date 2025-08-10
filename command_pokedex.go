package main

import (
	"fmt"
)

// alter the function signature of all your commands to allow them to allow parameters. 
func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	// Loop through all items in the 'caughtPokemon' map:
	for _, p := range cfg.caughtPokemon {
		fmt.Printf(" - %s\n", p.Name)
	}
	return nil
}