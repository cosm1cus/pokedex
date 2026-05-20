package main

import (
	"time"

	"github.com/cosm1cus/pokedex/internal/api"
)

func main() {
	pokeClient := api.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeapiClient: *pokeClient,
		pokedex:       make(map[string]pokemon),
	}

	startRepl(cfg)
}
