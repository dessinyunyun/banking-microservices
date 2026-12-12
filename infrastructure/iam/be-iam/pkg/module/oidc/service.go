package oidc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/dessinyunyun/go-common/gormx/dberror"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
)

const (
	responseTypeCode           = "code"
	grantTypeAuthorizationCode = "authorization_code"
	codeChallengeMethodS256    = "S256"
	openidScope                = "openid"
	minimumCodeVerifierLength  = 43
	maximumCodeVerifierLength  = 128
)

var codeVerifierPattern = regexp.MustCompile(`^[A-Za-z0-9\-._~]+$`)

type ClientService interface {
	FindEnabledByClientID(ctx context.Context, clientID string) (*entity.OIDCClient, error)
}

type AuthorizationService interface {
	Resolve(ctx context.Context, userID, clientID string) (*entity.OIDCClientAuthorization, error)
}

type Service interface {
	Discovery() DiscoveryDocument
	JWKS() (*JSONWebKeySet, error)
	EndSession(ctx context.Context, idTokenHint, postLogoutRedirectURI string) (*EndSessionResult, error)
	BeginAuthorization(ctx context.Context, request *entity.AuthorizationRequest) (string, error)
	StartAuthorization(ctx context.Context, request *entity.AuthorizationRequest) (*AuthorizationStart, error)
	ValidateAuthorizationTransaction(ctx context.Context, transactionID string) error
	CompleteAuthorization(ctx context.Context, transactionID, userID string) (string, error)
	ExchangeAuthorizationCode(ctx context.Context, request *entity.TokenRequest) (*entity.TokenResponse, error)
}

type AuthorizationStart struct {
	TransactionID string
	LoginURL      string
}

type EndSessionResult struct {
	Subject               string
	PostLogoutRedirectURI string
}

type DiscoveryDocument struct {
	Issuer                           string   `json:"issuer"`
	AuthorizationEndpoint            string   `json:"authorization_endpoint"`
	TokenEndpoint                    string   `json:"token_endpoint"`
	EndSessionEndpoint               string   `json:"end_session_endpoint"`
	JWKSURI                          string   `json:"jwks_uri"`
	ResponseTypesSupported           []string `json:"response_types_supported"`
	GrantTypesSupported              []string `json:"grant_types_supported"`
	CodeChallengeMethodsSupported    []string `json:"code_challenge_methods_supported"`
	SubjectTypesSupported            []string `json:"subject_types_supported"`
	IDTokenSigningAlgValuesSupported []string `json:"id_token_signing_alg_values_supported"`
	ScopesSupported                  []string `json:"scopes_supported"`
}

type service struct {
	config             *config.OIDC
	logger             log.Logger
	clients            ClientService
	protocolRepository Repository
	authorization      AuthorizationService
	signer             Signer
	now                func() time.Time
}

func NewService(
	configuration *config.OIDC,
	logger log.Logger,
	clients ClientService,
	protocolRepository Repository,
	authorization AuthorizationService,
	signer Signer,
) Service {
	return &service{
		config:             configuration,
		logger:             logger,
		clients:            clients,
		protocolRepository: protocolRepository,
		authorization:      authorization,
		signer:             signer,
		now:                func() time.Time { return time.Now().UTC() },
	}
}

func (s *service) Discovery() DiscoveryDocument {
	issuer := normalizedIssuer(s.config.Issuer)
	return DiscoveryDocument{
		Issuer:                           issuer,
		AuthorizationEndpoint:            issuer + s.config.AuthorizationEndpointPath,
		TokenEndpoint:                    issuer + s.config.TokenEndpointPath,
		EndSessionEndpoint:               issuer + s.config.EndSessionEndpointPath,
		JWKSURI:                          issuer + s.config.JWKSPath,
		ResponseTypesSupported:           []string{responseTypeCode},
		GrantTypesSupported:              []string{grantTypeAuthorizationCode},
		CodeChallengeMethodsSupported:    []string{codeChallengeMethodS256},
		SubjectTypesSupported:            []string{"public"},
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
		ScopesSupported:                  []string{openidScope},
	}
}

func (s *service) EndSession(ctx context.Context, idTokenHint, postLogoutRedirectURI string) (*EndSessionResult, error) {
	if idTokenHint == "" || postLogoutRedirectURI == "" {
		return nil, protocolError("invalid_request", "id_token_hint and post_logout_redirect_uri are required", nil)
	}
	claims, err := s.signer.VerifyIDTokenHint(idTokenHint)
	if err != nil {
		return nil, protocolError("invalid_request", "id_token_hint is invalid", err)
	}
	if claims == nil || len(claims.Audience) != 1 || claims.Audience[0] == "" {
		return nil, protocolError("invalid_request", "id_token_hint is invalid", nil)
	}
	clientID := claims.Audience[0]
	client, err := s.clients.FindEnabledByClientID(ctx, clientID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, protocolError("invalid_request", "id_token_hint client is unknown or disabled", err)
		}
		s.logger.LogError(ctx, err, "failed to load OIDC client for end session")
		return nil, protocolError("server_error", "end-session request could not be processed", err)
	}
	if client == nil || !client.IsActive || client.ClientID != clientID {
		return nil, protocolError("invalid_request", "id_token_hint client is unknown or disabled", nil)
	}
	if !validRedirectURI(postLogoutRedirectURI) || !client.AllowsPostLogoutRedirectURI(postLogoutRedirectURI) {
		return nil, protocolError("invalid_request", "post_logout_redirect_uri is not registered for the client", nil)
	}
	return &EndSessionResult{Subject: claims.Subject, PostLogoutRedirectURI: postLogoutRedirectURI}, nil
}

func (s *service) JWKS() (*JSONWebKeySet, error) {
	return s.signer.JWKS()
}

func (s *service) BeginAuthorization(ctx context.Context, request *entity.AuthorizationRequest) (string, error) {
	start, err := s.StartAuthorization(ctx, request)
	if err != nil {
		return "", err
	}
	return start.LoginURL, nil
}

func (s *service) StartAuthorization(ctx context.Context, request *entity.AuthorizationRequest) (*AuthorizationStart, error) {
	transaction, loginURL, err := s.beginAuthorization(ctx, request)
	if err != nil {
		return nil, err
	}
	return &AuthorizationStart{TransactionID: transaction.ID, LoginURL: loginURL}, nil
}

func (s *service) beginAuthorization(ctx context.Context, request *entity.AuthorizationRequest) (*entity.AuthorizationTransaction, string, error) {
	if request == nil || request.ClientID == "" {
		return nil, "", protocolError("invalid_request", "client_id is required", nil)
	}
	client, err := s.clients.FindEnabledByClientID(ctx, request.ClientID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, "", protocolError("unauthorized_client", "client is unknown or disabled", err)
		}
		s.logger.LogError(ctx, err, "failed to load OIDC client")
		return nil, "", protocolError("server_error", "authorization request could not be processed", err)
	}
	if client == nil || !client.IsActive {
		return nil, "", protocolError("unauthorized_client", "client is unknown or disabled", nil)
	}
	if request.RedirectURI == "" || !client.AllowsRedirectURI(request.RedirectURI) {
		return nil, "", protocolError("invalid_request", "redirect_uri is not registered for the client", nil)
	}
	if !validRedirectURI(request.RedirectURI) {
		return nil, "", protocolError("invalid_request", "redirect_uri is malformed", nil)
	}
	if err := validateAuthorizationRequest(request, client); err != nil {
		protocolErr := err.(*ProtocolError)
		protocolErr.RedirectURI = request.RedirectURI
		protocolErr.State = request.State
		return nil, "", protocolErr
	}

	now := s.now()
	transactionID, err := randomOpaqueValue()
	if err != nil {
		return nil, "", redirectableProtocolError("server_error", "authorization transaction could not be created", request.RedirectURI, request.State, err)
	}
	transaction := &entity.AuthorizationTransaction{
		ID:                  transactionID,
		ClientID:            request.ClientID,
		RedirectURI:         request.RedirectURI,
		Scope:               normalizeScope(request.Scope),
		State:               request.State,
		Nonce:               request.Nonce,
		CodeChallenge:       request.CodeChallenge,
		CodeChallengeMethod: request.CodeChallengeMethod,
		CreatedAt:           now,
		ExpiresAt:           now.Add(time.Duration(s.config.AuthorizationTransactionTTL) * time.Second),
	}
	if err := s.protocolRepository.StoreAuthorizationTransaction(ctx, transaction, time.Duration(s.config.AuthorizationTransactionTTL)*time.Second); err != nil {
		s.logger.LogError(ctx, err, "failed to store OIDC authorization transaction")
		return nil, "", redirectableProtocolError("server_error", "authorization transaction could not be created", request.RedirectURI, request.State, err)
	}
	loginURL, err := loginRedirectURL(s.config.IAMFrontendLoginURL, transactionID)
	if err != nil {
		return nil, "", err
	}
	return transaction, loginURL, nil
}

func (s *service) ValidateAuthorizationTransaction(ctx context.Context, transactionID string) error {
	if transactionID == "" {
		return protocolError("invalid_request", "authorization transaction is required", nil)
	}
	transaction, err := s.protocolRepository.FindAuthorizationTransaction(ctx, transactionID)
	if err != nil {
		if errors.Is(err, ErrProtocolArtifactNotFound) {
			return protocolError("invalid_request", "authorization transaction is invalid or expired", err)
		}
		s.logger.LogError(ctx, err, "failed to validate OIDC authorization transaction")
		return protocolError("server_error", "authorization transaction could not be validated", err)
	}
	if transaction == nil || !transaction.ExpiresAt.After(s.now()) {
		return protocolError("invalid_request", "authorization transaction is invalid or expired", nil)
	}
	return nil
}

func (s *service) CompleteAuthorization(ctx context.Context, transactionID, userID string) (string, error) {
	if transactionID == "" || userID == "" {
		return "", protocolError("invalid_request", "authorization transaction and authenticated user are required", nil)
	}
	transaction, err := s.protocolRepository.ConsumeAuthorizationTransaction(ctx, transactionID)
	if err != nil {
		if errors.Is(err, ErrProtocolArtifactNotFound) {
			return "", protocolError("invalid_request", "authorization transaction is invalid or expired", err)
		}
		s.logger.LogError(ctx, err, "failed to consume OIDC authorization transaction")
		return "", protocolError("server_error", "authorization transaction could not be completed", err)
	}
	if !transaction.ExpiresAt.After(s.now()) {
		return "", protocolError("invalid_request", "authorization transaction is invalid or expired", nil)
	}
	client, err := s.clients.FindEnabledByClientID(ctx, transaction.ClientID)
	if err != nil || client == nil || !client.IsActive || !client.AllowsRedirectURI(transaction.RedirectURI) || !client.AllowsScopes(strings.Fields(transaction.Scope)) {
		if err != nil && !dberror.IsNotFound(err) {
			s.logger.LogError(ctx, err, "failed to revalidate OIDC client")
		}
		return "", protocolError("unauthorized_client", "client is no longer authorized", err)
	}

	code, err := randomOpaqueValue()
	if err != nil {
		return "", protocolError("server_error", "authorization code could not be created", err)
	}
	expiresAt := s.now().Add(time.Duration(s.config.AuthorizationCodeTTL) * time.Second)
	authorizationCode := &entity.AuthorizationCode{
		UserID:        userID,
		ClientID:      transaction.ClientID,
		RedirectURI:   transaction.RedirectURI,
		Scope:         transaction.Scope,
		Nonce:         transaction.Nonce,
		CodeChallenge: transaction.CodeChallenge,
		ExpiresAt:     expiresAt,
	}
	if err := s.protocolRepository.StoreAuthorizationCode(ctx, code, authorizationCode, time.Duration(s.config.AuthorizationCodeTTL)*time.Second); err != nil {
		s.logger.LogError(ctx, err, "failed to store OIDC authorization code")
		return "", protocolError("server_error", "authorization code could not be created", err)
	}
	return authorizationCallbackURL(transaction.RedirectURI, code, transaction.State)
}

func (s *service) ExchangeAuthorizationCode(ctx context.Context, request *entity.TokenRequest) (*entity.TokenResponse, error) {
	if request == nil {
		return nil, protocolError("invalid_request", "token request is required", nil)
	}
	if request.GrantType != grantTypeAuthorizationCode {
		return nil, protocolError("unsupported_grant_type", "only authorization_code is supported", nil)
	}
	if request.Code == "" || request.ClientID == "" || request.RedirectURI == "" || request.CodeVerifier == "" {
		return nil, protocolError("invalid_request", "code, client_id, redirect_uri, and code_verifier are required", nil)
	}
	if !validCodeVerifier(request.CodeVerifier) {
		return nil, protocolError("invalid_request", "code_verifier is malformed", nil)
	}
	authorizationCode, err := s.protocolRepository.ConsumeAuthorizationCode(ctx, request.Code)
	if err != nil {
		if errors.Is(err, ErrProtocolArtifactNotFound) {
			return nil, protocolError("invalid_grant", "authorization code is invalid, expired, or already used", err)
		}
		s.logger.LogError(ctx, err, "failed to consume OIDC authorization code")
		return nil, protocolError("server_error", "token request could not be processed", err)
	}
	if !authorizationCode.ExpiresAt.After(s.now()) || authorizationCode.ClientID != request.ClientID || authorizationCode.RedirectURI != request.RedirectURI {
		return nil, protocolError("invalid_grant", "authorization code binding is invalid", nil)
	}
	client, err := s.clients.FindEnabledByClientID(ctx, request.ClientID)
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, protocolError("invalid_client", "client is unknown or disabled", err)
		}
		s.logger.LogError(ctx, err, "failed to load OIDC client for token exchange")
		return nil, protocolError("server_error", "token request could not be processed", err)
	}
	if client == nil || !client.IsActive || !client.AllowsRedirectURI(request.RedirectURI) {
		return nil, protocolError("invalid_grant", "authorization code binding is invalid", nil)
	}
	if strings.TrimSpace(client.AccessTokenAudience) == "" {
		return nil, protocolError("server_error", "client resource audience is not configured", nil)
	}
	if !verifyCodeChallenge(request.CodeVerifier, authorizationCode.CodeChallenge) {
		return nil, protocolError("invalid_grant", "PKCE verification failed", nil)
	}

	authorization, err := s.authorization.Resolve(ctx, authorizationCode.UserID, authorizationCode.ClientID)
	if err != nil {
		s.logger.LogError(ctx, err, "failed to load client-scoped authorization for OIDC token")
		return nil, protocolError("server_error", "token request could not be processed", err)
	}
	if authorization == nil {
		authorization = &entity.OIDCClientAuthorization{}
	}
	accessToken, err := s.signer.SignAccessToken(
		authorizationCode.UserID,
		authorization,
		client.AccessTokenAudience,
	)
	if err != nil {
		s.logger.LogError(ctx, err, "failed to sign OIDC access token")
		return nil, protocolError("server_error", "token request could not be processed", err)
	}
	idToken, err := s.signer.SignIDToken(authorizationCode.UserID, authorizationCode.ClientID, authorizationCode.Nonce)
	if err != nil {
		s.logger.LogError(ctx, err, "failed to sign OIDC ID token")
		return nil, protocolError("server_error", "token request could not be processed", err)
	}
	return &entity.TokenResponse{
		AccessToken: accessToken,
		IDToken:     idToken,
		TokenType:   "Bearer",
		ExpiresIn:   s.config.AccessTokenTTL,
		Scope:       authorizationCode.Scope,
	}, nil
}

func validateAuthorizationRequest(request *entity.AuthorizationRequest, client *entity.OIDCClient) error {
	if request.ResponseType != responseTypeCode {
		return protocolError("unsupported_response_type", "only response_type=code is supported", nil)
	}
	if request.State == "" {
		return protocolError("invalid_request", "state is required", nil)
	}
	scopes := strings.Fields(request.Scope)
	if len(scopes) == 0 || !contains(scopes, openidScope) {
		return protocolError("invalid_scope", "scope must include openid", nil)
	}
	if !client.AllowsScopes(scopes) {
		return protocolError("invalid_scope", "one or more requested scopes are not allowed", nil)
	}
	if request.CodeChallengeMethod != codeChallengeMethodS256 {
		return protocolError("invalid_request", "code_challenge_method must be S256", nil)
	}
	decodedChallenge, err := base64.RawURLEncoding.DecodeString(request.CodeChallenge)
	if err != nil || len(decodedChallenge) != sha256.Size {
		return protocolError("invalid_request", "code_challenge must be a SHA-256 base64url value", err)
	}
	return nil
}

func normalizeScope(scope string) string {
	seen := make(map[string]struct{})
	unique := make([]string, 0)
	for _, item := range strings.Fields(scope) {
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		unique = append(unique, item)
	}
	return strings.Join(unique, " ")
}

func validCodeVerifier(verifier string) bool {
	return len(verifier) >= minimumCodeVerifierLength && len(verifier) <= maximumCodeVerifierLength && codeVerifierPattern.MatchString(verifier)
}

func verifyCodeChallenge(verifier, challenge string) bool {
	digest := sha256.Sum256([]byte(verifier))
	expected := base64.RawURLEncoding.EncodeToString(digest[:])
	return subtle.ConstantTimeCompare([]byte(expected), []byte(challenge)) == 1
}

func randomOpaqueValue() (string, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate secure random value: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}

func loginRedirectURL(loginURL, transactionID string) (string, error) {
	parsed, err := url.Parse(loginURL)
	if err != nil {
		return "", fmt.Errorf("parse IAM frontend login URL: %w", err)
	}
	parsed.RawQuery = url.Values{"authorization_transaction": []string{transactionID}}.Encode()
	parsed.Fragment = ""
	return parsed.String(), nil
}

func authorizationCallbackURL(redirectURI, code, state string) (string, error) {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return "", fmt.Errorf("parse registered redirect URI: %w", err)
	}
	query := parsed.Query()
	query.Set("code", code)
	query.Set("state", state)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func validRedirectURI(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Fragment != "" || parsed.User != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
