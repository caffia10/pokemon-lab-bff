package http

import (
	"pokemon-lab-bff/internal/core"
	"pokemon-lab-bff/internal/http/httpclient"

	"github.com/gofiber/fiber/v3"
)

func CreatePokemonHandler(pkmCli *httpclient.PokemonClient) fiber.Handler {
	return func(c fiber.Ctx) error {

		var pkm core.Pokemon
		if err := c.Bind().Body(&pkm); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid request body: "+err.Error())
		}

		if err := pkmCli.CreatePokemon(&pkm); err != nil {
			return err
		}

		return c.SendStatus(fiber.StatusCreated)
	}
}

func GetPokemonHandler(pkmCli *httpclient.PokemonClient) fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Params("id")

		if id == "" {
			return fiber.NewError(fiber.StatusBadRequest, "missing pokemon id")
		}

		pkm, err := pkmCli.GetPokemon(id)
		if err != nil {
			return err
		}

		return c.JSON(pkm)
	}
}

func UpdatePokemonHandler(pkmCli *httpclient.PokemonClient) fiber.Handler {
	return func(c fiber.Ctx) error {

		var pkm core.Pokemon
		if err := c.Bind().Body(&pkm); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid request body: "+err.Error())
		}

		if err := pkmCli.UpdatePokemon(&pkm); err != nil {
			return err
		}

		return c.SendStatus(fiber.StatusOK)
	}
}

func DeletePokemonHandler(pkmCli *httpclient.PokemonClient) fiber.Handler {
	return func(c fiber.Ctx) error {

		id := c.Params("id")

		if id == "" {
			return fiber.NewError(fiber.StatusBadRequest, "missing pokemon id")
		}

		if err := pkmCli.DeletePokemon(id); err != nil {
			return err
		}

		return c.SendStatus(fiber.StatusOK)
	}
}

func ListPokemonsHandler(pkmCli *httpclient.PokemonClient) fiber.Handler {
	return func(c fiber.Ctx) error {
		// send empty filter for now, but you can extend the handler to parse query params and build the filter
		pkm, err := pkmCli.ListPokemons(&core.PokemonFilter{})
		if err != nil {
			return err
		}

		return c.JSON(pkm)
	}
}
