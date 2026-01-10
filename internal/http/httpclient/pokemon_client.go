package httpclient

import (
	"net/http"
	"pokemon-lab-bff/internal/config"
	"pokemon-lab-bff/internal/core"
)

type PokemonClient struct {
	hCli *http.Client
	cfg  *config.Config
}

func NewPokemonClient(hc *http.Client, cfg *config.Config) *PokemonClient {
	return &PokemonClient{hCli: hc, cfg: cfg}
}

func (pc *PokemonClient) GetPokemon(id string) (*core.Pokemon, error) {
	url := pc.cfg.PokemonApiURL + id
	return get[*core.Pokemon](pc.hCli, url)
}

func (pc *PokemonClient) CreatePokemon(pkm *core.Pokemon) error {
	return post(pc.hCli, pc.cfg.PokemonApiURL, pkm)
}

func (pc *PokemonClient) UpdatePokemon(pkm *core.Pokemon) error {
	return put(pc.hCli, pc.cfg.PokemonApiURL, pkm)
}

func (pc *PokemonClient) DeletePokemon(id string) error {
	return delete(pc.hCli, pc.cfg.PokemonApiURL+id)
}

func (pc *PokemonClient) ListPokemons() ([]core.Pokemon, error) {
	return get[[]core.Pokemon](pc.hCli, pc.cfg.PokemonApiURL)
}
