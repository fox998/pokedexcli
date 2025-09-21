package commands

import (
	"io"
	"net/http"

	"github.com/fox998/pokedexcli/internal/pokecache"
)

type pokemonData struct {
	BaseExperience int `json:"base_experience"`
	Height         int `json:"height"`
	Weight         int `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

type Config struct {
	offset          int
	cache           pokecache.Cache
	catchedPokemons map[string]pokemonData
}

func NewConfig() Config {
	return Config{
		offset:          -1,
		cache:           pokecache.NewCache(5),
		catchedPokemons: make(map[string]pokemonData),
	}
}

func (c *Config) getData(url string) ([]byte, error) {
	if data, found := c.cache.Get(url); found {
		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	c.cache.Add(url, data)
	return data, nil
}
