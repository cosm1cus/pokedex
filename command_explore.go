package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Write area name, ex: explore pastoria-city-area")
	}

	name := args[0]
	pokemonLocResp, err := cfg.pokeapiClient.GetLocationArea(name)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s ...\n", name)
	fmt.Println("Found Pokemon:")

	for _, v := range pokemonLocResp.PokemonEncounters {
		pokemonName := v.Pokemon.Name
		fmt.Println("-", pokemonName)
	}

	return nil
}
