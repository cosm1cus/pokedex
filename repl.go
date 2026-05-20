package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/cosm1cus/pokedex/internal/api"
)

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Dispays the names of 20 location areas",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of previous 20 locations areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays the names of all pokemons in location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon by name",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Get info about pokemon from pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Gat all caught pokemons from pokedex",
			callback:    commandPokedex,
		},
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	pokeapiClient    api.Client
	pokedex          map[string]pokemon
	nextLocationsURL *string
	prevLocationsURL *string
}

type pokemon struct {
	id             int
	name           string
	baseExperience int
	height         int
	order          int
	weight         int
	stats          []api.Stat
	types          []api.Type
}

func startRepl(cfg *config) {
	replScanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()

	for {
		fmt.Print("Pokedex > ")
		replScanner.Scan()

		text := replScanner.Text()
		cleanText := cleanInput(text)
		if len(cleanText) == 0 {
			continue
		}

		command := cleanText[0]
		args := []string{}
		if len(cleanText) > 1 {
			args = cleanText[1:]
		}

		c, ok := commands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := c.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func cleanInput(text string) []string {
	lowerText := strings.ToLower(text)
	splitedText := strings.Fields(lowerText)
	return splitedText
}
