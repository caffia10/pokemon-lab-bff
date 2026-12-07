package httpclient

import (
	"errors"
	"net/http"
	"net/url"
	"pokemon-lab-bff/internal/config"
	"pokemon-lab-bff/internal/core"
)

type pokemon struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Types        []pokemonType `json:"types"`
	ImgUrl       string        `json:"imgUrl"`
	Category     string        `json:"category"`
	Weight       string        `json:"weight"`
	EvolutionIds []string      `json:"evolutionIds"`
}

type pokemonType struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type PokemonClient struct {
	hCli *http.Client
	cfg  *config.Config
}

func NewPokemonClient(hc *http.Client, cfg *config.Config) *PokemonClient {
	return &PokemonClient{hCli: hc, cfg: cfg}
}

func (pc *PokemonClient) GetPokemon(id string) (*core.Pokemon, error) {
	endpoint, err := url.JoinPath(pc.cfg.PokemonApiURL, id)
	if err != nil {
		return nil, err
	}
	pkm, err := get[*pokemon](pc.hCli, endpoint)
	if err != nil {
		return nil, err
	}
	pkmModel := mapToModel(pkm)
	return &pkmModel, nil
}

func (pc *PokemonClient) CreatePokemon(pkm *core.Pokemon) error {
	return post(pc.hCli, pc.cfg.PokemonApiURL, mapToDTO(pkm))
}

func (pc *PokemonClient) UpdatePokemon(pkm *core.Pokemon) error {
	return put(pc.hCli, pc.cfg.PokemonApiURL, mapToDTO(pkm))
}

func (pc *PokemonClient) DeletePokemon(id string) error {
	endpoint, err := url.JoinPath(pc.cfg.PokemonApiURL, id)
	if err != nil {
		return err
	}
	return delete(pc.hCli, endpoint)
}

func (pc *PokemonClient) ListPokemons(filter *core.PokemonFilter) ([]core.Pokemon, error) {
	// pokedex solo expone GET /api/pokemons (todos); POST en esa ruta es "crear".
	// Filtrar requiere un endpoint de búsqueda en pokedex que todavía no existe.
	if filter != nil && (len(filter.Ids) > 0 || len(filter.Names) > 0 || len(filter.Types) > 0 || len(filter.Categories) > 0) {
		return nil, errors.New("pokemon filter not supported: pokedex has no search endpoint")
	}
	pkms, err := get[[]*pokemon](pc.hCli, pc.cfg.PokemonApiURL)
	if err != nil {
		return nil, err
	}
	ret := make([]core.Pokemon, len(pkms))
	for i, pkm := range pkms {
		ret[i] = mapToModel(pkm)
	}
	return ret, nil
}

func mapToModel(pkm *pokemon) core.Pokemon {
	types := make([]string, len(pkm.Types))
	for i, t := range pkm.Types {
		types[i] = t.Name
	}
	return core.Pokemon{
		ID:           pkm.ID,
		Name:         pkm.Name,
		Types:        types,
		ImgUrl:       pkm.ImgUrl,
		Category:     pkm.Category,
		Weight:       pkm.Weight,
		EvolutionIds: pkm.EvolutionIds,
	}
}

func mapToDTO(pkm *core.Pokemon) *pokemon {
	types := make([]pokemonType, len(pkm.Types))
	for i, t := range pkm.Types {
		types[i] = pokemonType{Name: t}
	}
	return &pokemon{
		ID:           pkm.ID,
		Name:         pkm.Name,
		Types:        types,
		ImgUrl:       pkm.ImgUrl,
		Category:     pkm.Category,
		Weight:       pkm.Weight,
		EvolutionIds: pkm.EvolutionIds,
	}
}
