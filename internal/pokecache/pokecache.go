package pokecache	// declares that this file belongs to the pokecache package. This means any functions, 
					// types, or variables defined in this file will be part of the pokecache package

import (
	"sync"
	"time"
)

// Use a Cache struct to hold a map[string]cacheEntry and a mutex to protect the map across goroutines:
type Cache struct {
	cache map[string]cacheEntry
	mux   *sync.Mutex		// a pointer to a sync.Mutex
}

// A cacheEntry should be a struct with two fields:
type cacheEntry struct {
	createdAt time.Time		// A time.Time that represents when the entry was created
	val       []byte		// A []byte that represents the raw data we're caching
}

// You're using []byte to store the raw response data from the PokeAPI. This is perfect because:
//		* HTTP response bodies are binary data
// 		* []byte can store any kind of data (text, JSON, images, etc.)
//		* It's memory efficient for caching

// You'll probably want to expose a NewCache() function that creates a new cache with a configurable 
// interval (time.Duration)
// Declare a function named 'NewCache' that takes a parameter interval of type 'time.Duration' and 
// returns a Cache value:
func NewCache(interval time.Duration) Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),	// initialize new map, mapping strings to cacheEntry structs
		mux:   &sync.Mutex{},	// initialize a pointer to a new sync.Mutex (to control concurrent access to the cache)
	}
	// Launches a goroutine that runs c.reapLoop(interval). This means reapLoop will execute in the 
	// background, periodically cleaning up the cache according to the interval:
	go c.reapLoop(interval)

	return c
}

// Create a cache.Add() method that adds a new entry to the cache. It should take a key (a string) 
// and a val (a []byte):
// (This is a method on the *Cache type (note the pointer receiver))
func (c *Cache) Add(key string, value []byte) {
	// Locks the mutex. This ensures that only one goroutine can modify or access the cache's internal 
	// map at a time:
	c.mux.Lock()
	// schedules unlocking the mutex when the function returns, ensuring safe release even if an error 
	// occurs (or if the function panics):
	defer c.mux.Unlock()
	// Adds (or update) an entry in the cache:
	c.cache[key] = cacheEntry{
		createdAt: time.Now().UTC(),	// when the entry was added (current UTC time)
		val:       value,				// the actual data ([]byte) being cached
	}
}

// Create a cache.Get() method that gets an entry from the cache. It should take a key (a string) and 
// return a []byte and a bool. The bool should be true if the entry was found and false if it wasn't.
// (This is a method on the *Cache type (note the pointer receiver))
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()						// lock the mutex to safely access the shared cache map
	defer c.mux.Unlock()				// ensure the lock is always released when the function returns
	val, ok := c.cache[key]				// retrieve a value from the cache map by the provided key
	return val.val, ok					// return the cached value (val.val) and the boolean ok
}

// Create a cache.reapLoop() method that is called when the cache is created (by the NewCache function). 
// Each time an interval (the time.Duration passed to NewCache) passes it should remove any entries that 
// are older than the interval:
func (c *Cache) reapLoop(interval time.Duration) {
	// Creates a new ticker that "ticks" every interval. This is essentially a timer that fires 
	// repeatedly, at regular time intervals:
	ticker := time.NewTicker(interval)
	// Create a loop that runs every time the ticker "ticks":
	for range ticker.C {					// ticker.C is a channel of type <-chan time.Time
		c.reap(time.Now().UTC(), interval)	// call the 'reap' goroutine at each 'interval'
	}										// Every time the interval elapses, the ticker sends the 
}											// current time into ticker.C

// time.NewTicker in Go creates and returns a new Ticker object. This Ticker contains a channel, 
// accessible via its .C field, which sends the current time at regular intervals specified by the 
// duration argument passed to NewTicker.

// Create a cache.reapLoop() method that is called when the cache is created (by the NewCache function):
func (c *Cache) reap(now time.Time, last time.Duration) {
	// Lock the mutex to prevent other goroutines from accessing the cache while old entries are 
	// being deleted:
	c.mux.Lock()
	// Ensures it always unlocks afterward:
	defer c.mux.Unlock()
	// Iterates over every item in the cache:
	for k, v := range c.cache {
		// Check if the entry was created before the expiration time (now minus last seconds/minutes/etc):
		if v.createdAt.Before(now.Add(-last)) {
			// If true, remove that entry:
			delete(c.cache, k)
		}
	}
}
