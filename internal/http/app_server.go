package http

import (
	"errors"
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

// maxLoggedBodyBytes caps the request body written to the log.
const maxLoggedBodyBytes = 4 * 1024

func (s *AppServer) ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
	}

	body := c.Body()
	truncated := len(body) > maxLoggedBodyBytes
	if truncated {
		body = body[:maxLoggedBodyBytes]
	}

	s.logger.Error("request failed",
		zap.Error(err),
		zap.Int("status_code", code),
		zap.String("method", c.Method()),
		zap.String("path", c.OriginalURL()),
		zap.String("content_type", c.Get(fiber.HeaderContentType)),
		zap.Int("body_size", len(c.Body())),
		// copy: fasthttp reuses the body buffer after the handler returns
		zap.String("body", string(body)),
		zap.Bool("body_truncated", truncated),
	)

	return fiber.DefaultErrorHandler(c, err)
}
