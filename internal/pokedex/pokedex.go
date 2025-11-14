package pokedex

import (
	"github.com/Fry-Fr/pokedexcli/internal/pokeapi"
)

type Pokedex struct {
	CaughtPokemons map[string]pokeapi.Pokemon
}

func (p *Pokedex) AddToPokedex(pokemon pokeapi.Pokemon) {
	if _, ok := p.CaughtPokemons[pokemon.Name]; !ok {
		p.CaughtPokemons[pokemon.Name] = pokemon
	}
}
