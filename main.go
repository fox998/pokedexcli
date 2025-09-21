package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/fox998/pokedexcli/internal/commands"
	"github.com/fox998/pokedexcli/internal/input"
)

func main() {
	scaner := bufio.NewScanner(os.Stdin)

	cmds := commands.NewCommands()
	config := commands.NewConfig()
	for {
		fmt.Print("Pokedex > ")
		ok := scaner.Scan()
		if !ok {
			return
		}

		userInputStr := scaner.Text()
		if len(userInputStr) == 0 {
			continue
		}

		userInput := input.CleanInput(scaner.Text())
		command, found := cmds[userInput[0]]
		if !found {
			fmt.Println("Unknown command")
			continue
		}

		err := command.Callback(&config, userInput)
		if err != nil {
			fmt.Println(err)
		}
	}
}
