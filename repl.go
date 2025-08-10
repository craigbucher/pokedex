package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/bootdotdev/pokedexcli/internal/pokeapi"
)

// "config" struct will contain the Next and Previous URLs that you'll need to paginate through location 
// areas:
type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caughtPokemon    map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

// Update all commands to now accept a pointer to a "config" struct as a parameter:
func startRepl(cfg *config) {
	// Initialize a bufio.Scanner by wrapping os.Stdin:
	scanner := bufio.NewScanner(os.Stdin)
		for {
			// Prompt the user:
			fmt.Print("Pokedex > ")
				// Use scanner.Scan() to read the next line of input from os.Stdin: 
				// (This method blocks until a line is available or an error occurs)
				if scanner.Scan() {
					// Access the scanned text using scanner.Text():
					userInput := scanner.Text()			
					// 'Clean' the input:
					words := cleanInput(userInput)
					if len(words) == 0 {
    					continue // skip this iteration if the user just pressed Enter
					}
					commandName := words[0]
					// create an empty slice of strings called args:
					args := []string{}
					// check if there are more than one word in the words slice
					if len(words) > 1 {
						//  If there are, it take everything from index 1 onwards (skipping the first 
						// element) and assign it to args:
						args = words[1:]
					}
					
					command, exists := getCommands()[commandName]
					if exists {
						// call 'command.callback' with a cfg and zero or more args:
						err := command.callback(cfg, args...)
						if err != nil {
							fmt.Println(err)
						}
						// start the loop over again:
						continue
					} else {
						fmt.Println("Unknown command")
						// start the loop over again:
						continue
					}
				}
			
		}
}

// The purpose of this function will be to split the user's input into "words" based on whitespace.
// It should also lowercase the input and trim any leading or trailing whitespace:
func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

// getCommands is a function that, every time it’s called, creates a new map:
// defines a function named getCommands. It returns a value of type map[string]cliCommand, 
// which means a map whose keys are strings and whose values are cliCommand structs:
func getCommands() map[string]cliCommand {
	// starts the creation of a new map. It explicitly makes and returns a map with string 
	// keys and cliCommand values:
	return map[string]cliCommand{
		// Inside the curly braces { ... }, you provide each command with its relevant struct:
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "View details about a caught Pokemon",
			callback:    commandInspect,
		},
		"explore": {
			name:        "explore <location_name>",
			description: "Explore a location",
			callback:    commandExplore,
		},
		"pokedex": {
			name:        "pokedex",
			description: "See all the pokemon you've caught",
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
	}
}