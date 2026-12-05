package http

import (
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"pokemon-lab-bff/internal/http/httpclient"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func TestErrorHandlerStatus(t *testing.T) {
	upstream := func(status int, body string) error {
		return &httpclient.UpstreamError{Method: "GET", URL: "http://api:3030/api/pokemons/x", StatusCode: status, Body: body}
	}

	cases := []struct {
		name     string
		err      error
		want     int
		wantBody string
	}{
		{"upstream 404 is relayed", upstream(404, "not found"), fiber.StatusNotFound, "not found"},
		{"upstream 400 is relayed with its message", upstream(400, "id must be a UUID: x"), fiber.StatusBadRequest, "id must be a UUID: x"},
		{"upstream 409 is our failure", upstream(409, "An unexpected error happened"), fiber.StatusInternalServerError, ""},
		{"upstream 500 is our failure", upstream(500, "boom"), fiber.StatusInternalServerError, ""},
		{"fiber error keeps its code", fiber.NewError(fiber.StatusBadRequest, "bad"), fiber.StatusBadRequest, "bad"},
		{"unknown error", errors.New("boom"), fiber.StatusInternalServerError, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &AppServer{logger: zap.NewNop()}
			app := fiber.New(fiber.Config{ErrorHandler: s.ErrorHandler})
			app.Get("/", func(fiber.Ctx) error { return tc.err })

			resp, err := app.Test(httptest.NewRequest("GET", "/", nil))
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tc.want {
				t.Errorf("status = %d, want %d (body %q)", resp.StatusCode, tc.want, body)
			}
			if tc.wantBody != "" && string(body) != tc.wantBody {
				t.Errorf("body = %q, want %q", body, tc.wantBody)
			}
		})
	}
}
