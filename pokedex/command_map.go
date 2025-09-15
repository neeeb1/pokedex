package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var map_config = Config{
	baseUrl: "https://pokeapi.co/api/v2/location-area/",
	nextUrl: "https://pokeapi.co/api/v2/location-area/",
	prevUrl: "https://pokeapi.co/api/v2/location-area/",
}

type jsonLocation struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous any    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(config *Config) error {
	var locations jsonLocation

	URL := fmt.Sprintf("%s", config.nextUrl)

	res, err := http.Get(URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		err := fmt.Errorf("response failed with status code: %d", res.StatusCode)
		return err
	}
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, &locations)
	if err != nil {
		return err
	}

	map_config.nextUrl = locations.Next
	if locations.Previous != nil {
		map_config.prevUrl = fmt.Sprintf("%v", locations.Previous)
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
	return err
}

func commandMapb(config *Config) error {
	var locations jsonLocation

	URL := fmt.Sprintf("%s", config.prevUrl)

	res, err := http.Get(URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		err := fmt.Errorf("response failed with status code: %d", res.StatusCode)
		return err
	}
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, &locations)
	if err != nil {
		return err
	}

	map_config.nextUrl = locations.Next
	if locations.Previous != nil {
		map_config.prevUrl = fmt.Sprintf("%v", locations.Previous)
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
	return err
}
