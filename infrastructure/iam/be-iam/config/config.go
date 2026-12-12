package config

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	log "github.com/dessinyunyun/go-common/logging"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Server    *Server    `yaml:"server,omitempty"`
	DB        *Database  `yaml:"database,omitempty"`
	Auth      *Auth      `yaml:"auth,omitempty"`
	OIDC      *OIDC      `yaml:"oidc,omitempty"`
	Redis     *Redis     `yaml:"redis,omitempty"`
	App       *App       `yaml:"app,omitempty"`
	Telemetry *Telemetry `yaml:"telemetry,omitempty"`
}

type Telemetry struct {
	ServiceName string `yaml:"service_name,omitempty"`
	Endpoint    string `yaml:"endpoint,omitempty"`
}

type Database struct {
	DSN string `yaml:"dsn,omitempty"`
}

type Server struct {
	Port           string   `yaml:"port,omitempty"`
	AllowedOrigins []string `yaml:"allowed_origins,omitempty"`
}

type Auth struct {
	SecretKey          string `yaml:"secretkey,omitempty"`
	AccessTokenExpire  int64  `yaml:"accesstokenexpire,omitempty"`
	RefreshSecretKey   string `yaml:"refreshsecretkey,omitempty"`
	RefreshTokenExpire int64  `yaml:"refreshtokenexpire,omitempty"`
	Issuer             string `yaml:"issuer,omitempty"`
	Audience           string `yaml:"audience,omitempty"`
}

type Redis struct {
	Address  string `yaml:"address,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	DB       int    `yaml:"db,omitempty"`
}

type OIDC struct {
	Issuer                       string `yaml:"issuer,omitempty"`
	AuthorizationEndpointPath    string `yaml:"authorization_endpoint_path,omitempty"`
	TokenEndpointPath            string `yaml:"token_endpoint_path,omitempty"`
	EndSessionEndpointPath       string `yaml:"end_session_endpoint_path,omitempty"`
	JWKSPath                     string `yaml:"jwks_path,omitempty"`
	IAMFrontendLoginURL          string `yaml:"iam_frontend_login_url,omitempty"`
	AuthorizationTransactionTTL  int64  `yaml:"authorization_transaction_ttl,omitempty"`
	AuthorizationCodeTTL         int64  `yaml:"authorization_code_ttl,omitempty"`
	AccessTokenTTL               int64  `yaml:"access_token_ttl,omitempty"`
	SigningPrivateKeyFile        string `yaml:"signing_private_key_file,omitempty"`
	SigningKeyID                 string `yaml:"signing_key_id,omitempty"`
	BrowserSessionTTL            int64  `yaml:"browser_session_ttl,omitempty"`
	BrowserSessionCookieName     string `yaml:"browser_session_cookie_name,omitempty"`
	BrowserSessionCookieSecure   bool   `yaml:"browser_session_cookie_secure,omitempty"`
	BrowserSessionCookieSameSite string `yaml:"browser_session_cookie_same_site,omitempty"`
}

type App struct {
	Name    string `yaml:"name,omitempty"`
	Version string `yaml:"version,omitempty"`
}

// Load reads YAML configuration and then applies supported environment
// overrides. A configuration file is always required so deployment defaults
// remain explicit and reviewable.
func Load(ctx context.Context, file string, logger log.Logger) (*Config, error) {
	return loadWith(ctx, file, logger, os.ReadFile)
}

func loadWith(
	ctx context.Context,
	file string,
	logger log.Logger,
	readFile func(string) ([]byte, error),
) (*Config, error) {
	if ctx == nil {
		return nil, errors.New("configuration context is required")
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("read config file %q: %w", file, err)
	}

	logger.Info(
		"loading configuration",
		log.String("event", "configuration_load_started"),
		log.String("component", "configuration"),
		log.String("operation", "load"),
		log.String("config_file", file),
	)

	rawConfig, err := readFile(file)
	if err != nil {
		return nil, fmt.Errorf("read config file %q: %w", file, err)
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("read config file %q: %w", file, err)
	}

	cfg := new(Config)

	if err := yaml.Unmarshal(rawConfig, cfg); err != nil {
		return nil, fmt.Errorf("parse config file %q: %w", file, err)
	}

	applyDefaults(cfg)
	applyEnvironment(cfg)

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.DB == nil {
		cfg.DB = new(Database)
	}

	if cfg.Server == nil {
		cfg.Server = new(Server)
	}

	if cfg.Server.Port == "" {
		cfg.Server.Port = ":8080"
	}

	if len(cfg.Server.AllowedOrigins) == 0 {
		cfg.Server.AllowedOrigins = []string{
			"http://localhost:3000",
			"http://localhost:5173",
		}
	}

	if cfg.Auth == nil {
		cfg.Auth = new(Auth)
	}

	if cfg.Redis == nil {
		cfg.Redis = new(Redis)
	}
	if cfg.Redis.Address == "" {
		cfg.Redis.Address = "localhost:6379"
	}

	if cfg.OIDC == nil {
		cfg.OIDC = new(OIDC)
	}
	if cfg.OIDC.Issuer == "" {
		cfg.OIDC.Issuer = "http://localhost:8080"
	}
	if cfg.OIDC.AuthorizationEndpointPath == "" {
		cfg.OIDC.AuthorizationEndpointPath = "/authorize"
	}
	if cfg.OIDC.TokenEndpointPath == "" {
		cfg.OIDC.TokenEndpointPath = "/token"
	}
	if cfg.OIDC.EndSessionEndpointPath == "" {
		cfg.OIDC.EndSessionEndpointPath = "/oidc/logout"
	}
	if cfg.OIDC.JWKSPath == "" {
		cfg.OIDC.JWKSPath = "/jwks.json"
	}
	if cfg.OIDC.IAMFrontendLoginURL == "" {
		cfg.OIDC.IAMFrontendLoginURL = "http://localhost:5173/signin"
	}
	if cfg.OIDC.AuthorizationTransactionTTL <= 0 {
		cfg.OIDC.AuthorizationTransactionTTL = 300
	}
	if cfg.OIDC.AuthorizationCodeTTL <= 0 {
		cfg.OIDC.AuthorizationCodeTTL = 60
	}
	if cfg.OIDC.AccessTokenTTL <= 0 {
		cfg.OIDC.AccessTokenTTL = 900
	}
	if cfg.OIDC.SigningPrivateKeyFile == "" {
		cfg.OIDC.SigningPrivateKeyFile = "./config/oidc-private.pem"
	}
	if cfg.OIDC.SigningKeyID == "" {
		cfg.OIDC.SigningKeyID = "iam-local-1"
	}
	if cfg.OIDC.BrowserSessionTTL <= 0 {
		cfg.OIDC.BrowserSessionTTL = 28800
	}
	if cfg.OIDC.BrowserSessionCookieName == "" {
		cfg.OIDC.BrowserSessionCookieName = "iam_browser_session"
	}
	if cfg.OIDC.BrowserSessionCookieSameSite == "" {
		cfg.OIDC.BrowserSessionCookieSameSite = "Lax"
	}

	if cfg.App == nil {
		cfg.App = new(App)
	}

	if cfg.App.Name == "" {
		cfg.App.Name = "Backend Starter"
	}

	if cfg.App.Version == "" {
		cfg.App.Version = "0.1.0"
	}

	if cfg.Telemetry == nil {
		cfg.Telemetry = new(Telemetry)
	}

	if cfg.Telemetry.ServiceName == "" {
		cfg.Telemetry.ServiceName = cfg.App.Name
	}

	if cfg.Telemetry.Endpoint == "" {
		cfg.Telemetry.Endpoint = "localhost:4318"
	}
}

func applyEnvironment(cfg *Config) {
	if value := os.Getenv("APP_DSN"); value != "" {
		cfg.DB.DSN = value
	}

	if value := os.Getenv("APP_PORT"); value != "" {
		cfg.Server.Port = value
	}

	if value := os.Getenv("APP_NAME"); value != "" {
		cfg.App.Name = value
	}
	if value := os.Getenv("APP_REDIS_ADDRESS"); value != "" {
		cfg.Redis.Address = value
	}
	if value := os.Getenv("APP_REDIS_USERNAME"); value != "" {
		cfg.Redis.Username = value
	}
	if value := os.Getenv("APP_REDIS_PASSWORD"); value != "" {
		cfg.Redis.Password = value
	}
	if value := os.Getenv("APP_OIDC_ISSUER"); value != "" {
		cfg.OIDC.Issuer = strings.TrimRight(value, "/")
	}
	if value := os.Getenv("APP_OIDC_IAM_LOGIN_URL"); value != "" {
		cfg.OIDC.IAMFrontendLoginURL = value
	}
	if value := os.Getenv("APP_OIDC_SIGNING_KEY_FILE"); value != "" {
		cfg.OIDC.SigningPrivateKeyFile = value
	}
	if value := os.Getenv("APP_OIDC_SIGNING_KEY_ID"); value != "" {
		cfg.OIDC.SigningKeyID = value
	}

	if cfg.DB.DSN == "" {
		dbUser := os.Getenv("DB_USER")
		dbPassword := os.Getenv("DB_PASSWORD")
		dbHost := os.Getenv("DB_HOST")
		dbName := os.Getenv("DB_NAME")

		if dbUser != "" &&
			dbPassword != "" &&
			dbHost != "" &&
			dbName != "" {
			cfg.DB.DSN = fmt.Sprintf(
				"%s:%s@tcp(%s:3306)/%s?parseTime=true",
				dbUser,
				dbPassword,
				dbHost,
				dbName,
			)
		}
	}
}

func validate(cfg *Config) error {
	if cfg.DB.DSN == "" {
		return errors.New("database configuration is missing")
	}

	if cfg.Server.Port == "" {
		return errors.New("server port is missing")
	}

	if cfg.Redis.Address == "" {
		return errors.New("redis address is missing")
	}

	if err := validateAbsoluteURL("OIDC issuer", cfg.OIDC.Issuer); err != nil {
		return err
	}
	issuer, _ := url.Parse(cfg.OIDC.Issuer)
	if issuer.User != nil || issuer.RawQuery != "" || issuer.Fragment != "" {
		return errors.New("OIDC issuer must not contain user information, query, or fragment")
	}
	if err := validateAbsoluteURL("IAM frontend login URL", cfg.OIDC.IAMFrontendLoginURL); err != nil {
		return err
	}
	loginURL, _ := url.Parse(cfg.OIDC.IAMFrontendLoginURL)
	if loginURL.User != nil || loginURL.RawQuery != "" || loginURL.Fragment != "" {
		return errors.New("IAM frontend login URL must not contain user information, query, or fragment")
	}
	for name, endpointPath := range map[string]string{
		"authorization endpoint": cfg.OIDC.AuthorizationEndpointPath,
		"token endpoint":         cfg.OIDC.TokenEndpointPath,
		"end-session endpoint":   cfg.OIDC.EndSessionEndpointPath,
		"JWKS endpoint":          cfg.OIDC.JWKSPath,
	} {
		if !strings.HasPrefix(endpointPath, "/") || strings.HasPrefix(endpointPath, "//") {
			return fmt.Errorf("%s path must be an absolute path", name)
		}
	}
	if cfg.OIDC.SigningPrivateKeyFile == "" || cfg.OIDC.SigningKeyID == "" {
		return errors.New("OIDC signing key configuration is missing")
	}
	switch strings.ToLower(cfg.OIDC.BrowserSessionCookieSameSite) {
	case "lax", "strict":
	case "none":
		if !cfg.OIDC.BrowserSessionCookieSecure {
			return errors.New("OIDC browser session cookie SameSite=None requires Secure=true")
		}
	default:
		return errors.New("OIDC browser session cookie SameSite must be Lax, Strict, or None")
	}

	return nil
}

func validateAbsoluteURL(name, value string) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%s must be an absolute URL", name)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s must use http or https", name)
	}
	return nil
}
