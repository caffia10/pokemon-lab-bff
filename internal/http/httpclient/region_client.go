package httpclient

import (
	"net/http"
	"pokemon-lab-bff/internal/config"
	"pokemon-lab-bff/internal/core"
)

type location struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// TODO: add more fields if needed
}

type LocationClient struct {
	hCli *http.Client
	cfg  *config.Config
}

func NewLocationClient(cli *http.Client, cfg *config.Config) *LocationClient {
	return &LocationClient{hCli: cli, cfg: cfg}
}

func (rc *LocationClient) CreateLocation(location *core.Location) error {
	return post(rc.hCli, rc.cfg.LocationApiURL, mapToLocationDTO(location))
}

func (rc *LocationClient) UpdateLocation(location *core.Location) error {
	return put(rc.hCli, rc.cfg.LocationApiURL, mapToLocationDTO(location))
}

func (rc *LocationClient) GetLocation(id string) (*core.Location, error) {
	url := rc.cfg.LocationApiURL + id
	summary, err := get[*location](rc.hCli, url)
	if err != nil {
		return nil, err
	}
	return mapToLocationModel(summary), nil
}

// TODO: replace any for a proper filter struct
func (rc *LocationClient) List(filter any) ([]core.Location, error) {
	summary, err := getByPost[[]location](rc.hCli, rc.cfg.LocationApiURL+"search", filter)
	if err != nil {
		return nil, err
	}

	locations := make([]core.Location, len(summary))
	for i, l := range summary {
		locations[i] = core.Location(l)
	}

	return locations, nil
}

func (rc *LocationClient) DeleteLocation(id string) error {
	return delete(rc.hCli, rc.cfg.LocationApiURL+id)
}

func mapToLocationModel(l *location) *core.Location {
	return (*core.Location)(l)
}

func mapToLocationDTO(l *core.Location) *location {
	return (*location)(l)
}
