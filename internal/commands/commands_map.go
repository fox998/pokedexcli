package commands

import (
	"encoding/json"
	"errors"
	"fmt"
)

const LocationCountPerRequest int = 20

type LocationAreasNoIdResult struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous any    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func printLocationArias(offset int, config *Config) error {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/?offset=%v&limit=%v", offset, LocationCountPerRequest)

	data, err := config.getData(url)
	if err != nil {
		return err
	}

	areas := LocationAreasNoIdResult{}
	if err := json.Unmarshal(data, &areas); err != nil {
		return err
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMap(conf *Config, _ []string) error {
	conf.offset++
	err := printLocationArias(conf.offset*LocationCountPerRequest, conf)
	if err != nil {
		return err
	}

	return nil
}

func commandMapPrevious(conf *Config, _ []string) error {
	if conf.offset <= 0 {
		return errors.New("no previos location exist")
	}

	conf.offset--
	err := printLocationArias(conf.offset, conf)
	if err != nil {
		return err
	}

	return nil
}
