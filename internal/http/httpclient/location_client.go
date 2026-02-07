package httpclient

import (
	"net/http"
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
	url := rc.cfg.RegionApiURL + id
	summary, err := get[*regionSummary](rc.hCli, url)
	if err != nil {
		return nil, err
	}
	return mapToRegionModel(summary), nil
}

// TODO: replace any for a proper filter struct
func (rc *RegionClient) GetRegionByPost(filter any) (*core.RegionSummary, error) {
	summary, err := getByPost[*regionSummary](rc.hCli, rc.cfg.RegionApiURL+"search", filter)
	if err != nil {
		return nil, err
	}
	return mapToRegionModel(summary), nil
}

func (rc *RegionClient) DeleteRegion(id string) error {
	return delete(rc.hCli, rc.cfg.RegionApiURL+id)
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
