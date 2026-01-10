package httpclient

import (
	"net/http"
	"pokemon-lab-bff/internal/config"
	"pokemon-lab-bff/internal/core"
)

type RegionClient struct {
	hCli *http.Client
	cfg  *config.Config
}

func NewRegionClient(cli *http.Client, cfg *config.Config) *RegionClient {
	return &RegionClient{hCli: cli, cfg: cfg}
}

func (rc *RegionClient) CreateRegion(region *core.Region) error {
	return post(rc.hCli, rc.cfg.RegionApiURL, region)
}

func (rc *RegionClient) UpdateRegion(region *core.Region) error {
	return put(rc.hCli, rc.cfg.RegionApiURL, region)
}

func (rc *RegionClient) GetRegion(id string) (*core.Region, error) {
	url := rc.cfg.RegionApiURL + id
	return get[*core.Region](rc.hCli, url)
}

func (rc *RegionClient) GetRegionByPost(filter any) (*core.Region, error) {
	return getByPost[*core.Region](rc.hCli, rc.cfg.RegionApiURL+"filter", filter)
}

func (rc *RegionClient) DeleteRegion(id string) error {
	return delete(rc.hCli, rc.cfg.RegionApiURL+id)
}
