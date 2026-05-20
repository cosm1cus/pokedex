package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(areaName string) (RespLocationsPokemon, error) {
	url := baseURL + "/location-area/" + areaName

	dat, exist := c.pokecache.Get(url)
	if !exist {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return RespLocationsPokemon{}, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return RespLocationsPokemon{}, err
		}
		defer resp.Body.Close()

		if resp.StatusCode > 299 {
			return RespLocationsPokemon{}, fmt.Errorf("Invalid area name: %s", areaName)
		}

		dat, err = io.ReadAll(resp.Body)
		if err != nil {
			return RespLocationsPokemon{}, err

		}

		c.pokecache.Add(url, dat)
	}

	pokemonAreaResp := RespLocationsPokemon{}
	err := json.Unmarshal(dat, &pokemonAreaResp)
	if err != nil {
		return RespLocationsPokemon{}, err
	}

	return pokemonAreaResp, nil
}
