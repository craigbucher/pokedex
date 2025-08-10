package pokeapi		// declares that this file belongs to the pokeapi package. This means any functions, 
					// types, or variables defined in this file will be part of the pokeapi package

// define a Go struct that represents the JSON response structure from the PokeAPI when you request 
// location areas:
type RespShallowLocations struct {
	Count    int     `json:"count"`			//  total number of location areas available
	Next     *string `json:"next"`			// A pointer to a string containing the URL for the next page of results (can be nil if there's no next page)
	Previous *string `json:"previous"`		// A pointer to a string containing the URL for the previous page of results (can be nil if there's no previous page)
	Results  []struct {						// A slice of anonymous structs containing:
		Name string `json:"name"`				// The name of the location area
		URL  string `json:"url"`				// The API URL to get detailed info about that specific location area
	} `json:"results"`						// Take the "results" array from the JSON and put it into the
											// Results field of your struct.
}											// 

// This struct would be used to unmarshal the JSON response from the PokeAPI location-area endpoint, 
// allowing you to access the location names and pagination URLs in your Go code.

// The backtick strings like `json:"count"` tell Go how to map between the struct fields and JSON field 
// names when marshaling/unmarshaling JSON data.

// The *string type (pointer to string) is used because these fields can be null in the JSON response. 
// In Go, you can't set a regular string to nil, but you can set a *string to nil, which corresponds to 
// null in JSON.

/* Why use tags:
	* JSON field names often use different naming conventions (like snake_case or camelCase)
	* Go field names must start with a capital letter to be exported, but JSON might use lowercase
	* It gives you control over the exact mapping between Go fields and JSON fields
	* Without the tag, Go would try to match field names exactly, which often doesn't work with external APIs.
*/

// Location - define a Go struct that represents the JSON response structure from the PokeAPI when you request 
// location areas:
type Location struct {
	EncounterMethodRates []struct {		// An array (slice) of encounter methods (e.g., walking, surfing), with details about version rates
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`	// Basic properties about the location area
	ID        int `json:"id"`			// Basic properties about the location area
	Location  struct {					// Holds the region/location's name and URL
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`			// Basic properties about the location area
	Names []struct {					// A list of the location's names translated into different languages
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {		//  a slice where each item contains:
		Pokemon struct {				// an object holding the name (like "zubat" or "gyarados") and a URL to more info
			Name string `json:"name"`	
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {		// extra data about version-specific encounter details
			EncounterDetails []struct {
				Chance          int           `json:"chance"`
				ConditionValues []interface{} `json:"condition_values"`
				MaxLevel        int           `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}