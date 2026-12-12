package iamtoken

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/config"
)

const (
	discoveryPath   = "/.well-known/openid-configuration"
	maximumDocument = 1 << 20
	jwksCacheTTL    = 5 * time.Minute
)

type Identity struct {
	UserID      string
	RoleIDs     []string
	Roles       []string
	Permissions []string
}

type Verifier interface {
	Verify(ctx context.Context, rawToken string) (*Identity, error)
}

type verificationUnavailableError struct {
	cause error
}

func (e *verificationUnavailableError) Error() string {
	return fmt.Sprintf("IAM token verification infrastructure is unavailable: %v", e.cause)
}

func (e *verificationUnavailableError) Unwrap() error {
	return e.cause
}

type verifier struct {
	issuer     string
	audience   string
	httpClient *http.Client
	now        func() time.Time

	cacheMu   sync.RWMutex
	refreshMu sync.Mutex
	jwksURI   string
	keys      map[string]*rsa.PublicKey
	keysUntil time.Time
}

type discoveryDocument struct {
	Issuer  string `json:"issuer"`
	JWKSURI string `json:"jwks_uri"`
}

type jsonWebKeySet struct {
	Keys []jsonWebKey `json:"keys"`
}

type jsonWebKey struct {
	KeyType  string `json:"kty"`
	Use      string `json:"use"`
	Alg      string `json:"alg"`
	KeyID    string `json:"kid"`
	Modulus  string `json:"n"`
	Exponent string `json:"e"`
}

type tokenHeader struct {
	Alg   string `json:"alg"`
	KeyID string `json:"kid"`
}

type accessTokenClaims struct {
	Issuer      string      `json:"iss"`
	Subject     string      `json:"sub"`
	Audience    stringList  `json:"aud"`
	Expires     json.Number `json:"exp"`
	NotBefore   json.Number `json:"nbf"`
	TokenUse    string      `json:"token_use"`
	UserID      string      `json:"user_id"`
	RoleIDs     []string    `json:"role_ids"`
	Roles       []string    `json:"roles"`
	Permissions []string    `json:"permissions"`
}

type stringList []string

func (values *stringList) UnmarshalJSON(contents []byte) error {
	var single string
	if err := json.Unmarshal(contents, &single); err == nil {
		*values = []string{single}
		return nil
	}
	var multiple []string
	if err := json.Unmarshal(contents, &multiple); err != nil {
		return errors.New("aud must be a string or string array")
	}
	*values = multiple
	return nil
}

func NewVerifier(configuration *config.ResourceServer, httpClient *http.Client) Verifier {
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
		// Native Windows DNS may not resolve .localhost. Keep the exact issuer,
		// discovery URL and Host header intact when using the SSH forward.
		if os.Getenv("APP_IAM_LOOPBACK") == "true" && configuration.Issuer == "http://iam.localhost:8081" {
			transport := http.DefaultTransport.(*http.Transport).Clone()
			transport.Proxy = nil
			dial := transport.DialContext
			transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				if addr == "iam.localhost:8081" {
					addr = net.JoinHostPort("127.0.0.1", "8081")
				}
				return dial(ctx, network, addr)
			}
			client.Transport = transport
		}
	}
	return &verifier{
		issuer:     strings.TrimRight(configuration.Issuer, "/"),
		audience:   configuration.Audience,
		httpClient: client,
		now:        func() time.Time { return time.Now().UTC() },
		keys:       make(map[string]*rsa.PublicKey),
	}
}

func (v *verifier) Verify(ctx context.Context, rawToken string) (*Identity, error) {
	segments := strings.Split(rawToken, ".")
	if len(segments) != 3 || segments[0] == "" || segments[1] == "" || segments[2] == "" {
		return nil, errors.New("malformed JWT")
	}

	var header tokenHeader
	if err := decodeJSONSegment(segments[0], &header); err != nil {
		return nil, fmt.Errorf("decode JWT header: %w", err)
	}
	if header.Alg != "RS256" || header.KeyID == "" {
		return nil, errors.New("JWT must use a known RS256 key")
	}

	key, err := v.signingKey(ctx, header.KeyID)
	if err != nil {
		return nil, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(segments[2])
	if err != nil {
		return nil, fmt.Errorf("decode JWT signature: %w", err)
	}
	digest := sha256.Sum256([]byte(segments[0] + "." + segments[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return nil, errors.New("JWT signature is invalid")
	}

	var claims accessTokenClaims
	if err := decodeJSONSegment(segments[1], &claims); err != nil {
		return nil, fmt.Errorf("decode JWT claims: %w", err)
	}
	if err := v.validateClaims(&claims); err != nil {
		return nil, err
	}
	return &Identity{
		UserID:      claims.Subject,
		RoleIDs:     append([]string(nil), claims.RoleIDs...),
		Roles:       append([]string(nil), claims.Roles...),
		Permissions: append([]string(nil), claims.Permissions...),
	}, nil
}

func (v *verifier) validateClaims(claims *accessTokenClaims) error {
	if claims.Issuer != v.issuer {
		return errors.New("JWT issuer is invalid")
	}
	if !claims.Audience.contains(v.audience) {
		return errors.New("JWT audience is invalid")
	}
	now := v.now().Unix()
	expires, err := numericDate(claims.Expires)
	if err != nil || expires <= now {
		return errors.New("JWT is expired or has an invalid exp claim")
	}
	if claims.NotBefore != "" {
		notBefore, err := numericDate(claims.NotBefore)
		if err != nil || notBefore > now {
			return errors.New("JWT is not yet valid")
		}
	}
	if claims.TokenUse != "access" {
		return errors.New("JWT is not an access token")
	}
	if claims.Subject == "" {
		return errors.New("JWT subject is missing")
	}
	if claims.UserID != "" && claims.UserID != claims.Subject {
		return errors.New("JWT subject and user_id do not match")
	}
	return nil
}

func (v *verifier) signingKey(ctx context.Context, keyID string) (*rsa.PublicKey, error) {
	now := v.now()
	v.cacheMu.RLock()
	key := v.keys[keyID]
	cacheFresh := now.Before(v.keysUntil)
	v.cacheMu.RUnlock()
	if key != nil && cacheFresh {
		return key, nil
	}

	v.refreshMu.Lock()
	defer v.refreshMu.Unlock()
	v.cacheMu.RLock()
	key = v.keys[keyID]
	cacheFresh = v.now().Before(v.keysUntil)
	v.cacheMu.RUnlock()
	if key != nil && cacheFresh {
		return key, nil
	}
	if err := v.refreshKeys(ctx); err != nil {
		return nil, &verificationUnavailableError{cause: err}
	}
	v.cacheMu.RLock()
	key = v.keys[keyID]
	v.cacheMu.RUnlock()
	if key == nil {
		return nil, errors.New("JWT signing key is unknown")
	}
	return key, nil
}

func (v *verifier) refreshKeys(ctx context.Context) error {
	jwksURI, err := v.signingKeysURI(ctx)
	if err != nil {
		return err
	}
	var keySet jsonWebKeySet
	if err := v.fetchJSON(ctx, jwksURI, &keySet); err != nil {
		return fmt.Errorf("load IAM JWKS: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey)
	for _, candidate := range keySet.Keys {
		key, err := parseSigningKey(candidate)
		if err != nil {
			continue
		}
		keys[candidate.KeyID] = key
	}
	if len(keys) == 0 {
		return errors.New("IAM JWKS contains no trusted RS256 keys")
	}
	v.cacheMu.Lock()
	v.keys = keys
	v.keysUntil = v.now().Add(jwksCacheTTL)
	v.cacheMu.Unlock()
	return nil
}

func (v *verifier) signingKeysURI(ctx context.Context) (string, error) {
	v.cacheMu.RLock()
	jwksURI := v.jwksURI
	v.cacheMu.RUnlock()
	if jwksURI != "" {
		return jwksURI, nil
	}
	var discovery discoveryDocument
	if err := v.fetchJSON(ctx, v.issuer+discoveryPath, &discovery); err != nil {
		return "", fmt.Errorf("load IAM discovery document: %w", err)
	}
	if discovery.Issuer != v.issuer || !validHTTPURL(discovery.JWKSURI) {
		return "", errors.New("IAM discovery document is not trusted")
	}
	v.cacheMu.Lock()
	v.jwksURI = discovery.JWKSURI
	v.cacheMu.Unlock()
	return discovery.JWKSURI, nil
}

func (v *verifier) fetchJSON(ctx context.Context, endpoint string, destination any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	response, err := v.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %d", response.StatusCode)
	}
	contents, err := io.ReadAll(io.LimitReader(response.Body, maximumDocument+1))
	if err != nil {
		return err
	}
	if len(contents) > maximumDocument {
		return errors.New("document exceeds maximum size")
	}
	return json.Unmarshal(contents, destination)
}

func parseSigningKey(candidate jsonWebKey) (*rsa.PublicKey, error) {
	if candidate.KeyID == "" || candidate.KeyType != "RSA" || candidate.Alg != "RS256" || candidate.Use != "sig" {
		return nil, errors.New("JWK is not an RS256 signing key")
	}
	modulus, err := base64.RawURLEncoding.DecodeString(candidate.Modulus)
	if err != nil {
		return nil, err
	}
	exponentBytes, err := base64.RawURLEncoding.DecodeString(candidate.Exponent)
	if err != nil {
		return nil, err
	}
	n := new(big.Int).SetBytes(modulus)
	eValue := new(big.Int).SetBytes(exponentBytes)
	if n.BitLen() < 2048 || !eValue.IsInt64() || eValue.Int64() <= 1 || eValue.Int64() > int64(^uint(0)>>1) {
		return nil, errors.New("JWK RSA parameters are invalid")
	}
	return &rsa.PublicKey{N: n, E: int(eValue.Int64())}, nil
}

func decodeJSONSegment(segment string, destination any) error {
	contents, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.UseNumber()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}

func numericDate(value json.Number) (int64, error) {
	if value == "" {
		return 0, errors.New("numeric date is missing")
	}
	if integer, err := value.Int64(); err == nil {
		return integer, nil
	}
	floating, err := strconv.ParseFloat(value.String(), 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(floating) || math.IsInf(floating, 0) || floating < math.MinInt64 || floating > math.MaxInt64 {
		return 0, errors.New("numeric date is outside the supported range")
	}
	return int64(math.Floor(floating)), nil
}

func (values stringList) contains(expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func validHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && parsed.IsAbs() && parsed.Host != "" &&
		(parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.User == nil && parsed.Fragment == ""
}
