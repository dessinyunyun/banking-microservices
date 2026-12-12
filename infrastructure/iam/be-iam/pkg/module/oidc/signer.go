package oidc

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"sync"
	"time"

	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JSONWebKey struct {
	KeyType  string `json:"kty"`
	Use      string `json:"use"`
	Alg      string `json:"alg"`
	KeyID    string `json:"kid"`
	Modulus  string `json:"n"`
	Exponent string `json:"e"`
}

type JSONWebKeySet struct {
	Keys []JSONWebKey `json:"keys"`
}

type Signer interface {
	SignAccessToken(userID string, authorization *entity.OIDCClientAuthorization, audience string) (string, error)
	SignIDToken(userID, clientID, nonce string) (string, error)
	VerifyIDTokenHint(rawToken string) (*entity.OIDCIDTokenClaims, error)
	JWKS() (*JSONWebKeySet, error)
}

type rsaSigner struct {
	config     *config.OIDC
	once       sync.Once
	privateKey *rsa.PrivateKey
	loadErr    error
}

func NewSigner(configuration *config.OIDC) Signer {
	return &rsaSigner{config: configuration}
}

func (s *rsaSigner) SignAccessToken(userID string, authorization *entity.OIDCClientAuthorization, audience string) (string, error) {
	key, err := s.signingKey()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if authorization == nil {
		authorization = &entity.OIDCClientAuthorization{}
	}
	claims := entity.OIDCAccessTokenClaims{
		UserID:      userID,
		RoleIDs:     append([]string(nil), authorization.RoleIDs...),
		Roles:       append([]string(nil), authorization.Roles...),
		Permissions: append([]string(nil), authorization.Permissions...),
		TokenUse:    "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    normalizedIssuer(s.config.Issuer),
			Subject:   userID,
			Audience:  jwt.ClaimStrings{audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.config.AccessTokenTTL) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.NewString(),
		},
	}
	return s.sign(key, claims)
}

func (s *rsaSigner) SignIDToken(userID, clientID, nonce string) (string, error) {
	key, err := s.signingKey()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	claims := entity.OIDCIDTokenClaims{
		Nonce:    nonce,
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    normalizedIssuer(s.config.Issuer),
			Subject:   userID,
			Audience:  jwt.ClaimStrings{clientID},
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.config.AccessTokenTTL) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return s.sign(key, claims)
}

func (s *rsaSigner) VerifyIDTokenHint(rawToken string) (*entity.OIDCIDTokenClaims, error) {
	key, err := s.signingKey()
	if err != nil {
		return nil, err
	}
	claims := new(entity.OIDCIDTokenClaims)
	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodRS256 {
				return nil, fmt.Errorf("unexpected ID token signing method %q", token.Method.Alg())
			}
			keyID, ok := token.Header["kid"].(string)
			if !ok || keyID != s.config.SigningKeyID {
				return nil, errors.New("ID token signing key is not trusted")
			}
			return &key.PublicKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(normalizedIssuer(s.config.Issuer)),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return nil, fmt.Errorf("validate ID token hint: %w", err)
	}
	if token == nil || !token.Valid {
		return nil, errors.New("validate ID token hint: token is invalid")
	}
	if claims.TokenUse != "id" || claims.Subject == "" || claims.IssuedAt == nil || len(claims.Audience) != 1 || claims.Audience[0] == "" {
		return nil, errors.New("validate ID token hint: required ID token claims are missing or invalid")
	}
	return claims, nil
}

func (s *rsaSigner) JWKS() (*JSONWebKeySet, error) {
	key, err := s.signingKey()
	if err != nil {
		return nil, err
	}
	exponent := big.NewInt(int64(key.PublicKey.E)).Bytes()
	return &JSONWebKeySet{Keys: []JSONWebKey{{
		KeyType:  "RSA",
		Use:      "sig",
		Alg:      jwt.SigningMethodRS256.Alg(),
		KeyID:    s.config.SigningKeyID,
		Modulus:  base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes()),
		Exponent: base64.RawURLEncoding.EncodeToString(exponent),
	}}}, nil
}

func (s *rsaSigner) sign(key *rsa.PrivateKey, claims jwt.Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.config.SigningKeyID
	signed, err := token.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("sign OIDC token: %w", err)
	}
	return signed, nil
}

func (s *rsaSigner) signingKey() (*rsa.PrivateKey, error) {
	s.once.Do(func() {
		if s.config == nil {
			s.loadErr = errors.New("OIDC configuration is missing")
			return
		}
		contents, err := os.ReadFile(s.config.SigningPrivateKeyFile)
		if err != nil {
			s.loadErr = fmt.Errorf("read OIDC signing key: %w", err)
			return
		}
		block, _ := pem.Decode(contents)
		if block == nil {
			s.loadErr = errors.New("decode OIDC signing key PEM: no PEM block found")
			return
		}
		if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
			var ok bool
			s.privateKey, ok = key.(*rsa.PrivateKey)
			if !ok {
				s.loadErr = errors.New("OIDC signing key is not RSA")
				return
			}
			if s.privateKey.N.BitLen() < 2048 {
				s.loadErr = errors.New("OIDC RSA signing key must be at least 2048 bits")
			}
			return
		}
		key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			s.loadErr = fmt.Errorf("parse OIDC RSA signing key: %w", err)
			return
		}
		if key.N.BitLen() < 2048 {
			s.loadErr = errors.New("OIDC RSA signing key must be at least 2048 bits")
			return
		}
		s.privateKey = key
	})
	return s.privateKey, s.loadErr
}

func normalizedIssuer(issuer string) string {
	for len(issuer) > 0 && issuer[len(issuer)-1] == '/' {
		issuer = issuer[:len(issuer)-1]
	}
	return issuer
}
