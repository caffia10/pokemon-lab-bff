package application

import (
	"context"
	"pokemon-lab-bff/internal/core"
	"pokemon-lab-bff/internal/http/httpclient"
	"sync"

	"go.uber.org/zap"
)

type RegionRetriever struct {
	regionClient   *httpclient.RegionClient
	pokemonClient  *httpclient.PokemonClient
	locationClient *httpclient.LocationClient
	logger         *zap.Logger
}

func NewRegionRetriever(
	regionCli *httpclient.RegionClient,
	pkmCli *httpclient.PokemonClient,
	locationCli *httpclient.LocationClient,
	logger *zap.Logger) *RegionRetriever {

	return &RegionRetriever{
		regionClient:   regionCli,
		pokemonClient:  pkmCli,
		locationClient: locationCli,
		logger:         logger}
}

func (rr *RegionRetriever) Do(ctx context.Context, id string) (*core.Region, error) {
	regionSummary, err := rr.regionClient.GetRegion(id)
	if err != nil {
		return nil, err
	}
	region := &core.Region{
		ID:   regionSummary.ID,
		Name: regionSummary.Name,
	}

	// in case you want always retrieve all data and fail if any of them fails,
	// you can use the error group to retrieve all pokemons in parallel and fail if any of them fails
	/*
			ewg := errgroup.WithContext(ctx, errgroup.WithMaxConcurrency(5))

		ewg.Go(func() error {
			pokemons, err := rr.pokemonClient.ListPokemons(&core.PokemonFilter{Ids: regionSummary.PokemonIds})
			if err != nil {
				return err
			}
			region.Pokemons = pokemons
			return nil
		})

		if err := ewg.Wait(); err != nil {
			return nil, err
		}
	*/

	wg := sync.WaitGroup{}

	wg.Go(func() {

		pkms, err := rr.pokemonClient.ListPokemons(&core.PokemonFilter{Ids: regionSummary.PokemonIds})
		if err != nil {
			rr.logger.Error("failed to retrieve pokemons", zap.Error(err))
			return
		}

		pkmsIdsSet := make(map[string]struct{}, len(pkms))

		for _, pkm := range regionSummary.StarterPkmIds {
			pkmsIdsSet[pkm] = struct{}{}
		}

		for i, pkm := range pkms {
			_, ok := pkmsIdsSet[pkm.ID]
			pkms[i].IsStarter = ok
		}

		region.Pokemons = pkms
	})

	wg.Go(func() {

		filter := map[string]any{"ids": regionSummary.Locations}
		locations, err := rr.locationClient.List(filter)
		if err != nil {
			rr.logger.Error("failed to retrieve locations", zap.Error(err))
			return
		}

		region.Locations = locations
	})

	wg.Wait()

	return region, nil
}
