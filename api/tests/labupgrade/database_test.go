package labupgrade

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testSchema struct {
	t    *testing.T
	name string
}

func newSchema(t *testing.T) testSchema {
	t.Helper()
	if os.Getenv("MEDICA_TEST_POSTGRES") != "1" {
		t.Skip("set MEDICA_TEST_POSTGRES=1 and PG* for a disposable database")
	}
	lab := testSchema{t: t, name: fmt.Sprintf("lab_upgrade_%d", time.Now().UnixNano())}
	lab.run("-c", "CREATE SCHEMA "+lab.name)
	t.Cleanup(func() { lab.run("-c", "DROP SCHEMA "+lab.name+" CASCADE") })
	return lab
}

func newLab(t *testing.T) testSchema {
	t.Helper()
	lab := newSchema(t)
	lab.run("-f", filepath.Join("testdata", "lab_schema.sql"), "-f", filepath.Join("testdata", "history.sql"))
	return lab
}

func (lab testSchema) psql(args ...string) *exec.Cmd {
	options := []string{"-X", "-qAt", "-v", "ON_ERROR_STOP=1"}
	cmd := exec.Command("psql", append(options, args...)...)
	cmd.Env = append(os.Environ(), "PGOPTIONS=-c search_path="+lab.name)
	return cmd
}

func (lab testSchema) run(args ...string) string {
	lab.t.Helper()
	output, err := lab.psql(args...).Output()
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			lab.t.Fatalf("psql: %v: %s", err, failure.Stderr)
		}
		lab.t.Fatal(err)
	}
	return strings.TrimSpace(string(output))
}

func (lab testSchema) requireFailure(expected string, args ...string) string {
	lab.t.Helper()
	output, err := lab.psql(args...).CombinedOutput()
	if err == nil || !strings.Contains(string(output), expected) {
		lab.t.Fatalf("expected psql failure containing %q, got %v: %s", expected, err, output)
	}
	return string(output)
}

func (lab testSchema) requireValue(query, expected string) {
	lab.t.Helper()
	if actual := lab.run("-c", query); actual != expected {
		lab.t.Fatalf("%s: got %q, want %q", query, actual, expected)
	}
}

func (lab testSchema) history() map[string]string {
	lab.t.Helper()
	rows := make(map[string]string)
	for _, table := range []string{"specialty", "doctor", "patient", "diagnosis", "appointment", "appointment_diagnosis", "prescription"} {
		rows[table] = lab.run("-c", "SELECT to_jsonb(row) FROM "+table+" AS row ORDER BY to_jsonb(row)")
	}
	return rows
}

func (lab testSchema) requireHistory(before map[string]string) {
	lab.t.Helper()
	after := lab.history()
	for table, rows := range before {
		if after[table] != rows {
			lab.t.Fatalf("history changed in %s: before %s, after %s", table, rows, after[table])
		}
	}
}
