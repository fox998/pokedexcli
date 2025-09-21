package commands

import (
	"errors"
	"fmt"
)

func commandInspect(config *Config, args []string) error {
	if len(args) != 2 {
		return errors.New("usage: inspect <pokemon_name>")
	}

	pokemonName := args[1]
	data, found := config.catchedPokemons[pokemonName]
	if !found {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Printf("Name: %v\n", pokemonName)
	fmt.Printf("Height: %v\n", data.Height)
	fmt.Printf("Weight: %v\n", data.Weight)

	fmt.Println("Stats:")
	for _, statData := range data.Stats {
		fmt.Printf("  -%v: %v\n", statData.Stat.Name, statData.BaseStat)
	}

	fmt.Println("Types:")
	for _, typeData := range data.Types {
		fmt.Printf("  - %v\n", typeData.Type.Name)
	}

	return nil
}
