package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeMigration(t *testing.T, directory, filename, sql string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, filename), []byte(sql), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestListMigrationFilesOrdersUpFilesByVersion(t *testing.T) {
	directory := t.TempDir()
	writeMigration(t, directory, "10_second.up.sql", "")
	writeMigration(t, directory, "2_first.up.sql", "")
	writeMigration(t, directory, "2_first.down.sql", "")

	files, err := listMigrationFiles(directory)
	if err != nil {
		t.Fatal(err)
	}
	want := []migrationFile{
		{version: 2, name: "2_first.up.sql"},
		{version: 10, name: "10_second.up.sql"},
	}
	if !slices.Equal(files, want) {
		t.Fatalf("got %v, want %v", files, want)
	}
}

func TestListMigrationFilesRejectsDuplicateVersions(t *testing.T) {
	directory := t.TempDir()
	writeMigration(t, directory, "2_first.up.sql", "")
	writeMigration(t, directory, "002_duplicate.up.sql", "")

	_, err := listMigrationFiles(directory)
	if err == nil || !strings.Contains(err.Error(), "duplicate version 2") {
		t.Fatalf("expected duplicate version 2, got %v", err)
	}
}
