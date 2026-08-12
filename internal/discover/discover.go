// Package discover locates the dbx SQLite data file (dbx.db) using a
// prioritized chain: explicit path, environment variable, running DBX.exe
// process, portable-install marker scan, standard AppData paths, and finally
// an interactive prompt handled by the caller.
package discover

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotFound is returned when no candidate path could be located.
var ErrNotFound = errors.New("dbx.db not found")

// Result describes how the dbx.db file was located.
type Result struct {
	Path   string
	Method string
}

// Options controls discovery.
type Options struct {
	// ExplicitPath is the --dbx-dir value: a path to dbx.db or to a data
	// directory containing dbx.db.
	ExplicitPath string
	// DataDirEnv is the DBX_DATA_DIR environment value (may be empty).
	DataDirEnv string
	// NoProcess disables the running-DBX.exe process probe.
	NoProcess bool
}

// Find runs the discovery chain and returns the located dbx.db path.
func Find(opts Options) (*Result, error) {
	if opts.ExplicitPath != "" {
		p, err := ResolveDBFile(opts.ExplicitPath)
		if err != nil {
			return nil, fmt.Errorf("--dbx-dir: %w", err)
		}
		return &Result{Path: p, Method: "explicit"}, nil
	}
	if opts.DataDirEnv != "" {
		p, err := ResolveDBFile(opts.DataDirEnv)
		if err != nil {
			return nil, fmt.Errorf("DBX_DATA_DIR: %w", err)
		}
		return &Result{Path: p, Method: "env"}, nil
	}
	if !opts.NoProcess {
		if p, err := fromProcess(); err == nil {
			return &Result{Path: p, Method: "process"}, nil
		}
	}
	if p, err := fromPortableScan(); err == nil {
		return &Result{Path: p, Method: "portable-scan"}, nil
	}
	if p, err := fromStandardPaths(); err == nil {
		return &Result{Path: p, Method: "standard"}, nil
	}
	return nil, ErrNotFound
}

// ResolveDBFile accepts a path to a dbx.db file or a directory containing one
// and returns the canonical dbx.db path.
func ResolveDBFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("path not accessible: %w", err)
	}
	if info.IsDir() {
		cand := filepath.Join(path, "dbx.db")
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand, nil
		}
		return "", fmt.Errorf("no dbx.db found in directory %s", path)
	}
	if strings.EqualFold(filepath.Base(path), "dbx.db") {
		return path, nil
	}
	return "", fmt.Errorf("%s is not a dbx.db file", path)
}

// fromStandardPaths checks the default Tauri app-data locations.
func fromStandardPaths() (string, error) {
	var cands []string
	if appData, err := os.UserConfigDir(); err == nil {
		cands = append(cands, filepath.Join(appData, "com.dbx.app", "dbx.db"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		cands = append(cands, filepath.Join(local, "com.dbx.app", "dbx.db"))
	}
	for _, c := range cands {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c, nil
		}
	}
	return "", ErrNotFound
}

// fromPortableScan looks for a portable.dbx marker with a sibling data\dbx.db
// under common install roots and PATH entries.
func fromPortableScan() (string, error) {
	roots := []string{
		os.Getenv("LOCALAPPDATA"),
		os.Getenv("PROGRAMFILES"),
		os.Getenv("ProgramFiles(x86)"),
	}
	if sys := os.Getenv("SystemDrive"); sys != "" {
		roots = append(roots, filepath.Join(sys, "Software"))
	}
	roots = append(roots, filepath.SplitList(os.Getenv("PATH"))...)

	seen := map[string]bool{}
	for _, root := range roots {
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		marker := filepath.Join(root, "portable.dbx")
		if fi, err := os.Stat(marker); err != nil || fi.IsDir() {
			continue
		}
		cand := filepath.Join(root, "data", "dbx.db")
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand, nil
		}
	}
	return "", ErrNotFound
}
