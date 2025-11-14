package main

import (
	"time"

	"github.com/Fry-Fr/pokedexcli/internal/pokeapi"
	"github.com/Fry-Fr/pokedexcli/internal/pokedex"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, time.Minute*5)
	pokedex := pokedex.Pokedex{
		CaughtPokemons: make(map[string]pokeapi.Pokemon),
	}

	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex:       pokedex,
	}

	startRepl(cfg)
}
