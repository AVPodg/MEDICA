package main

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
		version, err := parseMigrationVersion(name)
		if err != nil {
			return nil, err
		}
		files = append(files, migrationFile{version: version, name: name})
	}

	slices.SortFunc(files, func(first, second migrationFile) int {
		return cmp.Compare(first.version, second.version)
	})
	for index := 1; index < len(files); index++ {
		previous, current := files[index-1], files[index]
		if previous.version == current.version {
			return nil, fmt.Errorf("duplicate version %d: %s and %s", current.version, previous.name, current.name)
		}
	}
	return files, nil
}

func parseMigrationVersion(filename string) (int64, error) {
	stem := strings.TrimSuffix(filename, ".up.sql")
	number, description, _ := strings.Cut(stem, "_")
	version, err := strconv.ParseUint(number, 10, 63)
	if err != nil || description == "" {
		return 0, fmt.Errorf("invalid migration filename %q: expected <number>_<description>.up.sql", filename)
	}
	return int64(version), nil
}

var (
	beginStatement  = regexp.MustCompile(`(?i)^BEGIN\s*;\s*`)
	commitStatement = regexp.MustCompile(`(?i)\bCOMMIT\s*;$`)
)

func readMigrationSQL(directory, filename string) (string, error) {
	content, err := os.ReadFile(filepath.Join(directory, filename))
	if err != nil {
		return "", err
	}
	return stripOuterTransaction(string(content)), nil
}

func stripOuterTransaction(script string) string {
	script = strings.TrimSpace(script)
	begin := beginStatement.FindStringIndex(script)
	commit := commitStatement.FindStringIndex(script)
	if begin == nil || commit == nil {
		return script
	}
	return script[begin[1]:commit[0]]
}
