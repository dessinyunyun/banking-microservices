package model

import gormmodel "github.com/dessinyunyun/go-common/gormx/model"

type OIDCClient struct {
	gormmodel.Fields
	ClientID               string
	AccessTokenAudience    string
	Name                   string
	IsActive               bool
	RedirectURIs           []OIDCClientRedirectURI
	PostLogoutRedirectURIs []OIDCClientPostLogoutRedirectURI
	AllowedScopes          []OIDCClientScope
}

type OIDCClientRedirectURI struct {
	gormmodel.Fields
	OIDCClientID string
	URI          string
}

type OIDCClientPostLogoutRedirectURI struct {
	gormmodel.Fields
	OIDCClientID string
	URI          string
}

type OIDCClientScope struct {
	gormmodel.Fields
	OIDCClientID string
	Scope        string
}
