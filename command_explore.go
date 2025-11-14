package main

import (
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a location to explore")
	}

	locationName := args[0]
	locationArea, err := cfg.pokeapiClient.ExploreLocation(locationName)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", locationArea.Name)
	if len(locationArea.PokemonEncounters) > 0 {
		fmt.Println("Found Pokémon:")
		for _, encounter := range locationArea.PokemonEncounters {
			fmt.Printf("- %s\n", encounter.Pokemon.Name)
		}
	} else {
		fmt.Println(" No Pokémon found.")
	}
	return nil
}
