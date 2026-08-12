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

// TestExportFlagsAroundSubcommand guards against the two-phase flag parsing
// losing flags that appear before the subcommand (flag registration rewrites
// defaults). See docs/design.md CLI section.
func TestExportFlagsAroundSubcommand(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFixture(t, dir)
	outFile := filepath.Join(t.TempDir(), "out.json")

	var out, errb bytes.Buffer
	code := Run([]string{"--dbx-dir", dir, "export", "--out", outFile}, strings.NewReader(""), &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if strings.Contains(errb.String(), "process") {
		t.Fatalf("expected fixture via --dbx-dir, got process discovery: %s", errb.String())
	}
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["connection_count"] != float64(2) {
		t.Fatalf("connection_count = %v, want 2 (fixture), got: %s", doc["connection_count"], errb.String())
	}
}
