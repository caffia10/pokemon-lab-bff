package httpclient

import (
	"net/http"
	"net/url"
	"pokemon-lab-bff/internal/config"
	"pokemon-lab-bff/internal/core"
)

type regionSummary struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	PokemonIds []string `json:"pokemons"`
}

type RegionClient struct {
	hCli *http.Client
	cfg  *config.Config
}

func NewRegionClient(cli *http.Client, cfg *config.Config) *RegionClient {
	return &RegionClient{hCli: cli, cfg: cfg}
}

func (rc *RegionClient) CreateRegion(region *core.RegionSummary) error {
	return post(rc.hCli, rc.cfg.RegionApiURL, mapToRegionDTO(region))
}

func (rc *RegionClient) UpdateRegion(region *core.RegionSummary) error {
	return put(rc.hCli, rc.cfg.RegionApiURL, mapToRegionDTO(region))
}

func (rc *RegionClient) GetRegion(id string) (*core.RegionSummary, error) {
	endpoint, err := url.JoinPath(rc.cfg.RegionApiURL, id)
	if err != nil {
		return nil, err
	}
	summary, err := get[*regionSummary](rc.hCli, endpoint)
	if err != nil {
		return nil, err
	}
	return mapToRegionModel(summary), nil
}

// TODO: replace any for a proper filter struct
func (rc *RegionClient) GetRegionByPost(filter any) (*core.RegionSummary, error) {
	endpoint, err := url.JoinPath(rc.cfg.RegionApiURL, "search")
	if err != nil {
		return nil, err
	}
	summary, err := getByPost[*regionSummary](rc.hCli, endpoint, filter)
	if err != nil {
		return nil, err
	}
	return mapToRegionModel(summary), nil
}

func (rc *RegionClient) DeleteRegion(id string) error {
	endpoint, err := url.JoinPath(rc.cfg.RegionApiURL, id)
	if err != nil {
		return err
	}
	return delete(rc.hCli, endpoint)
}

func mapToRegionModel(region *regionSummary) *core.RegionSummary {
	return &core.RegionSummary{
		ID:         region.ID,
		Name:       region.Name,
		PokemonIds: region.PokemonIds,
	}
}

func mapToRegionDTO(region *core.RegionSummary) *regionSummary {
	return &regionSummary{
		ID:         region.ID,
		Name:       region.Name,
		PokemonIds: region.PokemonIds,
	}
}
