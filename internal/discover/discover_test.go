package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDBFile(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "dbx.db")
	if err := os.WriteFile(db, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got, err := ResolveDBFile(db); err != nil || got != db {
		t.Fatalf("file path: got %q, err %v", got, err)
	}
	if got, err := ResolveDBFile(dir); err != nil || got != db {
		t.Fatalf("dir path: got %q, err %v", got, err)
	}
	if _, err := ResolveDBFile(filepath.Join(dir, "missing.db")); err == nil {
		t.Fatal("missing file should error")
	}
	empty := filepath.Join(t.TempDir(), "empty")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveDBFile(empty); err == nil {
		t.Fatal("dir without dbx.db should error")
	}
}

func TestFindExplicitAndEnv(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "dbx.db")
	if err := os.WriteFile(db, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	r, err := Find(Options{ExplicitPath: dir})
	if err != nil || r.Path != db || r.Method != "explicit" {
		t.Fatalf("explicit dir: %+v, err %v", r, err)
	}
	r, err = Find(Options{DataDirEnv: dir})
	if err != nil || r.Path != db || r.Method != "env" {
		t.Fatalf("env: %+v, err %v", r, err)
	}
	if _, err := Find(Options{ExplicitPath: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("bad explicit path should error")
	}
}

func TestFindStandardPaths(t *testing.T) {
	appData := t.TempDir()
	dbDir := filepath.Join(appData, "com.dbx.app")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(dbDir, "dbx.db")
	if err := os.WriteFile(db, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AppData", appData)
	t.Setenv("LOCALAPPDATA", filepath.Join(t.TempDir(), "local"))

	r, err := Find(Options{NoProcess: true})
	if err != nil || r.Path != db || r.Method != "standard" {
		t.Fatalf("standard: %+v, err %v", r, err)
	}
}

func TestFindNotFound(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("PROGRAMFILES", t.TempDir())
	t.Setenv("ProgramFiles(x86)", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	t.Setenv("SystemDrive", "Z:")

	if _, err := Find(Options{NoProcess: true}); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
