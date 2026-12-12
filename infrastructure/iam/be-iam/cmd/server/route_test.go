package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	fibermiddleware "github.com/dessinyunyun/go-common/fiberx/middleware"
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/go-common/requestctx"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/module/auth"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestRouting(t *testing.T) {
	cfg := &config.Config{
		App:    &config.App{Name: "test", Version: "test"},
		Server: &config.Server{Port: ":0"},
		Auth:   &config.Auth{SecretKey: "routing-test-secret", AccessTokenExpire: 3600},
	}
	database, databaseMock := newRoutingTestDatabase(t)
	app := Routing(cfg, database, zaplog.Wrap(nil))

	t.Run("health check returns request identifiers", func(t *testing.T) {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status: %d", response.StatusCode)
		}
		if response.Header.Get(fibermiddleware.HeaderRequestID) == "" {
			t.Fatal("missing request ID")
		}
		if response.Header.Get(fibermiddleware.HeaderCorrelationID) != response.Header.Get(fibermiddleware.HeaderRequestID) {
			t.Fatal("correlation ID should fall back to request ID")
		}
	})

	t.Run("unknown route uses the standard error envelope", func(t *testing.T) {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/missing", nil))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()

		var body struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusNotFound || body.Code != "40401000" {
			t.Fatalf("unexpected response: status=%d code=%s", response.StatusCode, body.Code)
		}
		assertIdentityHeaders(t, response, "")
	})

	t.Run("invalid password is never reflected", func(t *testing.T) {
		const password = "short"
		requestBody := []byte(`{"username":"starter","email":"starter@example.com","password":"` + password + `"}`)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(requestBody))
		request.Header.Set("Content-Type", "application/json")
		authorizeRoutingRequest(t, request, cfg, databaseMock, "user:create")

		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("unexpected status %d: %s", response.StatusCode, body)
		}
		if bytes.Contains(body, []byte(password)) {
			t.Fatalf("validation response reflected password: %s", body)
		}
		if bytes.Contains(body, []byte(`"value"`)) {
			t.Fatalf("validation response contains rejected-value field: %s", body)
		}

		var payload struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Errors  []struct {
				Field   string `json:"field"`
				Tag     string `json:"tag"`
				Param   string `json:"param"`
				Message string `json:"message"`
			} `json:"errors"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Code != "40001000" || payload.Message != "Validation failed" || len(payload.Errors) != 1 {
			t.Fatalf("unexpected validation response: %s", body)
		}
		detail := payload.Errors[0]
		if detail.Field != "Password" || detail.Tag != "min" || detail.Param != "6" || detail.Message == "" {
			t.Fatalf("unexpected validation detail: %#v", detail)
		}
	})

	t.Run("invalid pagination is a client error", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/users?sortBy=username&sortDir=sideways", nil)
		authorizeRoutingRequest(t, request, cfg, databaseMock, "user:read")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()

		var body struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusBadRequest || body.Code != "40001001" || body.Message != "invalid pagination parameters" {
			t.Fatalf("unexpected pagination response: status=%d body=%#v", response.StatusCode, body)
		}
	})

	t.Run("application administration requires a legacy IAM permission", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/oidc-clients", nil)
		roleID := authenticateRoutingRequest(t, request, cfg)
		databaseMock.ExpectQuery(`(?i)SELECT count.*role_has_permission`).
			WithArgs(roleID, "application:read").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusForbidden {
			body, _ := io.ReadAll(response.Body)
			t.Fatalf("unexpected status %d: %s", response.StatusCode, body)
		}
	})

	t.Run("application administration rejects unauthenticated requests", func(t *testing.T) {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/oidc-clients", nil))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusUnauthorized {
			body, _ := io.ReadAll(response.Body)
			t.Fatalf("unexpected status %d: %s", response.StatusCode, body)
		}
	})
}

func newRoutingTestDatabase(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDatabase, databaseMock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("open routing test database: %v", err)
	}
	t.Cleanup(func() {
		databaseMock.ExpectClose()
		if err := sqlDatabase.Close(); err != nil {
			t.Errorf("close routing test database: %v", err)
		}
		if err := databaseMock.ExpectationsWereMet(); err != nil {
			t.Errorf("routing database expectations: %v", err)
		}
	})

	database, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDatabase,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}})
	if err != nil {
		t.Fatalf("open routing test GORM database: %v", err)
	}
	return database, databaseMock
}

func authorizeRoutingRequest(t *testing.T, request *http.Request, cfg *config.Config, databaseMock sqlmock.Sqlmock, permission string) {
	t.Helper()
	roleID := authenticateRoutingRequest(t, request, cfg)
	databaseMock.ExpectQuery(`(?i)SELECT count.*role_has_permission`).
		WithArgs(roleID, permission).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
}

func authenticateRoutingRequest(t *testing.T, request *http.Request, cfg *config.Config) string {
	t.Helper()
	const userID = "00000000-0000-4000-8000-000000000001"
	const roleID = "00000000-0000-4000-8000-000000000002"
	accessToken, _, err := auth.GenerateAccessToken(
		&entity.UserDto{Fields: gormmodel.Fields{ID: userID}},
		[]string{roleID},
		cfg,
	)
	if err != nil {
		t.Fatalf("generate routing test access token: %v", err)
	}
	request.Header.Set(fiber.HeaderAuthorization, "Bearer "+accessToken)
	return roleID
}

func TestRoutingIdentityHeadersAndRequestContext(t *testing.T) {
	cfg := &config.Config{
		App:    &config.App{Name: "test", Version: "test"},
		Server: &config.Server{Port: ":0"},
	}
	app := Routing(cfg, &gorm.DB{}, zaplog.Wrap(nil))
	app.Get("/identity", func(c fiber.Ctx) error {
		requestID, requestOK := requestctx.RequestID(c.Context())
		correlationID, correlationOK := requestctx.CorrelationID(c.Context())
		if !requestOK || requestID == "" || !correlationOK || correlationID == "" {
			return errors.New("request identity is missing from context")
		}
		return c.JSON(identitySnapshot{RequestID: requestID, CorrelationID: correlationID})
	})

	t.Run("local request ID ignores inbound request ID", func(t *testing.T) {
		const inboundRequestID = "caller-owned-request-id"
		request := httptest.NewRequest(http.MethodGet, "/identity", nil)
		request.Header.Set(fibermiddleware.HeaderRequestID, inboundRequestID)

		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		requestID, correlationID := assertIdentityHeaders(t, response, "")
		if requestID == inboundRequestID {
			t.Fatal("inbound request ID replaced the locally generated ID")
		}
		if correlationID != requestID {
			t.Fatalf("absent correlation ID did not fall back: request=%q correlation=%q", requestID, correlationID)
		}
		assertIdentitySnapshot(t, response, requestID, correlationID)
	})

	t.Run("two requests receive different local IDs", func(t *testing.T) {
		first, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
		if err != nil {
			t.Fatal(err)
		}
		defer first.Body.Close()
		firstRequestID, _ := assertIdentityHeaders(t, first, "")

		second, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
		if err != nil {
			t.Fatal(err)
		}
		defer second.Body.Close()
		secondRequestID, _ := assertIdentityHeaders(t, second, "")
		if firstRequestID == secondRequestID {
			t.Fatalf("separate requests received the same local ID %q", firstRequestID)
		}
	})

	t.Run("valid correlation ID is accepted at the length boundary", func(t *testing.T) {
		correlationID := "A" + strings.Repeat("b", 127)
		request := httptest.NewRequest(http.MethodGet, "/identity", nil)
		request.Header.Set(fibermiddleware.HeaderCorrelationID, correlationID)

		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		requestID, effectiveCorrelationID := assertIdentityHeaders(t, response, correlationID)
		assertIdentitySnapshot(t, response, requestID, effectiveCorrelationID)
	})

	invalidCorrelationIDs := []struct {
		name  string
		value string
	}{
		{name: "excessive length", value: "A" + strings.Repeat("b", 128)},
		{name: "whitespace only", value: " \t "},
		{name: "embedded whitespace", value: "tenant operation"},
		{name: "tab control", value: "tenant\toperation"},
		{name: "delimiter abuse", value: "tenant,secondary"},
		{name: "invalid leading delimiter", value: "-tenant"},
		{name: "embedded header-like text", value: "tenant:X-Injected=value"},
	}
	for _, test := range invalidCorrelationIDs {
		t.Run("invalid correlation falls back/"+test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/identity", nil)
			request.Header.Set(fibermiddleware.HeaderCorrelationID, test.value)

			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			requestID, correlationID := assertIdentityHeaders(t, response, "")
			if correlationID != requestID {
				t.Fatalf("invalid correlation ID was not replaced: request=%q correlation=%q", requestID, correlationID)
			}
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(fmt.Sprint(response.Header)+string(body), test.value) {
				t.Fatalf("rejected correlation value was reflected: %q", test.value)
			}
			var snapshot identitySnapshot
			if err := json.Unmarshal(body, &snapshot); err != nil {
				t.Fatal(err)
			}
			if snapshot.RequestID != requestID || snapshot.CorrelationID != correlationID {
				t.Fatalf("context identity differs from response headers: headers=(%q,%q) context=%#v", requestID, correlationID, snapshot)
			}
		})
	}
}

func TestRoutingFailureLogsOnlyEffectiveIdentity(t *testing.T) {
	const (
		inboundRequestID     = "CALLER_REQUEST_ID_MUST_NOT_ESCAPE"
		invalidCorrelationID = "tenant:X-Injected=MALICIOUS_CORRELATION"
	)
	core, logs := observer.New(zapcore.DebugLevel)
	logger := zaplog.Wrap(zap.New(core))
	cfg := &config.Config{
		App:    &config.App{Name: "test", Version: "test"},
		Server: &config.Server{Port: ":0"},
	}
	app := Routing(cfg, &gorm.DB{}, logger)
	app.Get("/failure", func(fiber.Ctx) error {
		return errors.New("private identity integration failure")
	})

	request := httptest.NewRequest(http.MethodGet, "/failure", nil)
	request.Header.Set(fibermiddleware.HeaderRequestID, inboundRequestID)
	request.Header.Set(fibermiddleware.HeaderCorrelationID, invalidCorrelationID)
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	requestID, correlationID := assertIdentityHeaders(t, response, "")
	if response.StatusCode != http.StatusInternalServerError || correlationID != requestID || requestID == inboundRequestID {
		t.Fatalf("unexpected failure identity: status=%d request=%q correlation=%q", response.StatusCode, requestID, correlationID)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	causal := logs.FilterField(zap.String("event", "http_request_error")).All()
	access := logs.FilterField(zap.String("event", "http_request_completed")).All()
	if len(causal) != 1 || len(access) != 1 {
		t.Fatalf("unexpected log counts: causal=%d access=%d all=%#v", len(causal), len(access), logs.All())
	}
	for name, fields := range map[string]map[string]any{
		"causal": causal[0].ContextMap(),
		"access": access[0].ContextMap(),
	} {
		if fields["request_id"] != requestID || fields["correlation_id"] != correlationID {
			t.Fatalf("%s log has wrong effective identity: %#v", name, fields)
		}
	}
	serialized := fmt.Sprint(response.Header, string(body), logs.All())
	for _, rejected := range []string{inboundRequestID, invalidCorrelationID} {
		if strings.Contains(serialized, rejected) {
			t.Fatalf("untrusted identity was reflected or logged: %q", rejected)
		}
	}
}

func TestRoutingCORSExposesIdentityButOnlyAcceptsCorrelation(t *testing.T) {
	const origin = "https://client.example"
	cfg := &config.Config{
		App: &config.App{Name: "test", Version: "test"},
		Server: &config.Server{
			Port:           ":0",
			AllowedOrigins: []string{origin},
		},
	}
	app := Routing(cfg, &gorm.DB{}, zaplog.Wrap(nil))

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set(fiber.HeaderOrigin, origin)
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	exposed := response.Header.Get(fiber.HeaderAccessControlExposeHeaders)
	if !headerListContains(exposed, fibermiddleware.HeaderRequestID) || !headerListContains(exposed, fibermiddleware.HeaderCorrelationID) {
		t.Fatalf("identity headers are not exposed to browser clients: %q", exposed)
	}

	preflight := httptest.NewRequest(http.MethodOptions, "/health", nil)
	preflight.Header.Set(fiber.HeaderOrigin, origin)
	preflight.Header.Set(fiber.HeaderAccessControlRequestMethod, http.MethodGet)
	preflight.Header.Set(fiber.HeaderAccessControlRequestHeaders, fibermiddleware.HeaderCorrelationID)
	preflightResponse, err := app.Test(preflight)
	if err != nil {
		t.Fatal(err)
	}
	defer preflightResponse.Body.Close()
	allowed := preflightResponse.Header.Get(fiber.HeaderAccessControlAllowHeaders)
	if !headerListContains(allowed, fibermiddleware.HeaderCorrelationID) || headerListContains(allowed, fibermiddleware.HeaderRequestID) {
		t.Fatalf("unexpected inbound identity CORS policy: %q", allowed)
	}
}

func TestRoutingPanicHasOneCausalAndOneAccessLog(t *testing.T) {
	const panicText = "PRIVATE_ROUTE_PANIC password=secret"
	core, logs := observer.New(zapcore.DebugLevel)
	logger := zaplog.Wrap(zap.New(core))
	cfg := &config.Config{
		App:    &config.App{Name: "test", Version: "test"},
		Server: &config.Server{Port: ":0"},
	}
	app := Routing(cfg, &gorm.DB{}, logger)
	app.Get("/panic/:id", func(fiber.Ctx) error {
		panic(panicText)
	})

	request := httptest.NewRequest(http.MethodGet, "/panic/user-secret", nil)
	request.Header.Set(fibermiddleware.HeaderCorrelationID, "correlation-1")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusInternalServerError || strings.Contains(string(body), panicText) {
		t.Fatalf("panic response was not safe: status=%d body=%s", response.StatusCode, body)
	}
	requestID, correlationID := assertIdentityHeaders(t, response, "correlation-1")

	causal := logs.FilterField(zap.String("event", "panic_recovered")).All()
	access := logs.FilterField(zap.String("event", "http_request_completed")).All()
	requestErrors := logs.FilterField(zap.String("event", "http_request_error")).All()
	if len(causal) != 1 || len(access) != 1 || len(requestErrors) != 0 {
		t.Fatalf("unexpected panic ownership: causal=%d access=%d ordinary_errors=%d all=%#v", len(causal), len(access), len(requestErrors), logs.All())
	}
	causalFields := causal[0].ContextMap()
	if causal[0].Level != zapcore.ErrorLevel || causalFields["http_route"] != "/panic/:id" ||
		!strings.Contains(causalFields["error"].(string), panicText) || causalFields["stack"] == "" ||
		causalFields["request_id"] != requestID || causalFields["correlation_id"] != correlationID {
		t.Fatalf("unexpected panic causal fields: %#v", causalFields)
	}
	accessFields := access[0].ContextMap()
	if access[0].Level != zapcore.InfoLevel || accessFields["http_status_code"] != int64(500) ||
		accessFields["http_route"] != "/panic/:id" || accessFields["request_id"] != requestID ||
		accessFields["correlation_id"] != correlationID {
		t.Fatalf("unexpected panic access fields: %#v", accessFields)
	}
}

type identitySnapshot struct {
	RequestID     string `json:"request_id"`
	CorrelationID string `json:"correlation_id"`
}

func assertIdentityHeaders(t *testing.T, response *http.Response, expectedCorrelationID string) (string, string) {
	t.Helper()
	requestID := response.Header.Get(fibermiddleware.HeaderRequestID)
	correlationID := response.Header.Get(fibermiddleware.HeaderCorrelationID)
	if requestID == "" || correlationID == "" {
		t.Fatalf("missing response identity headers: request=%q correlation=%q", requestID, correlationID)
	}
	if expectedCorrelationID != "" && correlationID != expectedCorrelationID {
		t.Fatalf("correlation ID = %q, want %q", correlationID, expectedCorrelationID)
	}
	return requestID, correlationID
}

func assertIdentitySnapshot(t *testing.T, response *http.Response, requestID, correlationID string) {
	t.Helper()
	var snapshot identitySnapshot
	if err := json.NewDecoder(response.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.RequestID != requestID || snapshot.CorrelationID != correlationID {
		t.Fatalf("context identity differs from response headers: headers=(%q,%q) context=%#v", requestID, correlationID, snapshot)
	}
}

func headerListContains(value, target string) bool {
	for item := range strings.SplitSeq(value, ",") {
		if strings.EqualFold(strings.TrimSpace(item), target) {
			return true
		}
	}
	return false
}
