package main

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/Fry-Fr/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide the name of a Pokémon")
	}
	pokemonName := args[0]
	pokemon, err := cfg.pokeapiClient.GetPokemonByName(pokemonName)
	if err != nil {
		return err
	}

	if ok := attemptCatch(pokemon); ok {
		cfg.pokedex.AddToPokedex(pokemon)
	}
	return nil
}

func attemptCatch(p pokeapi.Pokemon) bool {
	fmt.Printf("Throwing a Pokeball at %s...\n", p.Name)
	minExp, maxExp := 40.0, 300.0
	probability := int(math.Round((1 - float64((float64(p.BaseExperience)-minExp)/(maxExp-minExp))) * 100))
	chance := rand.Intn(100)
	if probability <= chance {
		fmt.Printf("%s escaped!\n", p.Name)
		return false
	} else {
		fmt.Printf("%s was caught!\n", p.Name)
		return true
	}
}
