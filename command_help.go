package main

import "fmt"

// Update all commands to now accept a pointer to a "config" struct as a parameter:
// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. explore <area_name>:
func commandHelp(cfg *config, args ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}