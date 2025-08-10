package main

import (
	"time"
	"github.com/bootdotdev/pokedexcli/internal/pokeapi"
)


func main() {
	// call the NewClient function from the pokeapi package to create an instance of a PokeAPI client:
	// set a timeout of 5 seconds for API requests made using this client:
	// set a timeout of 5 minutes for how long responses remain in the cache:
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	// create a new instance of a config struct and assign it to the variable cfg:
	// (&config{...} - This creates a new instance of a struct called config and returns a pointer to it)
	// (pokeapiClient: pokeClient, - initializes the pokeapiClient field of the config struct with 
	// the value stored in the pokeClient variable)
	// ************************************************************************************************
	// ** So after this line executes, cfg will be a pointer to a config struct that has its pokeapiClient 
	// field set to whatever pokeClient contains.
	// In the context of your PokeAPI assignment, this config struct likely holds important state 
	// information like the Next and Previous URLs needed for pagination, along with the HTTP client for 
	// making API requests.
	cfg := &config{
		caughtPokemon: map[string]pokeapi.Pokemon{},	// create a map for caught Pokemon
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}
