package oidc

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/module/iamsession"
	"github.com/gofiber/fiber/v3"
)

func DiscoveryHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.JSON(service.Discovery())
	}
}

func JWKSHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		keySet, err := service.JWKS()
		if err != nil {
			return err
		}
		return c.JSON(keySet)
	}
}

func AuthorizeHandler(service Service, sessions iamsession.Service, configuration *config.OIDC) fiber.Handler {
	return func(c fiber.Ctx) error {
		start, err := service.StartAuthorization(c.Context(), &entity.AuthorizationRequest{
			ResponseType:        c.Query("response_type"),
			ClientID:            c.Query("client_id"),
			RedirectURI:         c.Query("redirect_uri"),
			Scope:               c.Query("scope"),
			State:               c.Query("state"),
			Nonce:               c.Query("nonce"),
			CodeChallenge:       c.Query("code_challenge"),
			CodeChallengeMethod: c.Query("code_challenge_method"),
		})
		if err != nil {
			return sendAuthorizationError(c, err)
		}

		sessionID := iamsession.CookieID(c, configuration)
		userID, validSession, err := sessions.FindUserID(c.Context(), sessionID)
		if err != nil {
			return err
		}
		if sessionID != "" && !validSession {
			iamsession.ClearCookie(c, configuration)
		}
		if !validSession {
			return c.Redirect().Status(http.StatusFound).To(start.LoginURL)
		}
		redirectURL, err := service.CompleteAuthorization(c.Context(), start.TransactionID, userID)
		if err != nil {
			return sendAuthorizationError(c, err)
		}
		return c.Redirect().Status(http.StatusFound).To(redirectURL)
	}
}

func TokenHandler(service Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Set(fiber.HeaderPragma, "no-cache")
		result, err := service.ExchangeAuthorizationCode(c.Context(), &entity.TokenRequest{
			GrantType:    c.FormValue("grant_type"),
			Code:         c.FormValue("code"),
			ClientID:     c.FormValue("client_id"),
			RedirectURI:  c.FormValue("redirect_uri"),
			CodeVerifier: c.FormValue("code_verifier"),
		})
		if err != nil {
			return sendTokenError(c, err)
		}
		return c.JSON(result)
	}
}

func EndSessionHandler(service Service, sessions iamsession.Service, configuration *config.OIDC) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Set(fiber.HeaderPragma, "no-cache")
		result, err := service.EndSession(
			c.Context(),
			c.Query("id_token_hint"),
			c.Query("post_logout_redirect_uri"),
		)
		if err != nil {
			return sendTokenError(c, err)
		}
		sessionID := iamsession.CookieID(c, configuration)
		userID, validSession, err := sessions.FindUserID(c.Context(), sessionID)
		if err != nil {
			return err
		}
		if validSession && userID != result.Subject {
			return sendTokenError(c, protocolError("invalid_request", "id_token_hint does not identify the active IAM session", nil))
		}
		if err := sessions.Logout(c.Context(), sessionID); err != nil {
			return err
		}
		iamsession.ClearCookie(c, configuration)
		return c.Redirect().Status(http.StatusFound).To(result.PostLogoutRedirectURI)
	}
}

func sendAuthorizationError(c fiber.Ctx, err error) error {
	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) {
		return err
	}
	if protocolErr.RedirectURI == "" {
		return c.Status(http.StatusBadRequest).JSON(protocolErr)
	}
	redirectURI, parseErr := url.Parse(protocolErr.RedirectURI)
	if parseErr != nil {
		return parseErr
	}
	query := redirectURI.Query()
	query.Set("error", protocolErr.Code)
	if protocolErr.Description != "" {
		query.Set("error_description", protocolErr.Description)
	}
	if protocolErr.State != "" {
		query.Set("state", protocolErr.State)
	}
	redirectURI.RawQuery = query.Encode()
	return c.Redirect().Status(http.StatusFound).To(redirectURI.String())
}

func sendTokenError(c fiber.Ctx, err error) error {
	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) {
		return err
	}
	return c.Status(http.StatusBadRequest).JSON(protocolErr)
}
