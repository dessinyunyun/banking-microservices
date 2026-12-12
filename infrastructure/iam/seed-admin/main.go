// Command seed-admin bootstraps the local IAM administrator explicitly.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

//go:embed seed.sql
var seedSQL string

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	passwordPath := os.Getenv("IAM_SEED_PASSWORD_FILE")
	if passwordPath == "" {
		passwordPath = "/run/secrets/iam_seed_password"
	}
	password, err := os.ReadFile(passwordPath)
	if err != nil {
		return errors.New("read seed password: run python scripts/setup.py first")
	}
	password = []byte(strings.TrimRight(string(password), "\r\n"))
	if len(password) < 12 || len(password) > 72 {
		return errors.New("seed password must contain 12 to 72 bytes")
	}
	dsn := os.Getenv("APP_DSN")
	if dsn == "" {
		return errors.New("APP_DSN is required")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return errors.New("invalid APP_DSN")
	}
	cfg.MultiStatements = true
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return errors.New("cannot open IAM database")
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return errors.New("cannot connect to IAM database; start infrastructure first")
	}
	defer conn.Close()
	var locked int
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK('banking-iam-seed-admin', 10)").Scan(&locked); err != nil || locked != 1 {
		return errors.New("cannot acquire IAM seed lock; retry after the other seed finishes")
	}
	defer func() {
		releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer releaseCancel()
		_, _ = conn.ExecContext(releaseCtx, "DO RELEASE_LOCK('banking-iam-seed-admin')")
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("cannot start seed transaction")
	}
	defer tx.Rollback()
	var editorID string
	err = tx.QueryRowContext(ctx, `SELECT r.id FROM oidc_client_role r
		JOIN oidc_client c ON c.id = r.oidc_client_id
		WHERE c.client_id = 'banking-frontend' AND c.is_active = TRUE AND c.deleted_at IS NULL
		AND r.name = 'example_editor' AND r.is_active = TRUE AND r.deleted_at IS NULL`).Scan(&editorID)
	if err != nil {
		return errors.New("active banking-frontend/example_editor required; run IAM migrations and iam-register first")
	}
	var userID string
	var deleted sql.NullTime
	err = tx.QueryRowContext(ctx, "SELECT id, deleted_at FROM user WHERE username = 'superadmin' FOR UPDATE").Scan(&userID, &deleted)
	created := errors.Is(err, sql.ErrNoRows)
	if err != nil && !created {
		return errors.New("cannot read seed user; check IAM migrations")
	}
	if deleted.Valid {
		return errors.New("superadmin is soft-deleted; restore the account explicitly before seeding")
	}
	if created {
		hash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
		if err != nil {
			return errors.New("cannot hash seed password")
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO user (id, username, password, email) VALUES (UUID(), 'superadmin', ?, 'admin@example.com')", string(hash))
		if err != nil {
			return errors.New("cannot create seed user")
		}
	}
	if _, err := tx.ExecContext(ctx, seedSQL); err != nil {
		return errors.New("cannot seed IAM roles and permissions; transaction rolled back, check schema and conflicting records")
	}
	var assignments int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_has_oidc_client_role a
		JOIN user u ON u.id = a.user_id
		WHERE u.username = 'superadmin' AND a.oidc_client_role_id = ? AND a.deleted_at IS NULL`, editorID).Scan(&assignments)
	if err != nil || assignments != 1 {
		return errors.New("editor assignment is missing or revoked; resolve it explicitly before seeding")
	}
	if err := tx.Commit(); err != nil {
		return errors.New("cannot commit seed transaction")
	}
	if created {
		fmt.Println("Created superadmin. See the seed password file for this environment.")
	} else {
		fmt.Println("Existing superadmin preserved; password and profile were not changed.")
	}
	fmt.Println("IAM super_admin and application example_editor assigned. example_viewer is available.")
	return nil
}
