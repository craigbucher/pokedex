package pokeapi  // declares that this file belongs to the pokeapi package; This means any functions, 
				 // types, or variables defined in this file will be part of the pokeapi package.

// defines a constant named baseURL with the value of the base URL for the PokeAPI:
const (
	baseURL = "https://pokeapi.co/api/v2"
)

// Since baseURL starts with a lowercase letter, it's an unexported (private) constant, meaning it can 
// only be accessed within the pokeapi package itself - other packages won't be able to see or use it.

// This is a common pattern for organizing API-related code. You'd typically use this baseURL constant 
// to build full API endpoints by appending specific paths to it. 

// This approach makes your code more maintainable because if the API base URL ever changes, you only 
// need to update it in one place.