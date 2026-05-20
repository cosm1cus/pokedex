package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemonInfo(pokemon string) (RespPokemonGet, error) {
	url := baseURL + "/pokemon/" + pokemon

	dat, exist := c.pokecache.Get(url)
	if !exist {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return RespPokemonGet{}, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return RespPokemonGet{}, err
		}
		defer resp.Body.Close()

		if resp.StatusCode > 299 {
			return RespPokemonGet{}, fmt.Errorf("Invalid pokemon name %s", pokemon)
		}

		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return RespPokemonGet{}, err
		}

		c.pokecache.Add(url, dat)
	}

	pokemonInfo := RespPokemonGet{}
	err := json.Unmarshal(dat, &pokemonInfo)
	if err != nil {
		return RespPokemonGet{}, err
	}

	return pokemonInfo, nil
}
