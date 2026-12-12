package oidc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/gofiber/fiber/v3"
)

func TestAuthorizeBrowserSessionBehavior(t *testing.T) {
	tests := []struct {
		name         string
		cookie       string
		sessionValid bool
		wantSignin   bool
		wantClear    bool
	}{
		{name: "no session requires signin", wantSignin: true},
		{name: "valid session bypasses signin", cookie: "valid-session", sessionValid: true},
		{name: "unknown or expired session requires signin", cookie: "expired-session", wantSignin: true, wantClear: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := newFakeProtocolRepository()
			service := newOIDCTestService(&fakeClientService{client: testOIDCClient()}, repository, &fakeSigner{})
			sessions := &fakeBrowserSessionService{valid: test.sessionValid, userID: "user-1"}
			app := fiber.New()
			app.Get("/authorize", AuthorizeHandler(service, sessions, testOIDCConfig()))

			request := httptest.NewRequest(http.MethodGet, authorizationRequestURL(testClientID, testRedirectURI), nil)
			if test.cookie != "" {
				request.AddCookie(&http.Cookie{Name: "iam_browser_session", Value: test.cookie})
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("authorize request: %v", err)
			}
			defer response.Body.Close()
			location := response.Header.Get("Location")
			if response.StatusCode != http.StatusFound {
				t.Fatalf("status = %d, want 302", response.StatusCode)
			}
			if test.wantSignin && location != "https://iam-ui.example/signin?authorization_transaction="+lastTransactionID(repository) {
				t.Fatalf("signin redirect = %q", location)
			}
			if !test.wantSignin {
				parsed, _ := url.Parse(location)
				if parsed.Scheme+"://"+parsed.Host+parsed.Path != testRedirectURI || parsed.Query().Get("code") == "" || parsed.Query().Get("state") != "client-state" {
					t.Fatalf("callback redirect = %q", location)
				}
			}
			if test.wantClear && response.Header.Get("Set-Cookie") == "" {
				t.Fatal("invalid session cookie was not cleared")
			}
		})
	}
}

func TestTwoClientsReuseOneBrowserSession(t *testing.T) {
	clientBRedirect := "https://project-b.example/auth/callback"
	clients := &mappedClientService{clients: map[string]*entity.OIDCClient{
		testClientID: testOIDCClient(),
		"project-b": {
			ClientID:      "project-b",
			IsActive:      true,
			RedirectURIs:  []string{clientBRedirect},
			AllowedScopes: []string{"openid", "profile"},
		},
	}}
	repository := newFakeProtocolRepository()
	service := newOIDCTestService(clients, repository, &fakeSigner{})
	sessions := &fakeBrowserSessionService{valid: true, userID: "user-1"}
	app := fiber.New()
	app.Get("/authorize", AuthorizeHandler(service, sessions, testOIDCConfig()))

	for _, client := range []struct {
		id       string
		redirect string
	}{{testClientID, testRedirectURI}, {"project-b", clientBRedirect}} {
		request := httptest.NewRequest(http.MethodGet, authorizationRequestURL(client.id, client.redirect), nil)
		request.AddCookie(&http.Cookie{Name: "iam_browser_session", Value: "shared-session"})
		response, err := app.Test(request)
		if err != nil {
			t.Fatalf("authorize %s: %v", client.id, err)
		}
		location, _ := url.Parse(response.Header.Get("Location"))
		if location.Scheme+"://"+location.Host+location.Path != client.redirect || location.Query().Get("code") == "" {
			t.Fatalf("client %s did not receive callback: %q", client.id, response.Header.Get("Location"))
		}
	}
	if sessions.findCalls != 2 {
		t.Fatalf("session resolutions = %d, want 2", sessions.findCalls)
	}
}

func authorizationRequestURL(clientID, redirectURI string) string {
	query := url.Values{
		"response_type":         []string{"code"},
		"client_id":             []string{clientID},
		"redirect_uri":          []string{redirectURI},
		"scope":                 []string{"openid profile"},
		"state":                 []string{"client-state"},
		"nonce":                 []string{"client-nonce"},
		"code_challenge":        []string{codeChallenge(testVerifier)},
		"code_challenge_method": []string{"S256"},
	}
	return "/authorize?" + query.Encode()
}

func lastTransactionID(repository *fakeProtocolRepository) string {
	for transactionID := range repository.transactions {
		return transactionID
	}
	return ""
}

type fakeBrowserSessionService struct {
	valid            bool
	userID           string
	findCalls        int
	logoutSessionIDs []string
}

func (s *fakeBrowserSessionService) FindUserID(context.Context, string) (string, bool, error) {
	s.findCalls++
	if !s.valid {
		return "", false, nil
	}
	return s.userID, true, nil
}

func (s *fakeBrowserSessionService) LoginAuthorization(context.Context, *entity.AuthorizationLoginInput, string) (*entity.AuthorizationLoginResult, error) {
	return nil, nil
}

func (s *fakeBrowserSessionService) Logout(_ context.Context, sessionID string) error {
	s.logoutSessionIDs = append(s.logoutSessionIDs, sessionID)
	return nil
}

type mappedClientService struct {
	clients map[string]*entity.OIDCClient
}

func (s *mappedClientService) FindEnabledByClientID(_ context.Context, clientID string) (*entity.OIDCClient, error) {
	client := s.clients[clientID]
	if client == nil {
		return nil, ErrProtocolArtifactNotFound
	}
	return client, nil
}
