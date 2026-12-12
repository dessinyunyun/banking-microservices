package router

import (
	"net/http"

	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/gofiber/fiber/v3"
)

func RegisterHealth(router fiber.Router) {
	router.Get("/health", func(c fiber.Ctx) error {
		return response.Send(c, http.StatusOK, map[string]string{"status": "ok"})
	})
}
