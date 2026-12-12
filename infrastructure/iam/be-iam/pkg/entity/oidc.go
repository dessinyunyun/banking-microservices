package entity

import (
	"slices"
	"time"

	"github.com/dessinyunyun/iam/pkg/model"
	"github.com/golang-jwt/jwt/v5"
)

type OIDCClient struct {
	MetaFields
	ClientID               string
	AccessTokenAudience    string
	Name                   string
	IsActive               bool
	RedirectURIs           []string
	PostLogoutRedirectURIs []string
	AllowedScopes          []string
}

func OIDCClientFromModel(record *model.OIDCClient) *OIDCClient {
	if record == nil {
		return nil
	}

	client := &OIDCClient{
		MetaFields:          MetaFieldsFromModel(record.Fields),
		ClientID:            record.ClientID,
		AccessTokenAudience: record.AccessTokenAudience,
		Name:                record.Name,
		IsActive:            record.IsActive,
	}
	for _, redirectURI := range record.RedirectURIs {
		client.RedirectURIs = append(client.RedirectURIs, redirectURI.URI)
	}
	for _, redirectURI := range record.PostLogoutRedirectURIs {
		client.PostLogoutRedirectURIs = append(client.PostLogoutRedirectURIs, redirectURI.URI)
	}
	for _, scope := range record.AllowedScopes {
		client.AllowedScopes = append(client.AllowedScopes, scope.Scope)
	}
	return client
}

func (c *OIDCClient) AllowsRedirectURI(redirectURI string) bool {
	return c != nil && slices.Contains(c.RedirectURIs, redirectURI)
}

func (c *OIDCClient) AllowsPostLogoutRedirectURI(redirectURI string) bool {
	return c != nil && slices.Contains(c.PostLogoutRedirectURIs, redirectURI)
}

func (c *OIDCClient) AllowsScopes(scopes []string) bool {
	if c == nil {
		return false
	}
	for _, scope := range scopes {
		if !slices.Contains(c.AllowedScopes, scope) {
			return false
		}
	}
	return true
}

type AuthorizationRequest struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	Scope               string
	State               string
	Nonce               string
	CodeChallenge       string
	CodeChallengeMethod string
}

type AuthorizationTransaction struct {
	ID                  string    `json:"id"`
	ClientID            string    `json:"client_id"`
	RedirectURI         string    `json:"redirect_uri"`
	Scope               string    `json:"scope"`
	State               string    `json:"state"`
	Nonce               string    `json:"nonce,omitempty"`
	CodeChallenge       string    `json:"code_challenge"`
	CodeChallengeMethod string    `json:"code_challenge_method"`
	CreatedAt           time.Time `json:"created_at"`
	ExpiresAt           time.Time `json:"expires_at"`
}

type AuthorizationCode struct {
	UserID        string    `json:"user_id"`
	ClientID      string    `json:"client_id"`
	RedirectURI   string    `json:"redirect_uri"`
	Scope         string    `json:"scope"`
	Nonce         string    `json:"nonce,omitempty"`
	CodeChallenge string    `json:"code_challenge"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type TokenRequest struct {
	GrantType    string
	Code         string
	ClientID     string
	RedirectURI  string
	CodeVerifier string
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
}

type OIDCClientAuthorization struct {
	RoleIDs     []string
	Roles       []string
	Permissions []string
}

type OIDCAccessTokenClaims struct {
	UserID      string   `json:"user_id"`
	RoleIDs     []string `json:"role_ids,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	TokenUse    string   `json:"token_use"`
	jwt.RegisteredClaims
}

type OIDCIDTokenClaims struct {
	Nonce    string `json:"nonce,omitempty"`
	TokenUse string `json:"token_use"`
	jwt.RegisteredClaims
}
