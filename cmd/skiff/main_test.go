package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain lets the test binary run as skiff itself.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_SKIFF") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestJSONWarnsAboutDuplicates(t *testing.T) {
	const obj = "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: web}\n"
	path := filepath.Join(t.TempDir(), "twice.yaml")
	if err := os.WriteFile(path, []byte(obj+"---\n"+obj), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], path, path)
	cmd.Env = append(os.Environ(), "RUN_SKIFF=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("skiff failed: %v\n%s", err, stderr.String())
	}
	if !json.Valid(stdout.Bytes()) {
		t.Errorf("stdout is not only JSON:\n%s", stdout.String())
	}
	if got := strings.Count(stderr.String(), "more than once"); got != 2 {
		t.Errorf("got %d warnings, want one per side:\n%s", got, stderr.String())
	}
}
