package config

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	log "github.com/dessinyunyun/go-common/logging"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Server    *Server         `yaml:"server,omitempty"`
	DB        *Database       `yaml:"database,omitempty"`
	App       *App            `yaml:"app,omitempty"`
	Auth      *ResourceServer `yaml:"resource_server,omitempty"`
	Telemetry *Telemetry      `yaml:"telemetry,omitempty"`
}

type Database struct {
	DSN string `yaml:"dsn,omitempty"`
}

type Server struct {
	HTTP *Transport `yaml:"http"`
	GRPC *Transport `yaml:"grpc"`
}
type Transport struct {
	Enabled bool   `yaml:"enabled"`
	Address string `yaml:"address"`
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
	if cfg.DB == nil {
		cfg.DB = new(Database)
	}
	if cfg.Server == nil {
		cfg.Server = new(Server)
	}
	if cfg.Server.HTTP == nil {
		cfg.Server.HTTP = &Transport{Enabled: true, Address: ":8080"}
	}
	if cfg.Server.GRPC == nil {
		cfg.Server.GRPC = &Transport{Enabled: true, Address: ":50051"}
	}
	if cfg.App == nil {
		cfg.App = new(App)
	}
	if cfg.App.Name == "" {
		cfg.App.Name = "example-service-b"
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
	for key, target := range map[string]*Transport{"APP_HTTP_ENABLED": cfg.Server.HTTP, "APP_GRPC_ENABLED": cfg.Server.GRPC} {
		if value, ok := os.LookupEnv(key); ok {
			enabled, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("parse %s: %w", key, err)
			}
			target.Enabled = enabled
		}
	}
	if value := os.Getenv("APP_HTTP_ADDRESS"); value != "" {
		cfg.Server.HTTP.Address = value
	}
	if value := os.Getenv("APP_GRPC_ADDRESS"); value != "" {
		cfg.Server.GRPC.Address = value
	}

	if value := os.Getenv("APP_DSN"); value != "" {
		cfg.DB.DSN = value
	}
	if value := os.Getenv("APP_PORT"); value != "" && os.Getenv("APP_HTTP_ADDRESS") == "" {
		cfg.Server.HTTP.Address = value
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
	if cfg.DB.DSN != "" {
		return nil
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")
	if dbUser == "" || dbPassword == "" || dbHost == "" || dbName == "" {
		return nil
	}
	cfg.DB.DSN = fmt.Sprintf(
		"%s:%s@tcp(%s:3306)/%s?parseTime=true",
		dbUser,
		dbPassword,
		dbHost,
		dbName,
	)
	return nil
}

func applyDerivedDefaults(cfg *Config) {
	if cfg.Telemetry.ServiceName == "" {
		cfg.Telemetry.ServiceName = cfg.App.Name
	}
}

func validate(cfg *Config) error {
	if cfg.DB.DSN == "" {
		return errors.New("database configuration is missing")
	}
	if !cfg.Server.HTTP.Enabled && !cfg.Server.GRPC.Enabled {
		return errors.New("at least one transport must be enabled")
	}
	for _, transport := range []*Transport{cfg.Server.HTTP, cfg.Server.GRPC} {
		if !transport.Enabled {
			continue
		}
		_, port, err := net.SplitHostPort(transport.Address)
		if err != nil {
			return errors.New("transport address must be host:port")
		}
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return errors.New("transport port must be 1..65535")
		}
	}
	if cfg.Server.HTTP.Enabled && cfg.Server.GRPC.Enabled && cfg.Server.HTTP.Address == cfg.Server.GRPC.Address {
		return errors.New("HTTP and gRPC addresses must differ")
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
