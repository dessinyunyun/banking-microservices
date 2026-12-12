package iamsession

import (
	"net/http"
	"net/url"

	"github.com/dessinyunyun/go-common/apperror"
	requesttransport "github.com/dessinyunyun/go-common/fiberx/request"
	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/adapter/presenter"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func AuthorizationLoginHandler(service Service, configuration *config.OIDC) fiber.Handler {
	return func(c fiber.Ctx) error {
		if err := validateBrowserSessionMutation(c, configuration); err != nil {
			return err
		}
		input := new(entity.AuthorizationLoginInput)
		if err := requesttransport.Body(c, input); err != nil {
			return err
		}
		input.IPAddress = requesttransport.ClientIP(c, requesttransport.WithTrustedProxyHeaders())
		input.UserAgent = c.Get(fiber.HeaderUserAgent)

		result, err := service.LoginAuthorization(c.Context(), input, CookieID(c, configuration))
		if err != nil {
			return err
		}
		SetCookie(c, configuration, result.SessionID, result.ExpiresAt)
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Set(fiber.HeaderPragma, "no-cache")
		return response.Send(c, http.StatusOK, presenter.NewAuthorizationLoginResp(result))
	}
}

func LogoutHandler(service Service, configuration *config.OIDC) fiber.Handler {
	return func(c fiber.Ctx) error {
		if err := validateBrowserSessionMutation(c, configuration); err != nil {
			return err
		}
		if err := service.Logout(c.Context(), CookieID(c, configuration)); err != nil {
			return err
		}
		ClearCookie(c, configuration)
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Set(fiber.HeaderPragma, "no-cache")
		return response.Send(c, http.StatusOK, nil)
	}
}

func validateBrowserSessionMutation(c fiber.Ctx, configuration *config.OIDC) error {
	if !c.Is("json") {
		return apperror.New(
			apperror.BadRequest,
			apperror.WithPublicMessage("Content-Type application/json is required"),
		)
	}
	loginURL, err := url.Parse(configuration.IAMFrontendLoginURL)
	if err != nil {
		return err
	}
	expectedOrigin := loginURL.Scheme + "://" + loginURL.Host
	if c.Get(fiber.HeaderOrigin) != expectedOrigin {
		return apperror.New(apperror.Forbidden)
	}
	return nil
}
