package httpclient

import (
	"net/http"
	"net/url"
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
	endpoint, err := url.JoinPath(rc.cfg.LocationApiURL, id)
	if err != nil {
		return nil, err
	}
	summary, err := get[*location](rc.hCli, endpoint)
	if err != nil {
		return nil, err
	}
	return mapToLocationModel(summary), nil
}

// TODO: replace any for a proper filter struct
func (rc *LocationClient) List(filter any) ([]core.Location, error) {
	endpoint, err := url.JoinPath(rc.cfg.LocationApiURL, "search")
	if err != nil {
		return nil, err
	}
	summary, err := getByPost[[]location](rc.hCli, endpoint, filter)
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
	endpoint, err := url.JoinPath(rc.cfg.LocationApiURL, id)
	if err != nil {
		return err
	}
	return delete(rc.hCli, endpoint)
}

func mapToLocationModel(l *location) *core.Location {
	return (*core.Location)(l)
}

func mapToLocationDTO(l *core.Location) *location {
	return (*location)(l)
}
