package commands

import (
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	Callback    func(*Config, []string) error
}

func commandExit(c *Config, _ []string) error {
	c.cache.Close()
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func NewCommands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "display new areas",
			Callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "display previous areas",
			Callback:    commandMapPrevious,
		},
		"explore": {
			name:        "explore",
			description: "display pokemons in area. explore <area_name>",
			Callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Throw a pokeball at pokemon. catch <pokemon_name>",
			Callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Prints catched pokemon data. inspet <pokemon_name>",
			Callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints all catched pokemon`s names.",
			Callback:    commandPokedex,
		},
	}

	commands["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		Callback: func(*Config, []string) error {
			fmt.Println("Welcome to the Pokedex!")
			fmt.Println("Usage:")
			fmt.Println("")

			for key, value := range commands {
				fmt.Printf("%v: %v\n", key, value.description)
			}
			return nil
		},
	}

	return commands
}
