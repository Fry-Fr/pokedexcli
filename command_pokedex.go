package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	if len(cfg.pokedex.CaughtPokemons) == 0 {
		fmt.Println(" - No Pokémon caught yet.")
		return nil
	}
	for _, pokemon := range cfg.pokedex.CaughtPokemons {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
