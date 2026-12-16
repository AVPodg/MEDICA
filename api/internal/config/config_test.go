package config

import (
	"testing"
	"time"
)

func TestLoadRejectsInvalidSettings(t *testing.T) {
	for _, test := range []struct{ name, value string }{
		{"MEDICA_HTTP_ADDRESS", "localhost"}, {"MEDICA_HTTP_ADDRESS", ":70000"},
		{"MEDICA_DB_MAX_OPEN_CONNECTIONS", "0"}, {"MEDICA_HTTP_READ_TIMEOUT", "invalid"},
		{"MEDICA_HTTP_WRITE_TIMEOUT", "-1s"},
	} {
		t.Run(test.name+"="+test.value, func(t *testing.T) {
			clearSettings(t)
			t.Setenv(test.name, test.value)
			if _, err := Load(); err == nil {
				t.Fatal("invalid setting was accepted")
			}
		})
	}
}

func TestLoadAppliesConfiguredTimeoutAndPool(t *testing.T) {
	clearSettings(t)
	t.Setenv("MEDICA_HTTP_ADDRESS", "127.0.0.1:8080")
	t.Setenv("MEDICA_HTTP_READ_TIMEOUT", "2s")
	t.Setenv("MEDICA_DB_MAX_OPEN_CONNECTIONS", "8")
	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.HTTPAddress != "127.0.0.1:8080" || config.HTTPReadTimeout != 2*time.Second || config.DatabaseMaxOpenConnections != 8 {
		t.Fatal(config)
	}
}

func clearSettings(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"MEDICA_HTTP_ADDRESS", "MEDICA_REPORTS_DIR", "MEDICA_DATABASE_DSN", "MEDICA_DB_MAX_OPEN_CONNECTIONS",
		"MEDICA_HTTP_READ_TIMEOUT", "MEDICA_HTTP_WRITE_TIMEOUT", "MEDICA_HTTP_IDLE_TIMEOUT", "MEDICA_HTTP_READ_HEADER_TIMEOUT",
	} {
		t.Setenv(name, "")
	}
}
