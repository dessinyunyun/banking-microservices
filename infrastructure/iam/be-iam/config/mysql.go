package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const mysqlUTCSessionTimeZone = "'+00:00'"

// NormalizeMySQLDSN applies the application's UTC instant policy to a MySQL
// connection configuration. ParseTime and Loc control driver-side conversion,
// while time_zone is a MySQL system-variable parameter that initializes every
// new pooled connection with a UTC session.
func NormalizeMySQLDSN(dsn string) (string, error) {
	driverConfig, err := mysql.ParseDSN(dsn)
	if err != nil {
		return "", fmt.Errorf("parse MySQL DSN: %w", err)
	}

	driverConfig.ParseTime = true
	driverConfig.Loc = time.UTC
	if driverConfig.Params == nil {
		driverConfig.Params = make(map[string]string)
	}
	for parameter := range driverConfig.Params {
		if strings.EqualFold(parameter, "time_zone") {
			delete(driverConfig.Params, parameter)
		}
	}
	driverConfig.Params["time_zone"] = mysqlUTCSessionTimeZone

	return driverConfig.FormatDSN(), nil
}
