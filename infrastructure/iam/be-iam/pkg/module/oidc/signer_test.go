package oidc

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/golang-jwt/jwt/v5"
)

func TestRS256SignerClaimsJWKSAndKeyIdentity(t *testing.T) {
	privateKey := writeTestRSAKey(t)
	configuration := &config.OIDC{
		Issuer:                "https://iam.example/",
		AccessTokenTTL:        900,
		SigningPrivateKeyFile: privateKey,
		SigningKeyID:          "iam-key-2026",
	}
	signer := NewSigner(configuration)

	accessToken := signAccessTokenForTest(t, signer)
	parsedAccess, accessClaims := parseAccessToken(t, accessToken, configuration, &readRSAPublicKey(t, privateKey).PublicKey)
	if parsedAccess.Header["kid"] != configuration.SigningKeyID || parsedAccess.Method.Alg() != "RS256" {
		t.Fatalf("access token header/method = %#v/%s", parsedAccess.Header, parsedAccess.Method.Alg())
	}
	if accessClaims.Issuer != "https://iam.example" || accessClaims.Subject != "user-1" || accessClaims.UserID != "user-1" {
		t.Fatalf("unexpected access claims: %#v", accessClaims)
	}
	if len(accessClaims.Audience) != 1 || accessClaims.Audience[0] != testClientID || accessClaims.TokenUse != "access" {
		t.Fatalf("unexpected access audience/use: %#v", accessClaims)
	}
	if len(accessClaims.RoleIDs) != 1 || accessClaims.RoleIDs[0] != "role-1" ||
		len(accessClaims.Roles) != 1 || accessClaims.Roles[0] != "project_admin" ||
		len(accessClaims.Permissions) != 1 || accessClaims.Permissions[0] != "project:read" {
		t.Fatalf("unexpected access authorization claims: %#v", accessClaims)
	}
	if accessClaims.ID == "" || accessClaims.ExpiresAt == nil || accessClaims.IssuedAt == nil {
		t.Fatalf("access token is missing registered claims: %#v", accessClaims.RegisteredClaims)
	}

	idToken, err := signer.SignIDToken("user-1", testClientID, "nonce-1")
	if err != nil {
		t.Fatalf("sign ID token: %v", err)
	}
	parsedID, idClaims := parseIDToken(t, idToken, configuration, &readRSAPublicKey(t, privateKey).PublicKey)
	if parsedID.Header["kid"] != configuration.SigningKeyID || idClaims.Nonce != "nonce-1" {
		t.Fatalf("unexpected ID token: header=%#v claims=%#v", parsedID.Header, idClaims)
	}
	if idClaims.Issuer != "https://iam.example" || idClaims.Subject != "user-1" || len(idClaims.Audience) != 1 || idClaims.Audience[0] != testClientID || idClaims.TokenUse != "id" {
		t.Fatalf("unexpected ID registered claims: %#v", idClaims.RegisteredClaims)
	}
	verifiedHint, err := signer.VerifyIDTokenHint(idToken)
	if err != nil || verifiedHint.Subject != "user-1" || verifiedHint.Audience[0] != testClientID || verifiedHint.TokenUse != "id" {
		t.Fatalf("verify signed ID token hint: claims=%#v err=%v", verifiedHint, err)
	}

	keySet, err := signer.JWKS()
	if err != nil {
		t.Fatalf("read JWKS: %v", err)
	}
	if len(keySet.Keys) != 1 {
		t.Fatalf("JWKS key count = %d, want 1", len(keySet.Keys))
	}
	key := keySet.Keys[0]
	if key.KeyType != "RSA" || key.Use != "sig" || key.Alg != "RS256" || key.KeyID != configuration.SigningKeyID || key.Modulus == "" || key.Exponent == "" {
		t.Fatalf("unexpected JWK: %#v", key)
	}
	assertJWKSHasNoPrivateKeyMaterial(t, keySet)
}

func TestVerifyIDTokenHintRejectsUntrustedOrNonIDTokens(t *testing.T) {
	privateKeyFile := writeTestRSAKey(t)
	privateKey := readRSAPublicKey(t, privateKeyFile)
	configuration := &config.OIDC{
		Issuer:                "https://iam.example",
		AccessTokenTTL:        900,
		SigningPrivateKeyFile: privateKeyFile,
		SigningKeyID:          "iam-key-2026",
	}
	signer := NewSigner(configuration)
	validToken, err := signer.SignIDToken("user-1", testClientID, "nonce-1")
	if err != nil {
		t.Fatalf("sign valid ID token: %v", err)
	}
	tamperedToken := tamperJWTSignature(validToken)
	now := time.Now().UTC()
	validClaims := entity.OIDCIDTokenClaims{
		TokenUse: "id",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    configuration.Issuer,
			Subject:   "user-1",
			Audience:  jwt.ClaimStrings{testClientID},
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	wrongKeyID := signTokenForTest(t, jwt.SigningMethodRS256, privateKey, "other-key", validClaims)
	wrongIssuerClaims := validClaims
	wrongIssuerClaims.Issuer = "https://attacker.example"
	wrongIssuer := signTokenForTest(t, jwt.SigningMethodRS256, privateKey, configuration.SigningKeyID, wrongIssuerClaims)
	expiredClaims := validClaims
	expiredClaims.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))
	expired := signTokenForTest(t, jwt.SigningMethodRS256, privateKey, configuration.SigningKeyID, expiredClaims)
	wrongAlgorithm := signTokenForTest(t, jwt.SigningMethodHS256, []byte("not-the-RSA-key"), configuration.SigningKeyID, validClaims)
	accessToken := signAccessTokenForTest(t, signer)

	for name, token := range map[string]string{
		"tampered signature": tamperedToken,
		"untrusted kid":      wrongKeyID,
		"wrong issuer":       wrongIssuer,
		"expired token":      expired,
		"wrong algorithm":    wrongAlgorithm,
		"access token":       accessToken,
	} {
		t.Run(name, func(t *testing.T) {
			if claims, err := signer.VerifyIDTokenHint(token); err == nil || claims != nil {
				t.Fatalf("VerifyIDTokenHint accepted %s: claims=%#v err=%v", name, claims, err)
			}
		})
	}
}

func TestRS256SignerPreservesKeyLoadingAndSigningErrors(t *testing.T) {
	configuration := &config.OIDC{
		Issuer:                "https://iam.example",
		AccessTokenTTL:        900,
		SigningPrivateKeyFile: filepath.Join(t.TempDir(), "missing.pem"),
		SigningKeyID:          "missing-key",
	}
	signer := NewSigner(configuration)

	if _, err := signer.SignAccessToken("user-1", nil, testClientID); err == nil || !strings.Contains(err.Error(), "read OIDC signing key") {
		t.Fatalf("signing error = %v, want key loading error", err)
	}
	if _, err := signer.JWKS(); err == nil || !strings.Contains(err.Error(), "read OIDC signing key") {
		t.Fatalf("JWKS error = %v, want key loading error", err)
	}
}

func writeTestRSAKey(t *testing.T) string {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	contents := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
	filename := filepath.Join(t.TempDir(), "oidc-test.pem")
	if err := os.WriteFile(filename, contents, 0o600); err != nil {
		t.Fatalf("write RSA key: %v", err)
	}
	return filename
}

func readRSAPublicKey(t *testing.T, filename string) *rsa.PrivateKey {
	t.Helper()
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("read RSA key: %v", err)
	}
	block, _ := pem.Decode(contents)
	if block == nil {
		t.Fatal("test RSA key PEM block is missing")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("parse RSA key: %v", err)
	}
	return privateKey
}

func signAccessTokenForTest(t *testing.T, signer Signer) string {
	t.Helper()
	token, err := signer.SignAccessToken("user-1", &entity.OIDCClientAuthorization{
		RoleIDs:     []string{"role-1"},
		Roles:       []string{"project_admin"},
		Permissions: []string{"project:read"},
	}, testClientID)
	if err != nil {
		t.Fatalf("sign access token: %v", err)
	}
	return token
}

func signTokenForTest(t *testing.T, method jwt.SigningMethod, key interface{}, keyID string, claims jwt.Claims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	token.Header["kid"] = keyID
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return signed
}

func differentBase64URLCharacter(value byte) string {
	if value == 'A' {
		return "B"
	}
	return "A"
}

func tamperJWTSignature(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[2] == "" {
		return token + "tampered"
	}
	parts[2] = differentBase64URLCharacter(parts[2][0]) + parts[2][1:]
	return strings.Join(parts, ".")
}

func parseAccessToken(t *testing.T, token string, configuration *config.OIDC, publicKey *rsa.PublicKey) (*jwt.Token, *entity.OIDCAccessTokenClaims) {
	t.Helper()
	claims := new(entity.OIDCAccessTokenClaims)
	parsed, err := jwt.ParseWithClaims(
		token,
		claims,
		func(*jwt.Token) (interface{}, error) { return publicKey, nil },
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(normalizedIssuer(configuration.Issuer)),
		jwt.WithAudience(testClientID),
	)
	if err != nil || !parsed.Valid {
		t.Fatalf("parse access token: valid=%t err=%v", parsed != nil && parsed.Valid, err)
	}
	return parsed, claims
}

func parseIDToken(t *testing.T, token string, configuration *config.OIDC, publicKey *rsa.PublicKey) (*jwt.Token, *entity.OIDCIDTokenClaims) {
	t.Helper()
	claims := new(entity.OIDCIDTokenClaims)
	parsed, err := jwt.ParseWithClaims(
		token,
		claims,
		func(*jwt.Token) (interface{}, error) { return publicKey, nil },
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(normalizedIssuer(configuration.Issuer)),
		jwt.WithAudience(testClientID),
	)
	if err != nil || !parsed.Valid {
		t.Fatalf("parse ID token: valid=%t err=%v", parsed != nil && parsed.Valid, err)
	}
	return parsed, claims
}

func assertJWKSHasNoPrivateKeyMaterial(t *testing.T, keySet *JSONWebKeySet) {
	t.Helper()
	contents, err := json.Marshal(keySet)
	if err != nil {
		t.Fatalf("marshal JWKS: %v", err)
	}
	var document struct {
		Keys []map[string]interface{} `json:"keys"`
	}
	if err := json.Unmarshal(contents, &document); err != nil {
		t.Fatalf("decode JWKS: %v", err)
	}
	if len(document.Keys) != 1 {
		t.Fatalf("decoded JWKS key count = %d, want 1", len(document.Keys))
	}
	for _, privateParameter := range []string{"d", "p", "q", "dp", "dq", "qi"} {
		if _, exists := document.Keys[0][privateParameter]; exists {
			t.Fatalf("JWKS exposes private RSA parameter %q: %s", privateParameter, contents)
		}
	}
}
