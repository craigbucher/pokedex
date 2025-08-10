package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. expcatchlore <pokemon_name>:
func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	// // set the 'name' to the first argument: 
	name := args[0]
	// Call the GetPokemon method with the current name, fetching the pokemon 
	// data from the PokeAPI:
	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	// If there's an error fetching data, return the error and exit the function:
	if err != nil {
		return err
	}

	// Generate a random integer based on the pokemon's 'BaseExperience':
	res := rand.Intn(pokemon.BaseExperience)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	// if random number is greater than 40, the pokemon escaped
	// this makes pokemon with higher BaseExperience harder to catch:
	if res > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		// If the pokemon escaped, return to the prompt:
		return nil
	}

	// If the pokemon didn't escape:
	fmt.Printf("%s was caught!\n", pokemon.Name)
	fmt.Println("You may now inspect it with the inspect command.")
	// Add it to the map of caught pokemon:
	cfg.caughtPokemon[pokemon.Name] = pokemon
	return nil
}
