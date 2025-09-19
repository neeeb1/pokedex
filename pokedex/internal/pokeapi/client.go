package pokeapi

import (
	"net/http"
	"time"
	"toothless/boot.dev/pokedexcli/internal/pokecache"
)

// Client struct
type Client struct {
	httpClient http.Client
	cache      pokecache.Cache
}

// Creates a new client takeing a duratioin of time as
func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: *pokecache.NewCache(5 * time.Second),
	}
}
