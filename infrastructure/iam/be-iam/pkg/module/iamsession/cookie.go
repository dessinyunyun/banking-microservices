package iamsession

import (
	"time"

	"github.com/dessinyunyun/iam/config"
	"github.com/gofiber/fiber/v3"
)

func CookieID(c fiber.Ctx, configuration *config.OIDC) string {
	return c.Cookies(configuration.BrowserSessionCookieName)
}

func SetCookie(c fiber.Ctx, configuration *config.OIDC, sessionID string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     configuration.BrowserSessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt.UTC(),
		MaxAge:   int(configuration.BrowserSessionTTL),
		Secure:   configuration.BrowserSessionCookieSecure,
		HTTPOnly: true,
		SameSite: configuration.BrowserSessionCookieSameSite,
	})
}

func ClearCookie(c fiber.Ctx, configuration *config.OIDC) {
	c.Cookie(&fiber.Cookie{
		Name:     configuration.BrowserSessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(1, 0).UTC(),
		MaxAge:   -1,
		Secure:   configuration.BrowserSessionCookieSecure,
		HTTPOnly: true,
		SameSite: configuration.BrowserSessionCookieSameSite,
	})
}
