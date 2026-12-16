package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

func requestJSON(t *testing.T, method, path, body string, status int) map[string]any {
	t.Helper()
	base := os.Getenv("MEDICA_TEST_API_URL")
	if base == "" {
		t.Skip("use the isolated HTTP fixture runner")
	}
	req, err := http.NewRequest(method, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != status {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, res.StatusCode, data, status)
	}
	if status == 204 {
		if len(data) != 0 {
			t.Fatal("unexpected response body")
		}
		return nil
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil || result == nil {
		t.Fatalf("invalid response %s: %v", data, err)
	}
	return result
}
