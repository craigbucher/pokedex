package main

import (
	"errors"
	"fmt"
)

// Fetch and print a batch of Pokémon "location area" names from the PokeAPI:
// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. explore <area_name>:
func commandMapf(cfg *config, args ...string) error {

	// ******************************* Fetch Data ******************************
	// Call the ListLocations method with the current "next" URL, fetching the next page of location 
	// area data from the PokeAPI:
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	// If there's an error fetching data, return the error and exit the function:
	if err != nil {
		return err
	}

	// ************************* Update Pagination URLs ************************
	// After getting the response, update the config to store the next and previous page URL:
	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	// ************************ Print Each Location Name ***********************
	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}

	// ************************** Return Successfully **************************
	return nil
}
// This function gets a page of locations, saves the new pagination URLs, and prints each location's name.

// Fetch and print the previous batch of Pokémon "location area" names from the PokeAPI:
// alter the function signature of all your commands to allow them to allow parameters. 
// E.g. explore <area_name>:
func commandMapb(cfg *config, args ...string) error {
	// **************************** First Page Check ***************************
	// If prevLocationsURL is nil, it means there’s no previous page to go back to; return an error message:
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	// ******************************* Fetch Data ******************************
	// Call the ListLocations method with the current "next" URL, fetching the next page of location 
	// area data from the PokeAPI:
	locationResp, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	// If there's an error fetching data, return the error and exit the function:
	if err != nil {
		return err
	}

	// ************************* Update Pagination URLs ************************
	// After getting the response, update the config to store the next and previous page URL:
	cfg.nextLocationsURL = locationResp.Next
	cfg.prevLocationsURL = locationResp.Previous

	// ************************ Print Each Location Name ***********************
	for _, loc := range locationResp.Results {
		fmt.Println(loc.Name)
	}
	// ************************** Return Successfully **************************
	return nil
}
// This function lets the user move "back" one page in the list of Pokémon location areas. It prevents 
// moving back further if already on the first page.