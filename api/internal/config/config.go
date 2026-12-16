package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddress                string
	ReportsDirectory           string
	DatabaseDSN                string
	DatabaseMaxOpenConnections int
	HTTPReadTimeout            time.Duration
	HTTPWriteTimeout           time.Duration
	HTTPIdleTimeout            time.Duration
	HTTPReadHeaderTimeout      time.Duration
}

func Load() (Config, error) {
	result := Config{
		HTTPAddress: ":8000", ReportsDirectory: "../db/reports", DatabaseMaxOpenConnections: 5,
		HTTPReadTimeout: 10 * time.Second, HTTPWriteTimeout: 15 * time.Second,
		HTTPIdleTimeout: 60 * time.Second, HTTPReadHeaderTimeout: 5 * time.Second,
		DatabaseDSN: os.Getenv("MEDICA_DATABASE_DSN"),
	}
	if value := os.Getenv("MEDICA_HTTP_ADDRESS"); value != "" {
		result.HTTPAddress = value
	}
	if value := os.Getenv("MEDICA_REPORTS_DIR"); value != "" {
		result.ReportsDirectory = value
	}
	_, port, err := net.SplitHostPort(result.HTTPAddress)
	if err != nil {
		return Config{}, fmt.Errorf("MEDICA_HTTP_ADDRESS must be host:port")
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 0 || number > 65535 {
		return Config{}, fmt.Errorf("MEDICA_HTTP_ADDRESS contains an invalid port")
	}
	if strings.TrimSpace(result.ReportsDirectory) == "" {
		return Config{}, fmt.Errorf("MEDICA_REPORTS_DIR must be a directory")
	}
	if value := os.Getenv("MEDICA_DB_MAX_OPEN_CONNECTIONS"); value != "" {
		count, err := strconv.Atoi(value)
		if err != nil || count < 1 {
			return Config{}, fmt.Errorf("MEDICA_DB_MAX_OPEN_CONNECTIONS must be a positive integer")
		}
		result.DatabaseMaxOpenConnections = count
	}
	for _, setting := range []struct {
		name   string
		target *time.Duration
	}{
		{"MEDICA_HTTP_READ_TIMEOUT", &result.HTTPReadTimeout},
		{"MEDICA_HTTP_WRITE_TIMEOUT", &result.HTTPWriteTimeout},
		{"MEDICA_HTTP_IDLE_TIMEOUT", &result.HTTPIdleTimeout},
		{"MEDICA_HTTP_READ_HEADER_TIMEOUT", &result.HTTPReadHeaderTimeout},
	} {
		if value := os.Getenv(setting.name); value != "" {
			duration, err := time.ParseDuration(value)
			if err != nil || duration <= 0 {
				return Config{}, fmt.Errorf("%s must be a positive duration", setting.name)
			}
			*setting.target = duration
		}
	}
	return result, nil
}
