package pokeapi  	// declares that this file belongs to the pokeapi package. This means any functions, 
					// types, or variables defined in this file will be part of the pokeapi package

import (
	"net/http"
	"time"
	"github.com/bootdotdev/pokedexcli/internal/pokecache"
)

// define a new struct type called Client:
type Client struct {
	// http.Client is Go's standard HTTP client from the net/http package, which is used for making 
	// HTTP requests:
	httpClient http.Client
	// Update your code that makes requests to the PokeAPI to use the cache:
	cache      pokecache.Cache
}

// Since httpClient starts with a lowercase letter, it's an unexported (private) field, meaning it can 
// only be accessed from within the same package

// This is a common pattern in Go for creating API clients - you wrap the standard http.Client in your 
// own struct so you can add domain-specific methods and potentially store additional configuration 
// (like base URLs, authentication tokens, etc.) alongside the HTTP client

// In the context of your PokeAPI assignment, this Client struct would be responsible for making HTTP 
// requests to the Pokemon API endpoints.

// define a constructor function that creates and returns a new Client instance:
// Update your code that makes requests to the PokeAPI to use the cache:
func NewClient(timeout, cacheInterval time.Duration) Client {
	// creates and return a new Client struct instance:
	return Client{
		// Initialize and associate a new cache:
		cache: pokecache.NewCache(cacheInterval),
		// initializes the httpClient field of the Client struct with a new http.Client that has its 
		// Timeout field set to the timeout parameter passed into the function:
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

// This is a common Go pattern called a "constructor function" - since Go doesn't have built-in 
// constructors like some other languages, it's conventional to create functions that start with 
// "New" to initialize and return new instances of your types.

// The timeout is useful because it prevents your HTTP requests from hanging indefinitely if the 
// PokeAPI is slow to respond or unreachable.