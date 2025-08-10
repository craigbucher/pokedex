package main

import (
	"errors"
	"fmt"
)

// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. explore <area_name>:
func commandExplore(cfg *config, args ...string) error {
	// if there aren't any args, return an error:
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	// set the 'name' to the first argument: 
	name := args[0]
	// Call the GetLocation method with the current name, fetching the location 
	// area data from the PokeAPI:
	location, err := cfg.pokeapiClient.GetLocation(name)
	// If there's an error fetching data, return the error and exit the function:
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", location.Name)
	fmt.Println("Found Pokemon: ")
	// Loop through the 'enc' struct returned from the Pokemon API:
	for _, enc := range location.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}
