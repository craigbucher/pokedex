package main

import (
	"fmt"
	"os"
)

// Update all commands to now accept a pointer to a "config" struct as a parameter:
// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. explore <area_name>:
func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}