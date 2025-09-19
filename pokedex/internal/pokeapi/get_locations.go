package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationJson struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (c *Client) ListLocations(pageUrl *string) (LocationJson, error) {
	var locations LocationJson

	url := baseUrl + "/location-area"
	if pageUrl != nil {
		if *pageUrl != "" {
			url = *pageUrl
		}
	}

	if val, ok := c.cache.Get(url); ok {
		err := json.Unmarshal(val, &locations)
		if err != nil {
			return locations, err
		}

		return locations, nil
	}

	req, err := http.NewRequest(("GET"), url, nil)
	if err != nil {
		return locations, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return locations, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		err := fmt.Errorf("response failed with status code: %d", res.StatusCode)
		return locations, err
	} else if err != nil {
		return locations, err
	}

	err = json.Unmarshal(body, &locations)
	if err != nil {
		return locations, err
	}

	return locations, err
}
