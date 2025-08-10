package main

import (
	"errors"
	"fmt"
)

// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. explore <area_name>:
func commandInspect(cfg *config, args ...string) error {
	// if no name is specified, return an error:
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	// set the 'name' to the first argument:
	name := args[0]
	// Look up name in the caughtPokemon map, give me the Pokemon data if it exists, and also tell me 
	// whether we actually found it:
	pokemon, ok := cfg.caughtPokemon[name]
	// if specified pokemon has not been caught, return an error:
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Println("Name:", pokemon.Name)			// print the pokemon's name
	fmt.Println("Height:", pokemon.Height)		// print the pokemon's height
	fmt.Println("Weight:", pokemon.Weight)		// print the pokemon's weight
	// Loop through and print all of the pokemon's stats:
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	// Loop through and print all of the pokemon's types:
	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Println("  -", typeInfo.Type.Name)
	}
	return nil
}
