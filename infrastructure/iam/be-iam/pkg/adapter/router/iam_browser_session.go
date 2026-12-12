package router

import (
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/module/iamsession"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersIAMBrowserSession(router fiber.Router, service iamsession.Service, configuration *config.OIDC) {
	group := router.Group("/oidc/session")
	group.Post("/login", iamsession.AuthorizationLoginHandler(service, configuration))
	group.Post("/logout", iamsession.LogoutHandler(service, configuration))
}
