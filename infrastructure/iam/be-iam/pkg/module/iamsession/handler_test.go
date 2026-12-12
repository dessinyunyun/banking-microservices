package iamsession_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/fiberx/response"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/module/iamsession"
	"github.com/gofiber/fiber/v3"
)

func TestAuthorizationLoginCookieSecurityAttributes(t *testing.T) {
	configuration := browserHandlerConfig()
	service := &fakeBrowserSessionHandlerService{
		loginResult: &entity.AuthorizationLoginResult{
			RedirectURL: "https://registered.example/callback?code=code",
			SessionID:   "opaque-session-id",
			ExpiresAt:   time.Now().UTC().Add(8 * time.Hour),
		},
	}
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler(zaplog.Wrap(nil))})
	app.Post("/login", iamsession.AuthorizationLoginHandler(service, configuration))
	request := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{
		"identifier":"user@example.com",
		"password":"secret",
		"authorization_transaction":"opaque-transaction"
	}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://iam-ui.example")
	request.AddCookie(&http.Cookie{Name: configuration.BrowserSessionCookieName, Value: "old-session"})

	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("login request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	cookies := response.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != configuration.BrowserSessionCookieName || cookie.Value != service.loginResult.SessionID || cookie.Path != "/" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != int(configuration.BrowserSessionTTL) {
		t.Fatalf("insecure browser session cookie: %#v", cookie)
	}
	if service.currentSessionID != "old-session" {
		t.Fatalf("rotation input session = %q", service.currentSessionID)
	}
}

func TestLogoutUsesPostOriginCheckInvalidatesAndClearsCookie(t *testing.T) {
	configuration := browserHandlerConfig()
	service := new(fakeBrowserSessionHandlerService)
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler(zaplog.Wrap(nil))})
	app.Post("/logout", iamsession.LogoutHandler(service, configuration))
	request := httptest.NewRequest(http.MethodPost, "/logout", bytes.NewBufferString(`{}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://iam-ui.example")
	request.AddCookie(&http.Cookie{Name: configuration.BrowserSessionCookieName, Value: "active-session"})

	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("logout request: %v", err)
	}
	defer response.Body.Close()
	if service.loggedOutSessionID != "active-session" {
		t.Fatalf("logged out session = %q", service.loggedOutSessionID)
	}
	cookies := response.Cookies()
	if len(cookies) != 1 || cookies[0].Value != "" || cookies[0].MaxAge >= 0 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("logout cookie was not securely cleared: %#v", cookies)
	}

	rejected := httptest.NewRequest(http.MethodPost, "/logout", bytes.NewBufferString(`{}`))
	rejected.Header.Set("Content-Type", "application/json")
	rejected.Header.Set("Origin", "https://attacker.example")
	response, err = app.Test(rejected)
	if err != nil {
		t.Fatalf("cross-origin logout request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin logout status = %d, want 403", response.StatusCode)
	}
}

func browserHandlerConfig() *config.OIDC {
	return &config.OIDC{
		IAMFrontendLoginURL:          "https://iam-ui.example/signin",
		BrowserSessionTTL:            28800,
		BrowserSessionCookieName:     "iam_browser_session",
		BrowserSessionCookieSecure:   true,
		BrowserSessionCookieSameSite: "Lax",
	}
}

type fakeBrowserSessionHandlerService struct {
	loginResult        *entity.AuthorizationLoginResult
	currentSessionID   string
	loggedOutSessionID string
}

func (s *fakeBrowserSessionHandlerService) FindUserID(context.Context, string) (string, bool, error) {
	return "", false, nil
}

func (s *fakeBrowserSessionHandlerService) LoginAuthorization(_ context.Context, _ *entity.AuthorizationLoginInput, currentSessionID string) (*entity.AuthorizationLoginResult, error) {
	s.currentSessionID = currentSessionID
	return s.loginResult, nil
}

func (s *fakeBrowserSessionHandlerService) Logout(_ context.Context, sessionID string) error {
	s.loggedOutSessionID = sessionID
	return nil
}
