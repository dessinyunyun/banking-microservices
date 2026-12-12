package router

import (
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/module/iamsession"
	"github.com/dessinyunyun/iam/pkg/module/oidc"
	"github.com/gofiber/fiber/v3"
)

func RegisterHandlersOIDC(router fiber.Router, service oidc.Service, sessions iamsession.Service, configuration *config.OIDC) {
	router.Get("/.well-known/openid-configuration", oidc.DiscoveryHandler(service))
	router.Get(configuration.AuthorizationEndpointPath, oidc.AuthorizeHandler(service, sessions, configuration))
	router.Post(configuration.TokenEndpointPath, oidc.TokenHandler(service))
	router.Get(configuration.EndSessionEndpointPath, oidc.EndSessionHandler(service, sessions, configuration))
	router.Get(configuration.JWKSPath, oidc.JWKSHandler(service))
}
