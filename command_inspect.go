package main

import (
	"fmt"

	"github.com/Fry-Fr/pokedexcli/internal/pokeapi"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide the name of a Pokémon")
	}
	pokemonName := args[0]
	pokemon, ok := cfg.pokedex.CaughtPokemons[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught %s yet", pokemonName)
	}
	printPokemonDetails(pokemon)

	return nil
}

func printPokemonDetails(p pokeapi.Pokemon) {
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("weight: %d\n", p.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range p.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, t := range p.Types {
		fmt.Printf("  -%s\n", t.Type.Name)
	}
}
