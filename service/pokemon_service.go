package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/vmachadoss/poke-client/client"
	"github.com/vmachadoss/poke-client/model"
)

type PokemonService struct {
	client *client.HTTPClient
}

func NewPokemonService(client *client.HTTPClient) *PokemonService {
	return &PokemonService{client: client}
}

func (s *PokemonService) GetPokemon(ctx context.Context, name string) (*model.Pokemon, error) {
	path := "/pokemon/" + strings.ToLower(name)
	p, err := client.Get[model.Pokemon](s.client, ctx, path)

	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("busca cancelada: %w", ctx.Err())
		}
		if client.IsNotFound(err) {
			return nil, fmt.Errorf("pokémon %q not found", name)
		}
		return nil, fmt.Errorf("GetPokemon(%s): %w", name, err)
	}
	return &p, nil
}

func (s *PokemonService) ListPokemons(ctx context.Context, limit int) ([]model.NamedResource, error) {
	path := fmt.Sprintf("/pokemon?limit=%d", limit)
	list, err := client.Get[model.PokemonList](s.client, ctx, path)

	if err != nil {
		return nil, fmt.Errorf("ListPokemons: %w", err)
	}
	return list.Results, nil
}

func (s *PokemonService) Types(p *model.Pokemon) []string {
	types := make([]string, len(p.Types))

	for i, t := range p.Types {
		types[i] = t.Type.Name
	}

	return types
}
