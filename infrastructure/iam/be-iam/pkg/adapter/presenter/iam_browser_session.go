package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type AuthorizationLoginResp struct {
	RedirectURL string `json:"redirect_url"`
}

func NewAuthorizationLoginResp(result *entity.AuthorizationLoginResult) *AuthorizationLoginResp {
	if result == nil {
		return nil
	}
	return &AuthorizationLoginResp{RedirectURL: result.RedirectURL}
}
