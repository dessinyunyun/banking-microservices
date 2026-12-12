package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/cmd/server"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/config"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/iamtoken"
	"github.com/dessinyunyun/banking-microservices/services/example-service-a/pkg/telemetry"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var configPath = flag.String("config", "./config/example.yaml", "path to the config file")

const startupDatabaseTimeout = 10 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "application stopped: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	flag.Parse()
	return withManagedLogger(
		func() (log.Logger, func() error, error) { return zaplog.Open() },
		func(logger log.Logger) error { return runApplication(ctx, logger) },
	)
}

func runApplication(ctx context.Context, logger log.Logger) (result error) {
	cfg, err := config.Load(ctx, *configPath, logger)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	tracerProvider, err := telemetry.NewTracerProvider(ctx, cfg.Telemetry)
	if err != nil {
		return fmt.Errorf("initialize telemetry: %w", err)
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := tracerProvider.Shutdown(shutdownCtx); err != nil {
			shutdownErr := fmt.Errorf("shutdown telemetry: %w", err)

			if result == nil {
				result = shutdownErr
			} else {
				result = errors.Join(result, shutdownErr)
			}
		}
	}()

	// Limit the initial database connection without shortening the server lifetime.
	startupCtx, cancelStartup := newStartupContext(ctx)
	db, err := openDatabase(startupCtx, cfg)
	cancelStartup()
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	tokenVerifier := iamtoken.NewVerifier(cfg.Auth, nil)
	app := server.Routing(cfg, db, logger, tokenVerifier)
	return server.Start(ctx, cfg, app, logger)
}

func newStartupContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, startupDatabaseTimeout)
}

func withManagedLogger(
	open func() (log.Logger, func() error, error),
	application func(log.Logger) error,
) (result error) {
	logger, cleanup, err := open()
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	defer func() {
		result = combineLoggerCleanupError(result, cleanup())
	}()

	return application(logger)
}

func combineLoggerCleanupError(primary, cleanup error) error {
	if cleanup == nil {
		return primary
	}

	cleanup = fmt.Errorf("synchronize logger: %w", cleanup)
	if primary == nil {
		return cleanup
	}
	return errors.Join(primary, cleanup)
}

type sqlDatabaseOpener func(driverName, dataSourceName string) (*sql.DB, error)

func openDatabase(ctx context.Context, cfg *config.Config) (*gorm.DB, error) {
	return openDatabaseWith(ctx, cfg, sql.Open)
}

func openDatabaseWith(ctx context.Context, cfg *config.Config, open sqlDatabaseOpener) (*gorm.DB, error) {
	dsn, err := config.NormalizeMySQLDSN(cfg.DB.DSN)
	if err != nil {
		return nil, fmt.Errorf("configure database: %w", err)
	}

	sqlDB, err := open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	dialector := mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	})
	db, err := gorm.Open(dialector, databaseGORMConfig())
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return db, nil
}

func databaseGORMConfig() *gorm.Config {
	return &gorm.Config{
		Logger:               gormlogger.Discard,
		DisableAutomaticPing: true,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}
}
