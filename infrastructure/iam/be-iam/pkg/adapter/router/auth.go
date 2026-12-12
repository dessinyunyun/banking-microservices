package router

import (
	"github.com/dessinyunyun/iam/pkg/module/auth"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersAuth(router fiber.Router, svc auth.Service) {
	group := router.Group("/auth")
	group.Post("/register", auth.RegisterHandler(svc))
	group.Post("/login", auth.LoginHandler(svc))
	group.Post("/refresh", auth.RefreshTokenHandler(svc))
	group.Post("/logout", auth.LogoutHandler(svc))
}
