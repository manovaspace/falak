package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
)

func TestRouterRecoversFromHandlerPanic(t *testing.T) {
	app := NewRouter(ModeAll, RouterConfig{}, httpapi.RouteDependencies{})
	app.Get("/panic-probe", func(c fiber.Ctx) error {
		panic("boom")
	})
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/panic-probe", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", resp.StatusCode)
	}
}
