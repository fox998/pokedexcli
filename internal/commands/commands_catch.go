package commands

import (
	"errors"
	"fmt"
	"math/rand"
)

func getPokemonData(config *Config, pokemonName string) (pokemonData, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%v/", pokemonName)
	res, err := getScruct[pokemonData](url, config)
	return res, err
}

func commandCatch(config *Config, args []string) error {

	if len(args) != 2 {
		return errors.New("expected command with one param. catch <pokemon_name>")
	}

	pokemonName := args[1]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	data, err := getPokemonData(config, pokemonName)
	if err != nil {
		return err
	}

	if rand.Intn(data.BaseExperience) > 50 {
		fmt.Printf("%v escaped!\n", pokemonName)
		return nil
	}

	fmt.Printf("%v was caught!\n", pokemonName)
	config.catchedPokemons[pokemonName] = data
	return nil
}
