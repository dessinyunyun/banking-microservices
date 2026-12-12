package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/dessinyunyun/banking-microservices/services/example-service-a/config"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	mysqldriver "github.com/go-sql-driver/mysql"
	migrater "github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const defaultSeedPath = "./db/seed/examples.sql"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) < 3 {
		return usageError()
	}

	return withManagedLogger(
		func() (log.Logger, func() error, error) { return zaplog.Open() },
		func(logger log.Logger) error { return runApplication(ctx, args, logger) },
	)
}

func runApplication(ctx context.Context, args []string, logger log.Logger) error {
	cfg, err := config.Load(ctx, args[2], logger)
	if err != nil {
		return err
	}

	switch args[1] {
	case "migrate":
		if len(args) < 4 {
			return usageError()
		}
		argument := ""
		if len(args) >= 5 {
			argument = args[4]
		}
		return migrate(ctx, cfg, logger, args[3], argument)
	case "seed":
		seedPath := defaultSeedPath
		if len(args) >= 4 {
			seedPath = args[3]
		}
		return seed(ctx, cfg, logger, seedPath)
	default:
		return usageError()
	}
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

func usageError() error {
	return errors.New("usage: admin migrate <config> <up|down|drop|force> [steps|version] OR admin seed <config> [sql-file]")
}

type sqlDatabaseOpener func(driverName, dataSourceName string) (*sql.DB, error)

type migrationRunner interface {
	Steps(int) error
	Up() error
	Drop() error
	Force(int) error
}

func migrate(ctx context.Context, cfg *config.Config, logger log.Logger, action, argument string) error {
	return migrateWith(ctx, cfg, logger, action, argument, sql.Open)
}

func migrateWith(
	ctx context.Context,
	cfg *config.Config,
	logger log.Logger,
	action string,
	argument string,
	open sqlDatabaseOpener,
) error {
	db, err := openDatabase(ctx, cfg.DB.DSN, open)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("initialize migration: %w", err)
	}

	// golang-migrate v4.19 does not accept a context when constructing its
	// MySQL driver or executing a migration. The surrounding checks preserve
	// cancellation at the boundary without running the operation in a detached
	// goroutine.
	driver, err := migratemysql.WithInstance(db, &migratemysql.Config{})
	if err != nil {
		return fmt.Errorf("create migration driver: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("initialize migration: %w", err)
	}
	migration, err := migrater.NewWithDatabaseInstance("file://db/migration", "mysql", driver)
	if err != nil {
		return fmt.Errorf("create migration instance: %w", err)
	}
	defer migration.Close()

	err = executeMigration(ctx, migration, action, argument)
	if err != nil && !errors.Is(err, migrater.ErrNoChange) {
		return fmt.Errorf("migrate %s: %w", action, err)
	}
	logger.Info("migration completed",
		log.String("event", "migration_completed"),
		log.String("component", "admin"),
		log.String("operation", action),
	)
	return nil
}

func executeMigration(ctx context.Context, migration migrationRunner, action, argument string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var err error
	switch action {
	case "up":
		var steps int
		steps, err = optionalPositiveInt(argument)
		if err != nil {
			return err
		}
		if steps > 0 {
			err = migration.Steps(steps)
		} else {
			err = migration.Up()
		}
	case "down":
		var steps int
		steps, err = optionalPositiveInt(argument)
		if err != nil {
			return err
		}
		if steps == 0 {
			steps = 1
		}
		err = migration.Steps(-steps)
	case "drop":
		err = migration.Drop()
	case "force":
		if argument == "" {
			return errors.New("force requires a migration version")
		}
		version, parseErr := strconv.Atoi(argument)
		if parseErr != nil {
			return fmt.Errorf("invalid migration version %q: %w", argument, parseErr)
		}
		err = migration.Force(version)
	default:
		return fmt.Errorf("unsupported migration action %q", action)
	}

	if err != nil && !errors.Is(err, migrater.ErrNoChange) {
		return err
	}
	if contextErr := ctx.Err(); contextErr != nil {
		return contextErr
	}
	return err
}

func optionalPositiveInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	result, err := strconv.Atoi(value)
	if err != nil || result <= 0 {
		return 0, fmt.Errorf("steps must be a positive integer: %q", value)
	}
	return result, nil
}

func seed(ctx context.Context, cfg *config.Config, logger log.Logger, filename string) error {
	return seedWith(ctx, cfg, logger, filename, sql.Open)
}

func seedWith(
	ctx context.Context,
	cfg *config.Config,
	logger log.Logger,
	filename string,
	open sqlDatabaseOpener,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("read seed file %q: %w", filename, err)
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read seed file %q: %w", filename, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("read seed file %q: %w", filename, err)
	}

	db, err := openDatabase(ctx, cfg.DB.DSN, open)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, string(contents)); err != nil {
		return fmt.Errorf("execute seed file %q: %w", filename, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	logger.Info("seed completed",
		log.String("event", "seed_completed"),
		log.String("component", "admin"),
		log.String("operation", "seed"),
		log.String("seed_file", filename),
	)
	return nil
}

func openDatabase(ctx context.Context, dsn string, open sqlDatabaseOpener) (*sql.DB, error) {
	dsn, err := config.NormalizeMySQLDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("configure database: %w", err)
	}
	driverConfig, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("configure admin database: %w", err)
	}
	// Admin SQL includes versioned multi-statement migrations and seed files.
	// Enable it at this explicit admin boundary; ordinary server/default DSNs
	// do not need or enable it.
	driverConfig.MultiStatements = true
	dsn = driverConfig.FormatDSN()

	db, err := open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}
