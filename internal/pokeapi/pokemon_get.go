package pokeapi		// declares that this file belongs to the pokeapi package; This means any functions, 
				 	// types, or variables defined in this file will be part of the pokeapi package.

import (
	"encoding/json"
	"io"
	"net/http"
)

// GetPokemon - This is a method on a Client struct (likely your HTTP client):
// It takes a 'pokemonName' as a string
// It returns a 'Pokemon' struct and an error:
func (c *Client) GetPokemon(pokemonName string) (Pokemon, error) {
	// Construct the 'location-area' URL from the baseURL and pokemonName:
	url := baseURL + "/pokemon/" + pokemonName

	// Try to get a cached value for the key url from your cache:
	if val, ok := c.cache.Get(url); ok {			// val will hold the cached data (if present)
		pokemonResp := Pokemon{}					// Create an empty pokemonResp struct
		err := json.Unmarshal(val, &pokemonResp)	// unmarshal/convert the JSON-formatted val (which is a []byte) into the struct
		if err != nil {
			// If unmarshaling fails, return an error:
			return Pokemon{}, err
		}
		// If successful, return the filled struct and nil to indicate no error:
		return pokemonResp, nil
	}

	// Create a GET request to the URL and handle any errors:
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	// Execute the request using the HTTP client and handle any errors:
	resp, err := c.httpClient.Do(req)
	if err != nil {
		// return an empty Pokemon{} struct and the error that occurred:
		return Pokemon{}, err
	}
	// Ensure the response body is closed when the function exits:
	defer resp.Body.Close()

	// Read all data from the response body into a byte slice and handle any errors:
	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		// return an empty Pokemon{} struct and the error that occurred:
		return Pokemon{}, err
	}

	// Creates an empty Pokemon struct:
	pokemonResp := Pokemon{}
	// Unmarshal (convert) the JSON data into the Go struct:
	err = json.Unmarshal(dat, &pokemonResp)
	if err != nil {
		return Pokemon{}, err
	}

	// Add the url to the cache:
	c.cache.Add(url, dat)

	return pokemonResp, nil
}
