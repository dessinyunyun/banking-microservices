package oidc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/go-common/repoerr"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

const (
	testClientID         = "project-a"
	testResourceAudience = "project-a-api"
	testRedirectURI      = "https://project-a.example/auth/callback"
	testProjectBClientID = "project-b"
	testProjectBAudience = "project-b-api"
	testProjectBRedirect = "http://localhost:5175/auth/callback"
	testVerifier         = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG"
)

func TestBeginAuthorizationEnforcesClientRedirectScopeAndPKCE(t *testing.T) {
	validClient := testOIDCClient()
	tests := []struct {
		name       string
		client     *entity.OIDCClient
		clientErr  error
		modify     func(*entity.AuthorizationRequest)
		wantCode   string
		wantStored bool
	}{
		{name: "valid request", client: validClient, wantStored: true},
		{name: "unknown client", clientErr: repoerr.ErrNotFound, wantCode: "unauthorized_client"},
		{name: "raw missing client", clientErr: gorm.ErrRecordNotFound, wantCode: "unauthorized_client"},
		{name: "disabled client", client: disabledTestOIDCClient(), wantCode: "unauthorized_client"},
		{
			name:     "redirect prefix is not accepted",
			client:   validClient,
			modify:   func(request *entity.AuthorizationRequest) { request.RedirectURI += "/extra" },
			wantCode: "invalid_request",
		},
		{
			name:     "registered wildcard is not expanded",
			client:   clientWithRedirect("https://project-a.example/*"),
			wantCode: "invalid_request",
		},
		{
			name:     "openid scope is required",
			client:   validClient,
			modify:   func(request *entity.AuthorizationRequest) { request.Scope = "profile" },
			wantCode: "invalid_scope",
		},
		{
			name:     "plain PKCE is rejected",
			client:   validClient,
			modify:   func(request *entity.AuthorizationRequest) { request.CodeChallengeMethod = "plain" },
			wantCode: "invalid_request",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := newFakeProtocolRepository()
			service := newOIDCTestService(
				&fakeClientService{client: test.client, err: test.clientErr},
				repository,
				&fakeSigner{},
			)
			request := validAuthorizationRequest()
			if test.modify != nil {
				test.modify(request)
			}

			redirect, err := service.BeginAuthorization(context.Background(), request)
			if test.wantCode != "" {
				assertProtocolErrorCode(t, err, test.wantCode)
				if len(repository.transactions) != 0 {
					t.Fatal("invalid authorization request was stored")
				}
				return
			}
			if err != nil {
				t.Fatalf("begin authorization: %v", err)
			}
			parsed, err := url.Parse(redirect)
			if err != nil {
				t.Fatalf("parse login redirect: %v", err)
			}
			if parsed.Path != "/signin" || len(parsed.Query()) != 1 || parsed.Query().Get("authorization_transaction") == "" {
				t.Fatalf("login redirect exposes unexpected data: %q", redirect)
			}
			if !test.wantStored || len(repository.transactions) != 1 {
				t.Fatalf("stored transactions = %d, want 1", len(repository.transactions))
			}
		})
	}
}

func TestCompleteAuthorizationRejectsExpiredTransaction(t *testing.T) {
	repository := newFakeProtocolRepository()
	repository.transactions["expired"] = &entity.AuthorizationTransaction{
		ID:          "expired",
		ClientID:    testClientID,
		RedirectURI: testRedirectURI,
		Scope:       "openid",
		ExpiresAt:   time.Now().UTC().Add(-time.Second),
	}
	service := newOIDCTestService(&fakeClientService{client: testOIDCClient()}, repository, &fakeSigner{})

	_, err := service.CompleteAuthorization(context.Background(), "expired", "user-1")
	assertProtocolErrorCode(t, err, "invalid_request")
	if _, exists := repository.transactions["expired"]; exists {
		t.Fatal("expired authorization transaction was not consumed")
	}
}

func TestCompleteAuthorizationUsesOnlyStoredTransactionBindings(t *testing.T) {
	repository := newFakeProtocolRepository()
	transaction := &entity.AuthorizationTransaction{
		ID:                  "transaction-1",
		ClientID:            testClientID,
		RedirectURI:         testRedirectURI,
		Scope:               "openid profile",
		State:               "stored-state",
		Nonce:               "stored-nonce",
		CodeChallenge:       codeChallenge(testVerifier),
		CodeChallengeMethod: "S256",
		ExpiresAt:           time.Now().UTC().Add(time.Minute),
	}
	repository.transactions[transaction.ID] = transaction
	service := newOIDCTestService(&fakeClientService{client: testOIDCClient()}, repository, &fakeSigner{})

	redirectURL, err := service.CompleteAuthorization(context.Background(), transaction.ID, "authenticated-user")
	if err != nil {
		t.Fatalf("complete authorization: %v", err)
	}
	parsed, err := url.Parse(redirectURL)
	if err != nil {
		t.Fatalf("parse callback: %v", err)
	}
	if parsed.Scheme+"://"+parsed.Host+parsed.Path != testRedirectURI || parsed.Query().Get("state") != transaction.State {
		t.Fatalf("callback does not use stored redirect/state: %q", redirectURL)
	}
	code := parsed.Query().Get("code")
	stored := repository.codes[code]
	if stored == nil || stored.UserID != "authenticated-user" || stored.ClientID != transaction.ClientID || stored.RedirectURI != transaction.RedirectURI || stored.CodeChallenge != transaction.CodeChallenge || stored.Nonce != transaction.Nonce {
		t.Fatalf("authorization code lost stored transaction bindings: %#v", stored)
	}
}

func TestValidateAuthorizationTransactionRejectsExpiredOrUnknown(t *testing.T) {
	repository := newFakeProtocolRepository()
	repository.transactions["expired"] = &entity.AuthorizationTransaction{ExpiresAt: time.Now().UTC().Add(-time.Second)}
	service := newOIDCTestService(&fakeClientService{}, repository, &fakeSigner{})

	assertProtocolErrorCode(t, service.ValidateAuthorizationTransaction(context.Background(), "expired"), "invalid_request")
	assertProtocolErrorCode(t, service.ValidateAuthorizationTransaction(context.Background(), "unknown"), "invalid_request")
}

func TestExchangeAuthorizationCodeEnforcesBindingsExpiryAndVerifier(t *testing.T) {
	tests := []struct {
		name     string
		code     *entity.AuthorizationCode
		request  *entity.TokenRequest
		wantCode string
		consumed bool
	}{
		{
			name:     "mismatched client id",
			code:     validAuthorizationCode(),
			request:  validTokenRequest(),
			wantCode: "invalid_grant",
			consumed: true,
		},
		{
			name:     "mismatched redirect uri",
			code:     validAuthorizationCode(),
			request:  validTokenRequest(),
			wantCode: "invalid_grant",
			consumed: true,
		},
		{
			name:     "invalid code verifier syntax",
			code:     validAuthorizationCode(),
			request:  validTokenRequest(),
			wantCode: "invalid_request",
		},
		{
			name:     "PKCE verification fails",
			code:     validAuthorizationCode(),
			request:  validTokenRequest(),
			wantCode: "invalid_grant",
			consumed: true,
		},
		{
			name:     "expired code",
			code:     validAuthorizationCode(),
			request:  validTokenRequest(),
			wantCode: "invalid_grant",
			consumed: true,
		},
	}

	tests[0].request.ClientID = "project-b"
	tests[1].request.RedirectURI = "https://project-a.example/other-callback"
	tests[2].request.CodeVerifier = "short"
	tests[3].request.CodeVerifier = strings.Repeat("x", minimumCodeVerifierLength)
	tests[4].code.ExpiresAt = time.Now().UTC().Add(-time.Second)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := newFakeProtocolRepository()
			repository.codes[test.request.Code] = test.code
			service := newOIDCTestService(&fakeClientService{client: testOIDCClient()}, repository, &fakeSigner{})

			_, err := service.ExchangeAuthorizationCode(context.Background(), test.request)
			assertProtocolErrorCode(t, err, test.wantCode)
			_, exists := repository.codes[test.request.Code]
			if test.consumed == exists {
				t.Fatalf("code presence after exchange = %t, want consumed=%t", exists, test.consumed)
			}
		})
	}
}

func TestAuthorizationCodeIsSingleUse(t *testing.T) {
	repository := newFakeProtocolRepository()
	repository.codes["one-time-code"] = validAuthorizationCode()
	service := newOIDCTestService(&fakeClientService{client: testOIDCClient()}, repository, &fakeSigner{})
	request := validTokenRequest()

	result, err := service.ExchangeAuthorizationCode(context.Background(), request)
	if err != nil {
		t.Fatalf("first token exchange: %v", err)
	}
	if result.AccessToken == "" || result.IDToken == "" || result.TokenType != "Bearer" {
		t.Fatalf("unexpected token response: %#v", result)
	}

	_, err = service.ExchangeAuthorizationCode(context.Background(), request)
	assertProtocolErrorCode(t, err, "invalid_grant")
}

func TestTokenExchangeSeparatesClientAndResourceAudiences(t *testing.T) {
	repository := newFakeProtocolRepository()
	repository.codes["one-time-code"] = validAuthorizationCode()
	signer := new(fakeSigner)
	service := newOIDCTestService(
		&fakeClientService{client: testOIDCClient()},
		repository,
		signer,
	)

	if _, err := service.ExchangeAuthorizationCode(context.Background(), validTokenRequest()); err != nil {
		t.Fatalf("exchange authorization code: %v", err)
	}
	if signer.accessAudience != testResourceAudience {
		t.Fatalf("access token audience = %q, want %q", signer.accessAudience, testResourceAudience)
	}
	if signer.idAudience != testClientID {
		t.Fatalf("ID token audience = %q, want %q", signer.idAudience, testClientID)
	}
}

func TestProjectBTokenExchangeUsesRegisteredResourceAudience(t *testing.T) {
	repository := newFakeProtocolRepository()
	authorizationCode := validAuthorizationCode()
	authorizationCode.ClientID = testProjectBClientID
	authorizationCode.RedirectURI = testProjectBRedirect
	repository.codes["one-time-code"] = authorizationCode
	signer := new(fakeSigner)
	client := testOIDCClient()
	client.ClientID = testProjectBClientID
	client.AccessTokenAudience = testProjectBAudience
	client.RedirectURIs = []string{testProjectBRedirect}
	service := newOIDCTestService(
		&fakeClientService{client: client},
		repository,
		signer,
	)
	request := validTokenRequest()
	request.ClientID = testProjectBClientID
	request.RedirectURI = testProjectBRedirect

	result, err := service.ExchangeAuthorizationCode(context.Background(), request)
	if err != nil {
		t.Fatalf("exchange Project B authorization code: %v", err)
	}
	if result.AccessToken == "" || result.IDToken == "" || result.TokenType != "Bearer" {
		t.Fatalf("unexpected Project B token response: %#v", result)
	}
	if signer.accessAudience != testProjectBAudience {
		t.Fatalf("access token audience = %q, want %q", signer.accessAudience, testProjectBAudience)
	}
	if signer.idAudience != testProjectBClientID {
		t.Fatalf("ID token audience = %q, want %q", signer.idAudience, testProjectBClientID)
	}
}

func TestTokenExchangeUsesOnlyCurrentClientAuthorization(t *testing.T) {
	projectAAuthorization := &entity.OIDCClientAuthorization{
		RoleIDs:     []string{"project-a-role-id"},
		Roles:       []string{"project_admin"},
		Permissions: []string{"project:read", "project:delete"},
	}
	projectBAuthorization := &entity.OIDCClientAuthorization{
		RoleIDs:     []string{},
		Roles:       []string{},
		Permissions: []string{},
	}

	tests := []struct {
		name          string
		client        *entity.OIDCClient
		code          *entity.AuthorizationCode
		request       *entity.TokenRequest
		authorization *entity.OIDCClientAuthorization
	}{
		{
			name:          "Project A receives only Project A claims",
			client:        testOIDCClient(),
			code:          validAuthorizationCode(),
			request:       validTokenRequest(),
			authorization: projectAAuthorization,
		},
		{
			name: "Project B receives no Project A claims",
			client: func() *entity.OIDCClient {
				client := testOIDCClient()
				client.ClientID = testProjectBClientID
				client.AccessTokenAudience = testProjectBAudience
				client.RedirectURIs = []string{testProjectBRedirect}
				return client
			}(),
			code: func() *entity.AuthorizationCode {
				code := validAuthorizationCode()
				code.ClientID = testProjectBClientID
				code.RedirectURI = testProjectBRedirect
				return code
			}(),
			request: func() *entity.TokenRequest {
				request := validTokenRequest()
				request.ClientID = testProjectBClientID
				request.RedirectURI = testProjectBRedirect
				return request
			}(),
			authorization: projectBAuthorization,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := newFakeProtocolRepository()
			repository.codes[test.request.Code] = test.code
			signer := new(fakeSigner)
			authorizations := &fakeAuthorizationService{authorization: test.authorization}
			service := newOIDCTestServiceWithAuthorization(
				&fakeClientService{client: test.client},
				repository,
				authorizations,
				signer,
			)

			if _, err := service.ExchangeAuthorizationCode(context.Background(), test.request); err != nil {
				t.Fatalf("exchange authorization code: %v", err)
			}
			if authorizations.clientID != test.request.ClientID {
				t.Fatalf("authorization resolved for client %q, want %q", authorizations.clientID, test.request.ClientID)
			}
			if signer.accessAuthorization != test.authorization {
				t.Fatalf("signed authorization = %#v, want %#v", signer.accessAuthorization, test.authorization)
			}
			for _, permission := range signer.accessAuthorization.Permissions {
				if strings.HasPrefix(permission, "user:") || strings.HasPrefix(permission, "role:") || strings.HasPrefix(permission, "permission:") || strings.HasPrefix(permission, "application:") || strings.HasPrefix(permission, "application_role:") || strings.HasPrefix(permission, "application_permission:") || strings.HasPrefix(permission, "application_authorization:") {
					t.Fatalf("legacy IAM permission leaked into access token: %q", permission)
				}
			}
		})
	}
}

func TestTokenSigningFailureIsPreservedAsServerError(t *testing.T) {
	signingErr := errors.New("signing key unavailable")
	repository := newFakeProtocolRepository()
	repository.codes["one-time-code"] = validAuthorizationCode()
	service := newOIDCTestService(
		&fakeClientService{client: testOIDCClient()},
		repository,
		&fakeSigner{err: signingErr},
	)

	_, err := service.ExchangeAuthorizationCode(context.Background(), validTokenRequest())
	assertProtocolErrorCode(t, err, "server_error")
	if !errors.Is(err, signingErr) {
		t.Fatalf("signing cause was not preserved: %v", err)
	}
}

func TestDiscoveryAdvertisesOnlyImplementedPhaseACapabilities(t *testing.T) {
	document := newOIDCTestService(
		&fakeClientService{},
		newFakeProtocolRepository(),
		&fakeSigner{},
	).Discovery()

	if document.Issuer != "https://iam.example" || document.AuthorizationEndpoint != "https://iam.example/authorize" || document.EndSessionEndpoint != "https://iam.example/oidc/logout" {
		t.Fatalf("unexpected discovery issuer/endpoints: %#v", document)
	}
	assertStringSlice(t, document.ResponseTypesSupported, []string{"code"})
	assertStringSlice(t, document.GrantTypesSupported, []string{"authorization_code"})
	assertStringSlice(t, document.CodeChallengeMethodsSupported, []string{"S256"})
	assertStringSlice(t, document.IDTokenSigningAlgValuesSupported, []string{"RS256"})
	assertStringSlice(t, document.ScopesSupported, []string{"openid"})
}

func TestEndSessionRequiresTrustedClientAndExactRegisteredRedirect(t *testing.T) {
	registeredURI := "https://project-a.example/auth/signed-out"
	client := testOIDCClient()
	client.PostLogoutRedirectURIs = []string{registeredURI, "https://project-a.example/signed-out/*"}
	tests := []struct {
		name        string
		hintClaims  *entity.OIDCIDTokenClaims
		hintErr     error
		client      *entity.OIDCClient
		redirectURI string
		wantCode    string
	}{
		{
			name:        "registered redirect is accepted",
			hintClaims:  idTokenHintClaims(testClientID),
			client:      client,
			redirectURI: registeredURI,
		},
		{
			name:        "unregistered redirect is rejected",
			hintClaims:  idTokenHintClaims(testClientID),
			client:      client,
			redirectURI: "https://attacker.example/signed-out",
			wantCode:    "invalid_request",
		},
		{
			name:        "registered prefix is not expanded",
			hintClaims:  idTokenHintClaims(testClientID),
			client:      client,
			redirectURI: registeredURI + "/extra",
			wantCode:    "invalid_request",
		},
		{
			name:        "registered wildcard is not expanded",
			hintClaims:  idTokenHintClaims(testClientID),
			client:      client,
			redirectURI: "https://project-a.example/signed-out/complete",
			wantCode:    "invalid_request",
		},
		{
			name:        "invalid hint is rejected",
			hintErr:     errors.New("tampered token"),
			client:      client,
			redirectURI: registeredURI,
			wantCode:    "invalid_request",
		},
		{
			name:        "another client cannot use project A redirect",
			hintClaims:  idTokenHintClaims(testProjectBClientID),
			client:      projectBTestOIDCClient(),
			redirectURI: registeredURI,
			wantCode:    "invalid_request",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := newOIDCTestService(
				&fakeClientService{client: test.client},
				newFakeProtocolRepository(),
				&fakeSigner{hintClaims: test.hintClaims, verifyErr: test.hintErr},
			)
			result, err := service.EndSession(context.Background(), "id-token-hint", test.redirectURI)
			if test.wantCode != "" {
				assertProtocolErrorCode(t, err, test.wantCode)
				if result != nil {
					t.Fatalf("rejected end-session request returned result %#v", result)
				}
				return
			}
			if err != nil || result == nil || result.PostLogoutRedirectURI != registeredURI || result.Subject != "user-1" {
				t.Fatalf("end session = %#v, %v; want registered redirect and subject", result, err)
			}
		})
	}
}

func validAuthorizationRequest() *entity.AuthorizationRequest {
	return &entity.AuthorizationRequest{
		ResponseType:        "code",
		ClientID:            testClientID,
		RedirectURI:         testRedirectURI,
		Scope:               "openid profile",
		State:               "client-state",
		Nonce:               "client-nonce",
		CodeChallenge:       codeChallenge(testVerifier),
		CodeChallengeMethod: "S256",
	}
}

func validAuthorizationCode() *entity.AuthorizationCode {
	return &entity.AuthorizationCode{
		UserID:        "user-1",
		ClientID:      testClientID,
		RedirectURI:   testRedirectURI,
		Scope:         "openid profile",
		Nonce:         "client-nonce",
		CodeChallenge: codeChallenge(testVerifier),
		ExpiresAt:     time.Now().UTC().Add(time.Minute),
	}
}

func validTokenRequest() *entity.TokenRequest {
	return &entity.TokenRequest{
		GrantType:    "authorization_code",
		Code:         "one-time-code",
		ClientID:     testClientID,
		RedirectURI:  testRedirectURI,
		CodeVerifier: testVerifier,
	}
}

func codeChallenge(verifier string) string {
	digest := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(digest[:])
}

func testOIDCClient() *entity.OIDCClient {
	return &entity.OIDCClient{
		ClientID:            testClientID,
		AccessTokenAudience: testResourceAudience,
		IsActive:            true,
		RedirectURIs:        []string{testRedirectURI},
		AllowedScopes:       []string{"openid", "profile"},
	}
}

func disabledTestOIDCClient() *entity.OIDCClient {
	client := testOIDCClient()
	client.IsActive = false
	return client
}

func clientWithRedirect(redirectURI string) *entity.OIDCClient {
	client := testOIDCClient()
	client.RedirectURIs = []string{redirectURI}
	return client
}

func newOIDCTestService(clients ClientService, repository Repository, signer Signer) Service {
	return newOIDCTestServiceWithAuthorization(
		clients,
		repository,
		&fakeAuthorizationService{authorization: &entity.OIDCClientAuthorization{}},
		signer,
	)
}

func newOIDCTestServiceWithAuthorization(
	clients ClientService,
	repository Repository,
	authorization AuthorizationService,
	signer Signer,
) Service {
	return NewService(
		testOIDCConfig(),
		zaplog.Wrap(nil),
		clients,
		repository,
		authorization,
		signer,
	)
}

func testOIDCConfig() *config.OIDC {
	return &config.OIDC{
		Issuer:                       "https://iam.example/",
		AuthorizationEndpointPath:    "/authorize",
		TokenEndpointPath:            "/token",
		EndSessionEndpointPath:       "/oidc/logout",
		JWKSPath:                     "/jwks.json",
		IAMFrontendLoginURL:          "https://iam-ui.example/signin",
		AuthorizationTransactionTTL:  300,
		AuthorizationCodeTTL:         60,
		AccessTokenTTL:               900,
		BrowserSessionTTL:            28800,
		BrowserSessionCookieName:     "iam_browser_session",
		BrowserSessionCookieSecure:   true,
		BrowserSessionCookieSameSite: "Lax",
	}
}

func assertProtocolErrorCode(t *testing.T, err error, want string) {
	t.Helper()
	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) {
		t.Fatalf("error = %T %v, want ProtocolError %q", err, err, want)
	}
	if protocolErr.Code != want {
		t.Fatalf("protocol error = %q, want %q", protocolErr.Code, want)
	}
}

func assertStringSlice(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("values = %v, want %v", got, want)
	}
}

type fakeClientService struct {
	client *entity.OIDCClient
	err    error
}

func (s *fakeClientService) FindEnabledByClientID(context.Context, string) (*entity.OIDCClient, error) {
	return s.client, s.err
}

type fakeProtocolRepository struct {
	transactions map[string]*entity.AuthorizationTransaction
	codes        map[string]*entity.AuthorizationCode
}

func newFakeProtocolRepository() *fakeProtocolRepository {
	return &fakeProtocolRepository{
		transactions: make(map[string]*entity.AuthorizationTransaction),
		codes:        make(map[string]*entity.AuthorizationCode),
	}
}

func (r *fakeProtocolRepository) StoreAuthorizationTransaction(_ context.Context, transaction *entity.AuthorizationTransaction, _ time.Duration) error {
	r.transactions[transaction.ID] = transaction
	return nil
}

func (r *fakeProtocolRepository) ConsumeAuthorizationTransaction(_ context.Context, transactionID string) (*entity.AuthorizationTransaction, error) {
	transaction, exists := r.transactions[transactionID]
	if !exists {
		return nil, ErrProtocolArtifactNotFound
	}
	delete(r.transactions, transactionID)
	return transaction, nil
}

func (r *fakeProtocolRepository) FindAuthorizationTransaction(_ context.Context, transactionID string) (*entity.AuthorizationTransaction, error) {
	transaction, exists := r.transactions[transactionID]
	if !exists {
		return nil, ErrProtocolArtifactNotFound
	}
	return transaction, nil
}

func (r *fakeProtocolRepository) StoreAuthorizationCode(_ context.Context, code string, authorizationCode *entity.AuthorizationCode, _ time.Duration) error {
	r.codes[code] = authorizationCode
	return nil
}

func (r *fakeProtocolRepository) ConsumeAuthorizationCode(_ context.Context, code string) (*entity.AuthorizationCode, error) {
	authorizationCode, exists := r.codes[code]
	if !exists {
		return nil, ErrProtocolArtifactNotFound
	}
	delete(r.codes, code)
	return authorizationCode, nil
}

type fakeSigner struct {
	err                 error
	verifyErr           error
	hintClaims          *entity.OIDCIDTokenClaims
	accessAudience      string
	accessAuthorization *entity.OIDCClientAuthorization
	idAudience          string
}

func (s *fakeSigner) VerifyIDTokenHint(string) (*entity.OIDCIDTokenClaims, error) {
	return s.hintClaims, s.verifyErr
}

func (s *fakeSigner) SignAccessToken(_ string, authorization *entity.OIDCClientAuthorization, audience string) (string, error) {
	s.accessAudience = audience
	s.accessAuthorization = authorization
	if s.err != nil {
		return "", s.err
	}
	return "access-token", nil
}

func (s *fakeSigner) SignIDToken(_ string, audience, _ string) (string, error) {
	s.idAudience = audience
	if s.err != nil {
		return "", s.err
	}
	return "id-token", nil
}

func (s *fakeSigner) JWKS() (*JSONWebKeySet, error) {
	return &JSONWebKeySet{}, s.err
}

func idTokenHintClaims(clientID string) *entity.OIDCIDTokenClaims {
	return &entity.OIDCIDTokenClaims{RegisteredClaims: jwt.RegisteredClaims{Subject: "user-1", Audience: jwt.ClaimStrings{clientID}}}
}

func projectBTestOIDCClient() *entity.OIDCClient {
	return &entity.OIDCClient{
		ClientID:               testProjectBClientID,
		IsActive:               true,
		PostLogoutRedirectURIs: []string{"http://localhost:5175/auth/signed-out"},
	}
}

type fakeAuthorizationService struct {
	authorization *entity.OIDCClientAuthorization
	err           error
	clientID      string
}

func (s *fakeAuthorizationService) Resolve(_ context.Context, _, clientID string) (*entity.OIDCClientAuthorization, error) {
	s.clientID = clientID
	return s.authorization, s.err
}

func TestProtocolErrorKeepsTechnicalCausesPrivate(t *testing.T) {
	for _, kind := range []string{"SQL constraint", "Redis connection", "JWT parse", "signing key", "password verification", "authorization"} {
		cause := errors.New("PRIVATE " + kind)
		err := protocolError("server_error", "request could not be processed", cause)
		if !errors.Is(err, cause) {
			t.Fatal("protocol cause lost")
		}
		public, marshalErr := json.Marshal(err)
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		if strings.Contains(string(public), "PRIVATE") || strings.Contains(string(public), kind) {
			t.Fatalf("cause exposed: %s", public)
		}
	}
}
