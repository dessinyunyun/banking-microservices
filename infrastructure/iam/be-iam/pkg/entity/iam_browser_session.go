package entity

import "time"

type IAMBrowserSession struct {
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AuthorizationLoginInput struct {
	Identifier               string `json:"identifier" validate:"required"`
	Password                 string `json:"password" validate:"required"`
	AuthorizationTransaction string `json:"authorization_transaction" validate:"required"`
	IPAddress                string `json:"-"`
	UserAgent                string `json:"-"`
}

type AuthorizationLoginResult struct {
	RedirectURL string
	SessionID   string
	ExpiresAt   time.Time
}
