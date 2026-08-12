# Repository Guidelines


## Project Structure & Module Organization

Standard Go layout:

- `cmd/dbx-conn-export` 鈥?CLI entry point
- `internal/cli` 鈥?subcommand/flag parsing
- `internal/discover` 鈥?dbx.db auto-discovery
- `internal/dbxstore` 鈥?read-only SQLite access
- `internal/model` 鈥?connection model, secrets merge, masking
- `internal/export` 鈥?JSON assembly and output
- `testdata/` 鈥?synthetic dbx.db fixtures for integration tests
- `README.md` 鈥?usage guide and examples

## Build, Test, and Development Commands

Go is the toolchain (Go 1.21+):

- `go build -trimpath -ldflags="-s -w" -o dbx-conn-export.exe ./cmd/dbx-conn-export` 鈥?build a single Windows executable
- `go test ./...` 鈥?run all unit and integration tests
- `gofmt -l .` 鈥?check formatting
- `go vet ./...` 鈥?static analysis

## Coding Style & Naming Conventions

- Run `gofmt` on all Go files; 4-space tabs as produced by gofmt.
- Follow idiomatic Go: `camelCase` unexported, `PascalCase` exported identifiers, concise names.
- Exported functions/types need doc comments.
- Avoid CGO; SQLite access uses `modernc.org/sqlite` to keep the binary self-contained.
- Do not log or print secret material; masked output is the default.

## Testing Guidelines

- Standard `go test ./...`; table-driven tests preferred.
- Name tests `TestXxx` (e.g. `TestMaskPassword`, `TestMergeSecrets`).
- Integration tests use synthetic fixtures under `testdata/`; never read real user data.
- Keep test data small and deterministic.

## Commit & Pull Request Guidelines

- Use Conventional Commits: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `build:`.
- Imperative subject line, 72 characters or fewer.
- Pull requests: descriptive title, summary of changes, linked issue(s), and `go test ./...` results. Keep PRs small and focused.

## Agent-Specific Instructions

For AI coding agents:

- Edit files only within the repository root; never modify `.git` internals.
- Run `gofmt -l .`, `go vet ./...`, and `go test ./...` after code changes and report results.
- Keep to the module layout above unless discussed.
