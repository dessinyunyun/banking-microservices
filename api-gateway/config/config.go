package config

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	log "github.com/dessinyunyun/go-common/logging"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Server    *Server         `yaml:"server,omitempty"`
	Gateway   *Gateway        `yaml:"gateway,omitempty"`
	App       *App            `yaml:"app,omitempty"`
	Auth      *ResourceServer `yaml:"resource_server,omitempty"`
	Telemetry *Telemetry      `yaml:"telemetry,omitempty"`
}

type Gateway struct {
	NoteHTTPURL     string `yaml:"note_http_url"`
	ItemGRPCAddress string `yaml:"item_grpc_address"`
	ItemHTTPURL     string `yaml:"item_http_url"`
	NoteGRPCAddress string `yaml:"note_grpc_address"`
	TimeoutSeconds  int    `yaml:"timeout_seconds"`
}

type Server struct {
	Port           string   `yaml:"port,omitempty"`
	AllowedOrigins []string `yaml:"allowed_origins,omitempty"`
}

type App struct {
	Name    string `yaml:"name,omitempty"`
	Version string `yaml:"version,omitempty"`
}

type Telemetry struct {
	Enabled      bool   `yaml:"enabled,omitempty"`
	ServiceName  string `yaml:"service_name,omitempty"`
	OTLPEndpoint string `yaml:"otlp_endpoint,omitempty"`
}

type ResourceServer struct {
	Issuer   string `yaml:"issuer,omitempty"`
	Audience string `yaml:"audience,omitempty"`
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

	logger.Info("loading configuration",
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
	if err := applyEnvironment(cfg); err != nil {
		return nil, err
	}
	applyDerivedDefaults(cfg)
	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Gateway == nil {
		cfg.Gateway = &Gateway{}
	}
	if cfg.Gateway.ItemHTTPURL == "" {
		cfg.Gateway.ItemHTTPURL = "http://localhost:8082"
	}
	if cfg.Gateway.NoteGRPCAddress == "" {
		cfg.Gateway.NoteGRPCAddress = "localhost:50052"
	}
	if cfg.Gateway.TimeoutSeconds == 0 {
		cfg.Gateway.TimeoutSeconds = 10
	}
	if cfg.Gateway.NoteHTTPURL == "" {
		cfg.Gateway.NoteHTTPURL = "http://localhost:8083"
	}
	if cfg.Gateway.ItemGRPCAddress == "" {
		cfg.Gateway.ItemGRPCAddress = "localhost:50051"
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
	if cfg.App == nil {
		cfg.App = new(App)
	}
	if cfg.App.Name == "" {
		cfg.App.Name = "API Gateway"
	}
	if cfg.App.Version == "" {
		cfg.App.Version = "0.1.0"
	}
	if cfg.Auth == nil {
		cfg.Auth = new(ResourceServer)
	}
	if cfg.Auth.Issuer == "" {
		cfg.Auth.Issuer = "http://iam.localhost:8081"
	}
	cfg.Auth.Issuer = strings.TrimRight(cfg.Auth.Issuer, "/")
	if cfg.Auth.Audience == "" {
		cfg.Auth.Audience = "banking-api"
	}
	if cfg.Telemetry == nil {
		cfg.Telemetry = new(Telemetry)
	}
	if cfg.Telemetry.OTLPEndpoint == "" {
		cfg.Telemetry.OTLPEndpoint = "localhost:4318"
	}
}

func applyEnvironment(cfg *Config) error {
	if v := os.Getenv("APP_NOTE_HTTP_URL"); v != "" {
		cfg.Gateway.NoteHTTPURL = v
	}
	if v := os.Getenv("APP_ITEM_GRPC_ADDRESS"); v != "" {
		cfg.Gateway.ItemGRPCAddress = v
	}

	if value := os.Getenv("APP_ITEM_HTTP_URL"); value != "" {
		cfg.Gateway.ItemHTTPURL = value
	}
	if value := os.Getenv("APP_NOTE_GRPC_ADDRESS"); value != "" {
		cfg.Gateway.NoteGRPCAddress = value
	}
	if value := os.Getenv("APP_ALLOWED_ORIGINS"); value != "" {
		cfg.Server.AllowedOrigins = strings.Split(value, ",")
	}
	if value := os.Getenv("APP_REQUEST_TIMEOUT_SECONDS"); value != "" {
		seconds, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse request timeout: %w", err)
		}
		cfg.Gateway.TimeoutSeconds = seconds
	}
	if value := os.Getenv("APP_PORT"); value != "" {
		cfg.Server.Port = value
	}
	if value := os.Getenv("APP_NAME"); value != "" {
		cfg.App.Name = value
	}
	if value := os.Getenv("APP_RESOURCE_SERVER_ISSUER"); value != "" {
		cfg.Auth.Issuer = strings.TrimRight(value, "/")
	}
	if value := os.Getenv("APP_RESOURCE_SERVER_AUDIENCE"); value != "" {
		cfg.Auth.Audience = value
	}
	if value := os.Getenv("APP_TELEMETRY_SERVICE_NAME"); value != "" {
		cfg.Telemetry.ServiceName = value
	}
	if value := os.Getenv("APP_OTLP_ENDPOINT"); value != "" {
		cfg.Telemetry.OTLPEndpoint = value
	}
	if value := os.Getenv("APP_TELEMETRY_ENABLED"); value != "" {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("parse APP_TELEMETRY_ENABLED: %w", err)
		}
		cfg.Telemetry.Enabled = enabled
	}
	return nil
}

func applyDerivedDefaults(cfg *Config) {
	if cfg.Telemetry.ServiceName == "" {
		cfg.Telemetry.ServiceName = cfg.App.Name
	}
}

func validate(cfg *Config) error {
	for _, endpoint := range []string{cfg.Gateway.ItemHTTPURL, cfg.Gateway.NoteHTTPURL} {
		upstream, err := url.Parse(endpoint)
		if err != nil || upstream.Host == "" || (upstream.Scheme != "http" && upstream.Scheme != "https") || upstream.User != nil || upstream.RawQuery != "" || upstream.Fragment != "" {
			return errors.New("invalid REST upstream URL")
		}
	}
	if cfg.Gateway.TimeoutSeconds < 1 || cfg.Gateway.TimeoutSeconds > 120 {
		return errors.New("request timeout must be 1..120 seconds")
	}
	if cfg.Server.Port == "" {
		return errors.New("server port is missing")
	}
	issuer, err := url.Parse(cfg.Auth.Issuer)
	if err != nil || !issuer.IsAbs() || issuer.Host == "" || (issuer.Scheme != "http" && issuer.Scheme != "https") {
		return errors.New("resource server issuer must be an absolute http or https URL")
	}
	if issuer.User != nil || issuer.RawQuery != "" || issuer.Fragment != "" {
		return errors.New("resource server issuer must not contain credentials, query, or fragment")
	}
	if strings.TrimSpace(cfg.Auth.Audience) == "" {
		return errors.New("resource server audience is missing")
	}
	if cfg.Telemetry.Enabled && cfg.Telemetry.ServiceName == "" {
		return errors.New("telemetry service name is missing")
	}
	if cfg.Telemetry.Enabled && cfg.Telemetry.OTLPEndpoint == "" {
		return errors.New("telemetry OTLP endpoint is missing")
	}
	return nil
}
