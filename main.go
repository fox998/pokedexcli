package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fox998/pokedexcli/internal/commands"
)

func cleanInput(input string) []string {
	var cleaned []string
	trimed := strings.TrimSpace(input)
	lower := strings.ToLower(trimed)
	for _, word := range strings.Fields(lower) {
		cleaned = append(cleaned, word)
	}
	return cleaned
}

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

		userInput := cleanInput(scaner.Text())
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
