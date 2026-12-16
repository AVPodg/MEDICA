package migration

import (
	"cmp"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type File struct {
	Version int64
	Name    string
}

func List(directory string) ([]File, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}

	var files []File
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		version, err := parseVersion(name)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Version: version, Name: name})
	}

	slices.SortFunc(files, func(a, b File) int {
		return cmp.Compare(a.Version, b.Version)
	})
	for index := 1; index < len(files); index++ {
		previous, current := files[index-1], files[index]
		if previous.Version == current.Version {
			return nil, fmt.Errorf("duplicate version %d: %s and %s", current.Version, previous.Name, current.Name)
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

func withoutTransactionWrapper(script string) string {
	script = strings.TrimSpace(script)
	if openingBegin.MatchString(script) && closingCommit.MatchString(script) {
		script = openingBegin.ReplaceAllString(script, "")
		script = closingCommit.ReplaceAllString(script, "")
	}
	return script
}
