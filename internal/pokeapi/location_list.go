package pokeapi		// declares that this file belongs to the pokeapi package; This means any functions, 
				 	// types, or variables defined in this file will be part of the pokeapi package.

import (
	"encoding/json"
	"io"
	"net/http"
)

// This is a method on a Client struct (likely your HTTP client):
// It takes a pageURL parameter as a pointer to string (*string) - this allows it to be nil
// It returns a RespShallowLocations struct and an error
func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {

	// ******************************** URL Construction ********************************
	// Construct the 'location-area' URL from the baseURL:
	url := baseURL + "/location-area"
	// If pageURL is provided (not nil), it uses that URL instead:
	// (This is how pagination works - the API gives you "next" and "previous" URLs)
	if pageURL != nil {
		url = *pageURL
	}

	//  Try to get a cached value for the key url from your cache:
	if val, ok := c.cache.Get(url); ok {			// val will hold the cached data (if present)
		locationsResp := RespShallowLocations{}		// Create an empty RespShallowLocations struct
		err := json.Unmarshal(val, &locationsResp)	// unmarshal/convert the JSON-formatted val (which is a []byte) into the struct
		// If unmarshaling fails, return an error:
		if err != nil {
			return RespShallowLocations{}, err
		}
		// If successful, you return the filled struct and nil to indicate no error
		return locationsResp, nil
	}

	// ****************************** Make an HTTP Request ******************************
	// Create a GET request to the URL and handle any errors:
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		// return an empty RespShallowLocations{} struct and the error that occurred:
		return RespShallowLocations{}, err
	}

	// Execute the request using the HTTP client and handle any errors:
	resp, err := c.httpClient.Do(req)
	if err != nil {
		// return an empty RespShallowLocations{} struct and the error that occurred:
		return RespShallowLocations{}, err
	}
	// Ensure the response body is closed when the function exits:
	defer resp.Body.Close()
	
	// *************************** Read and Parse the Response **************************
	// Read all data from the response body into a byte slice and handle any errors:
	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		// return an empty RespShallowLocations{} struct and the error that occurred:
		return RespShallowLocations{}, err
	}

	// Creates an empty RespShallowLocations struct:
	locationsResp := RespShallowLocations{}
	// Unmarshal (convert) the JSON data into the Go struct:
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	return locationsResp, nil
}

// The function handles the HTTP communication with the PokeAPI. The key to making this work is having 
// the right struct definition for RespShallowLocations that matches the PokeAPI response format.