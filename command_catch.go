package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("Inval args, ex: catch pikachu")
	}

	name := args[0]
	data, err := cfg.pokeapiClient.GetPokemonInfo(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemonLvl := data.BaseExperience
	randLimit := 40 + int(pokemonLvl/10)
	dice := rand.Intn(pokemonLvl)

	if dice > randLimit {
		fmt.Printf("%s escaped!\n", name)
		return nil
	}

	fmt.Printf("%s was caught!\n", name)

	caughtPokemon := pokemon{
		id:             data.ID,
		name:           data.Name,
		baseExperience: data.BaseExperience,
		height:         data.Height,
		order:          data.Order,
		weight:         data.Weight,
		stats:          data.Stats,
		types:          data.Types,
	}

	cfg.pokedex[name] = caughtPokemon

	return nil
}
