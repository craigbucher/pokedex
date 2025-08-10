package pokeapi		// declares that this file belongs to the pokeapi package; This means any functions, 
				 	// types, or variables defined in this file will be part of the pokeapi package.		

import (
	"encoding/json"
	"io"
	"net/http"
)

// This is a method on a Client struct (likely your HTTP client):
// It takes a 'locationName' as a string
// It returns a 'Location' struct and an error:
func (c *Client) GetLocation(locationName string) (Location, error) {
	// Construct the 'location-area' URL from the baseURL and locationName:
	url := baseURL + "/location-area/" + locationName

	// Try to get a cached value for the key url from your cache:
	if val, ok := c.cache.Get(url); ok {			// val will hold the cached data (if present)
		locationResp := Location{}					// Create an empty locationResp struct
		err := json.Unmarshal(val, &locationResp)	// unmarshal/convert the JSON-formatted val (which is a []byte) into the struct
		// If unmarshaling fails, return an error:
		if err != nil {
			return Location{}, err
		}
		// If successful, you return the filled struct and nil to indicate no error
		return locationResp, nil
	}

	// Create a GET request to the URL and handle any errors:
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		// return an empty Location{} struct and the error that occurred:
		return Location{}, err
	}

	// Execute the request using the HTTP client and handle any errors:
	resp, err := c.httpClient.Do(req)
	if err != nil {
		// return an empty Location{} struct and the error that occurred:
		return Location{}, err
	}
	// Ensure the response body is closed when the function exits:
	defer resp.Body.Close()

	// Read all data from the response body into a byte slice and handle any errors:
	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		// return an empty Location{} struct and the error that occurred:
		return Location{}, err
	}

	// Creates an empty Location struct:
	locationResp := Location{}
	// Unmarshal (convert) the JSON data into the Go struct:
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return Location{}, err
	}

	c.cache.Add(url, dat)

	return locationResp, nil
}

// The function handles the HTTP communication with the PokeAPI. The key to making this work is having 
// the right struct definition for Location that matches the PokeAPI response format.