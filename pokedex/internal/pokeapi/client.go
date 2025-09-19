package pokeapi

import (
	"net/http"
	"time"
)

// Client struct
type Client struct {
	httpClient http.Client
}

// Creates a new client takeing a duratioin of time as
func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
