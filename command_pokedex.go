package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		return errors.New("no any pokemons in pokedex")
	}

	fmt.Println("Your Pokedex:")

	for k := range cfg.pokedex {
		fmt.Printf("  - %s\n", k)
	}

	return nil
}
