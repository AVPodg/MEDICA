package db

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func command(ctx context.Context, module, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, "go", append([]string{"-C", module, "run", "./" + name}, args...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, output)
	}
	return nil
}

func writeMigration(t *testing.T, directory, filename, sql string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, filename), []byte(sql), 0600); err != nil {
		t.Fatal(err)
	}
}

func runHistory(t *testing.T, ctx context.Context, migrations string) error {
	t.Helper()
	out := t.TempDir()
	err := command(ctx, "../../../db", "history", "-migrations", migrations, "-out", out)
	log, readErr := os.ReadFile(filepath.Join(out, "history.log"))
	if readErr != nil || len(log) == 0 {
		t.Fatal("missing history log", readErr)
	}
	if err == nil && !strings.Contains(string(log), "Обновление зафиксировано") {
		t.Fatal(string(log))
	}
	return err
}
