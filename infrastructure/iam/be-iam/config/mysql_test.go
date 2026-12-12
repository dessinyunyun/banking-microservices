package config

import (
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestNormalizeMySQLDSNEnforcesUTCDriverAndSessionSettings(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
	}{
		{
			name: "settings absent",
			dsn:  "starter:secret@tcp(localhost:3306)/starter?multiStatements=true",
		},
		{
			name: "conflicting settings and casing",
			dsn:  "starter:secret@tcp(localhost:3306)/starter?loc=Asia%2FJakarta&parseTime=false&TIME_ZONE=%27%2B08%3A00%27&time_zone=%27%2B07%3A00%27",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			normalized, err := NormalizeMySQLDSN(test.dsn)
			if err != nil {
				t.Fatalf("normalize MySQL DSN: %v", err)
			}

			driverConfig, err := mysql.ParseDSN(normalized)
			if err != nil {
				t.Fatalf("parse normalized MySQL DSN: %v", err)
			}
			if !driverConfig.ParseTime {
				t.Fatal("normalized DSN does not enable time parsing")
			}
			if driverConfig.Loc != time.UTC {
				t.Fatalf("normalized driver location = %v, want UTC", driverConfig.Loc)
			}
			if got := driverConfig.Params["time_zone"]; got != mysqlUTCSessionTimeZone {
				t.Fatalf("normalized session time_zone = %q, want %q", got, mysqlUTCSessionTimeZone)
			}
			for parameter := range driverConfig.Params {
				if strings.EqualFold(parameter, "time_zone") && parameter != "time_zone" {
					t.Fatalf("conflicting session timezone parameter was retained: %q", parameter)
				}
			}
			if !driverConfig.MultiStatements && test.name == "settings absent" {
				t.Fatal("normalization lost unrelated multiStatements setting")
			}

			normalizedAgain, err := NormalizeMySQLDSN(normalized)
			if err != nil {
				t.Fatalf("normalize an already-normalized DSN: %v", err)
			}
			if normalizedAgain != normalized {
				t.Fatalf("DSN normalization is not idempotent:\nfirst:  %s\nsecond: %s", normalized, normalizedAgain)
			}
		})
	}
}

func TestNormalizeMySQLDSNRejectsInvalidInput(t *testing.T) {
	const secret = "do-not-echo-this-password"
	_, err := NormalizeMySQLDSN("starter:" + secret + "@tcp(localhost:3306)")
	if err == nil {
		t.Fatal("invalid MySQL DSN was accepted")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("invalid-DSN error exposed credentials: %v", err)
	}
}
