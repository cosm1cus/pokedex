package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("Invalid args, ex: inspect pikachu")
	}

	name := args[0]
	pokemon, ok := cfg.pokedex[name]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Println("Name:", pokemon.name)
	fmt.Println("Height:", pokemon.height)
	fmt.Println("Weight:", pokemon.weight)
	fmt.Println("Stats:")

	for _, stat := range pokemon.stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")

	for _, pokemonType := range pokemon.types {
		fmt.Printf("  -%s\n", pokemonType.Type.Name)
	}

	return nil
}
