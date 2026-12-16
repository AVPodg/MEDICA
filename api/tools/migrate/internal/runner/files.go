package runner

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type migrationFile struct {
	version int64
	name    string
}

func listMigrationFiles(directory string) ([]migrationFile, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}

	var files []migrationFile
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		version, err := parseVersion(name)
		if err != nil {
			return nil, err
		}
		files = append(files, migrationFile{version: version, name: name})
	}

	slices.SortFunc(files, func(a, b migrationFile) int {
		return cmp.Compare(a.version, b.version)
	})
	for index := 1; index < len(files); index++ {
		previous, current := files[index-1], files[index]
		if previous.version == current.version {
			return nil, fmt.Errorf("duplicate version %d: %s and %s", current.version, previous.name, current.name)
		}
	}
	return files, nil
}

func parseVersion(filename string) (int64, error) {
	stem := strings.TrimSuffix(filename, ".up.sql")
	number, description, _ := strings.Cut(stem, "_")
	version, err := strconv.ParseUint(number, 10, 63)
	if err != nil || description == "" {
		return 0, fmt.Errorf("invalid migration filename %q: expected <number>_<description>.up.sql", filename)
	}
	return int64(version), nil
}

var (
	openingBegin  = regexp.MustCompile(`(?i)^BEGIN\s*;\s*`)
	closingCommit = regexp.MustCompile(`(?i)\bCOMMIT\s*;$`)
)

func readMigrationSQL(directory, filename string) (string, error) {
	content, err := os.ReadFile(filepath.Join(directory, filename))
	if err != nil {
		return "", err
	}
	return withoutTransactionWrapper(string(content)), nil
}

func withoutTransactionWrapper(script string) string {
	script = strings.TrimSpace(script)
	if openingBegin.MatchString(script) && closingCommit.MatchString(script) {
		script = openingBegin.ReplaceAllString(script, "")
		script = closingCommit.ReplaceAllString(script, "")
	}
	return script
}
