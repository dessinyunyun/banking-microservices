package main

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestContainerEntrypointDefaultIsRuntimeOnly(t *testing.T) {
	entrypoint := readDeploymentFile(t, "entrypoint.sh")

	for _, implicitAdminCommand := range []string{
		"./bin/admin migrate",
		"./bin/admin seed",
	} {
		if strings.Contains(entrypoint, implicitAdminCommand) {
			t.Fatalf("default entrypoint contains implicit admin command %q", implicitAdminCommand)
		}
	}
	if !strings.Contains(entrypoint, `exec "$@"`) {
		t.Fatal("entrypoint must allow an explicitly supplied one-shot admin command")
	}
	if !strings.Contains(entrypoint, `exec ./bin/server -config "${CONFIG_FILE}"`) {
		t.Fatal("entrypoint default must execute only the server")
	}
}

func TestServerBinarySourceDoesNotOwnSchemaMigration(t *testing.T) {
	serverMain := readDeploymentFile(t, "main.go")
	for _, forbidden := range []string{
		"AutoMigrate(",
		"admin migrate",
		"golang-migrate",
		"CREATE TABLE",
		"ALTER TABLE",
		"DROP TABLE",
	} {
		if strings.Contains(serverMain, forbidden) {
			t.Fatalf("ordinary server startup owns schema operation %q", forbidden)
		}
	}
	for _, expected := range []string{"config.Load(", "openDatabase(", "server.Routing(", "server.Start("} {
		if !strings.Contains(serverMain, expected) {
			t.Fatalf("ordinary server startup no longer contains runtime step %q", expected)
		}
	}
}

func TestComposeMigrationIsExplicitAndNotAServerDependency(t *testing.T) {
	type service struct {
		Profiles    []string          `yaml:"profiles"`
		Restart     string            `yaml:"restart"`
		Command     []string          `yaml:"command"`
		Environment map[string]string `yaml:"environment"`
		DependsOn   map[string]any    `yaml:"depends_on"`
	}
	var compose struct {
		Services map[string]service `yaml:"services"`
	}
	if err := yaml.Unmarshal([]byte(readDeploymentFile(t, "../docker-compose.yml")), &compose); err != nil {
		t.Fatalf("parse docker-compose.yml: %v", err)
	}

	server, ok := compose.Services["server"]
	if !ok {
		t.Fatal("ordinary server service is missing")
	}
	if len(server.Command) != 0 {
		t.Fatalf("server command = %v, want the runtime-only entrypoint default", server.Command)
	}
	if _, exists := server.Environment["RUN_SEED"]; exists {
		t.Fatal("ordinary server service must not own seed execution")
	}
	if strings.Contains(strings.ToLower(server.Environment["APP_DSN"]), "multistatements") {
		t.Fatal("ordinary server connection must not receive admin multi-statement capability")
	}
	if _, exists := server.DependsOn["migrate"]; exists {
		t.Fatal("server startup must not depend on a migration service")
	}

	migrate, ok := compose.Services["migrate"]
	if !ok {
		t.Fatal("one-shot migration service is missing")
	}
	if !reflect.DeepEqual(migrate.Profiles, []string{"admin"}) {
		t.Fatalf("migration profiles = %v, want explicit admin profile", migrate.Profiles)
	}
	if migrate.Restart != "no" {
		t.Fatalf("migration restart policy = %q, want no", migrate.Restart)
	}
	wantCommand := []string{"./bin/admin", "migrate", "/app/config/docker.yaml", "up"}
	if !reflect.DeepEqual(migrate.Command, wantCommand) {
		t.Fatalf("migration command = %v, want %v", migrate.Command, wantCommand)
	}

	seed, ok := compose.Services["seed"]
	if !ok {
		t.Fatal("explicit one-shot development seed service is missing")
	}
	if !reflect.DeepEqual(seed.Profiles, []string{"admin"}) || seed.Restart != "no" {
		t.Fatalf("seed service must be explicit and one-shot: profiles=%v restart=%q", seed.Profiles, seed.Restart)
	}
	wantSeedCommand := []string{"./bin/admin", "seed", "/app/config/docker.yaml", "/app/db/seed/init.sql"}
	if !reflect.DeepEqual(seed.Command, wantSeedCommand) {
		t.Fatalf("seed command = %v, want %v", seed.Command, wantSeedCommand)
	}
}

func TestSampleEnvironmentCannotEnableImplicitMigrationOrSeed(t *testing.T) {
	sample := readDeploymentFile(t, "../sample.env")
	for _, control := range []string{"RUN_MIGRATIONS", "RUN_SEED"} {
		if strings.Contains(sample, control) {
			t.Fatalf("sample environment contains implicit startup control %q", control)
		}
	}
}

func readDeploymentFile(t *testing.T, filename string) string {
	t.Helper()
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("read %s: %v", filename, err)
	}
	return string(contents)
}
