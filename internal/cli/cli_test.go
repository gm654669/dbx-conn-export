package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dbx-conn-export/internal/testutil"
)

func runCLI(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func connByName(t *testing.T, doc map[string]any, name string) map[string]any {
	t.Helper()
	conns, ok := doc["connections"].([]any)
	if !ok {
		t.Fatalf("connections not an array: %T", doc["connections"])
	}
	for _, c := range conns {
		m, ok := c.(map[string]any)
		if !ok {
			t.Fatalf("connection not an object: %T", c)
		}
		if m["name"] == name {
			return m
		}
	}
	t.Fatalf("connection %q not found", name)
	return nil
}

func TestExportMasked(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFixture(t, dir)

	code, out, _ := runCLI(t, "", "--dbx-dir", dir)
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["masked"] != true {
		t.Fatalf("masked = %v, want true", doc["masked"])
	}
	if doc["connection_count"] != float64(2) {
		t.Fatalf("connection_count = %v, want 2", doc["connection_count"])
	}
	c := connByName(t, doc, "prod-orders")
	if c["password"] != "******" {
		t.Fatalf("password = %v, want ******", c["password"])
	}
	if got := c["connection_string"].(string); strings.Contains(got, "123456") {
		t.Fatalf("connection_string leaked plaintext password: %s", got)
	}
}

func TestExportPlain(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFixture(t, dir)

	code, out, errout := runCLI(t, "", "--dbx-dir", dir, "--plain")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["masked"] != false {
		t.Fatalf("masked = %v, want false", doc["masked"])
	}
	c := connByName(t, doc, "prod-orders")
	if c["password"] != "123456" {
		t.Fatalf("password = %v, want 123456", c["password"])
	}
	if !strings.Contains(errout, "warning") {
		t.Fatalf("expected plaintext warning on stderr, got %q", errout)
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFixture(t, dir)

	code, out, _ := runCLI(t, "", "--dbx-dir", dir, "list")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if !strings.Contains(out, "prod-orders") || !strings.Contains(out, "oracle") {
		t.Fatalf("list output missing connections: %q", out)
	}
	if !strings.Contains(out, "local-sqlite") {
		t.Fatalf("list output missing file-based connection: %q", out)
	}
}

func TestExportToFile(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFixture(t, dir)
	outFile := filepath.Join(t.TempDir(), "out.json")

	code, out, _ := runCLI(t, "", "--dbx-dir", dir, "--out", outFile)
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if out != "" {
		t.Fatalf("stdout should be empty when --out is used, got %q", out)
	}
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid JSON in file: %v", err)
	}
	if doc["connection_count"] != float64(2) {
		t.Fatalf("connection_count = %v, want 2", doc["connection_count"])
	}
}

func TestNotFoundNonInteractive(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("PROGRAMFILES", t.TempDir())
	t.Setenv("ProgramFiles(x86)", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	t.Setenv("SystemDrive", "Z:")

	code, _, errout := runCLI(t, "", "--no-process", "--non-interactive")
	if code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if !strings.Contains(errout, "dbx.db") {
		t.Fatalf("stderr should mention dbx.db, got %q", errout)
	}
}

func TestInteractivePrompt(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFixture(t, dir)

	t.Setenv("AppData", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("PROGRAMFILES", t.TempDir())
	t.Setenv("ProgramFiles(x86)", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	t.Setenv("SystemDrive", "Z:")

	code, out, _ := runCLI(t, dir+"\n", "--no-process", "export")
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["connection_count"] != float64(2) {
		t.Fatalf("connection_count = %v, want 2", doc["connection_count"])
	}
}

func TestUnknownSubcommand(t *testing.T) {
	code, _, _ := runCLI(t, "", "frobnicate")
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
}
