package commands

import (
	"fmt"
)

func commandPokedex(config *Config, args []string) error {

	fmt.Println("Your Pokedex:")
	for key, _ := range config.catchedPokemons {
		fmt.Printf(" - %v\n", key)
	}

	return nil
}
