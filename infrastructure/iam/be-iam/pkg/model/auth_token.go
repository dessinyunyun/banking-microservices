package model

import (
	"time"

	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
)

type RefreshToken struct {
	gormmodel.Fields
	UserID    string
	TokenHash string
	ExpiredAt time.Time
	IsRevoked bool
	UserAgent string
	IPAddress string
}
