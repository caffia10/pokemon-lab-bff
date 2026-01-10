package http

import (
	"fmt"
	"pokemon-lab-bff/internal/config"
	"pokemon-lab-bff/internal/http/httpclient"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

type AppServer struct {
	cfg    *config.Config
	router *fiber.App
	pkmCli *httpclient.PokemonClient
	logger *zap.Logger
}

func NewAppServer(pkmCli *httpclient.PokemonClient, cfg *config.Config) *AppServer {

	s := &AppServer{pkmCli: pkmCli, cfg: cfg, logger: zap.NewExample()}

	s.router = fiber.New(fiber.Config{
		ErrorHandler: s.ErrorHandler,
	})

	return s
}

func (s *AppServer) Start() error {
	//TODO: register other routes/middlewares
	s.registerPokemonCRUDRoutes()
	return s.router.Listen(fmt.Sprintf(":%s", s.cfg.ServerPort))
}

func (s *AppServer) registerPokemonCRUDRoutes() {
	routes := s.router.Group("/api/pokemons")

	routes.Post("", CreatePokemonHandler(s.pkmCli))
	routes.Get("/:id", GetPokemonHandler(s.pkmCli))
	routes.Put("", UpdatePokemonHandler(s.pkmCli))
	routes.Delete("/:id", DeletePokemonHandler(s.pkmCli))
	routes.Get("", ListPokemonsHandler(s.pkmCli))

}

func (s *AppServer) ErrorHandler(c fiber.Ctx, err error) error {

	s.logger.Error("internal server error", zap.Error(err))

	return fiber.DefaultErrorHandler(c, err)
}
