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

// relayedUpstreamStatuses are the downstream answers that describe the caller's request, not a
// failure of the downstream service, so the UI gets the same status. Anything else is our 500.
var relayedUpstreamStatuses = map[int]bool{
	fiber.StatusBadRequest: true,
	fiber.StatusNotFound:   true,
}

func (s *AppServer) ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	// What the client gets; err itself, with the full detail, goes to the log.
	response := err
	var (
		fe *fiber.Error
		ue *httpclient.UpstreamError
	)
	switch {
	case errors.As(err, &fe):
		code = fe.Code
	case errors.As(err, &ue) && relayedUpstreamStatuses[ue.StatusCode]:
		code = ue.StatusCode
		// The downstream's own message (e.g. "id must be a UUID: x"), not ue.Error(), which
		// carries the internal URL.
		response = fiber.NewError(code, ue.Body)
	}

	body := c.Body()
	truncated := len(body) > maxLoggedBodyBytes
	if truncated {
		body = body[:maxLoggedBodyBytes]
	}

	// A 4xx is the caller's problem: keep it out of the error level.
	log := s.logger.Error
	if code < fiber.StatusInternalServerError {
		log = s.logger.Warn
	}
	log("request failed",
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

	return fiber.DefaultErrorHandler(c, response)
}
