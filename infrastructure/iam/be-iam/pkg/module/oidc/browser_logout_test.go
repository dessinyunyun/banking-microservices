package oidc

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

const testPostLogoutRedirectURI = "https://project-a.example/auth/signed-out"

func TestEndSessionHandlerClearsCentralSessionAndCookieIdempotently(t *testing.T) {
	for _, test := range []struct {
		name      string
		sessionID string
	}{
		{name: "active central session", sessionID: "central-session"},
		{name: "already missing central session"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := testOIDCClient()
			client.PostLogoutRedirectURIs = []string{testPostLogoutRedirectURI}
			service := newOIDCTestService(
				&fakeClientService{client: client},
				newFakeProtocolRepository(),
				&fakeSigner{hintClaims: idTokenHintClaims(testClientID)},
			)
			sessions := &fakeBrowserSessionService{valid: test.sessionID != "", userID: "user-1"}
			app := fiber.New()
			app.Get("/oidc/logout", EndSessionHandler(service, sessions, testOIDCConfig()))

			request := httptest.NewRequest(http.MethodGet, endSessionRequestURL("id-token", testPostLogoutRedirectURI), nil)
			if test.sessionID != "" {
				request.AddCookie(&http.Cookie{Name: "iam_browser_session", Value: test.sessionID})
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("end session request: %v", err)
			}
			defer response.Body.Close()
			if response.StatusCode != http.StatusFound || response.Header.Get("Location") != testPostLogoutRedirectURI {
				t.Fatalf("response = %d %q, want 302 registered redirect", response.StatusCode, response.Header.Get("Location"))
			}
			if len(sessions.logoutSessionIDs) != 1 || sessions.logoutSessionIDs[0] != test.sessionID {
				t.Fatalf("logout sessions = %v, want [%q]", sessions.logoutSessionIDs, test.sessionID)
			}
			setCookie := response.Header.Get("Set-Cookie")
			for _, attribute := range []string{"iam_browser_session=", "path=/", "max-age=0", "httponly", "secure", "samesite=lax"} {
				if !strings.Contains(strings.ToLower(setCookie), attribute) {
					t.Fatalf("cleared cookie %q does not contain %q", setCookie, attribute)
				}
			}
			if response.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("cache control = %q, want no-store", response.Header.Get("Cache-Control"))
			}
		})
	}
}

func TestEndSessionHandlerRejectsInvalidHintBeforeChangingCentralSession(t *testing.T) {
	client := testOIDCClient()
	client.PostLogoutRedirectURIs = []string{testPostLogoutRedirectURI}
	service := newOIDCTestService(
		&fakeClientService{client: client},
		newFakeProtocolRepository(),
		&fakeSigner{verifyErr: errors.New("invalid signature")},
	)
	sessions := new(fakeBrowserSessionService)
	app := fiber.New()
	app.Get("/oidc/logout", EndSessionHandler(service, sessions, testOIDCConfig()))

	request := httptest.NewRequest(http.MethodGet, endSessionRequestURL("tampered", testPostLogoutRedirectURI), nil)
	request.AddCookie(&http.Cookie{Name: "iam_browser_session", Value: "central-session"})
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("end session request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
	if len(sessions.logoutSessionIDs) != 0 || response.Header.Get("Set-Cookie") != "" || response.Header.Get("Location") != "" {
		t.Fatalf("rejected request changed session or redirected: logouts=%v headers=%v", sessions.logoutSessionIDs, response.Header)
	}
}

func TestEndSessionHandlerRejectsHintForDifferentIAMUser(t *testing.T) {
	client := testOIDCClient()
	client.PostLogoutRedirectURIs = []string{testPostLogoutRedirectURI}
	service := newOIDCTestService(
		&fakeClientService{client: client},
		newFakeProtocolRepository(),
		&fakeSigner{hintClaims: idTokenHintClaims(testClientID)},
	)
	sessions := &fakeBrowserSessionService{valid: true, userID: "different-user"}
	app := fiber.New()
	app.Get("/oidc/logout", EndSessionHandler(service, sessions, testOIDCConfig()))

	request := httptest.NewRequest(http.MethodGet, endSessionRequestURL("other-user-token", testPostLogoutRedirectURI), nil)
	request.AddCookie(&http.Cookie{Name: "iam_browser_session", Value: "central-session"})
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("end session request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
	if len(sessions.logoutSessionIDs) != 0 || response.Header.Get("Set-Cookie") != "" || response.Header.Get("Location") != "" {
		t.Fatalf("mismatched subject changed session or redirected: logouts=%v headers=%v", sessions.logoutSessionIDs, response.Header)
	}
}

func endSessionRequestURL(idTokenHint, postLogoutRedirectURI string) string {
	return "/oidc/logout?" + url.Values{
		"id_token_hint":            []string{idTokenHint},
		"post_logout_redirect_uri": []string{postLogoutRedirectURI},
	}.Encode()
}
