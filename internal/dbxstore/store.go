// Package dbxstore opens the dbx SQLite database read-only and loads
// connections and their secrets.
package dbxstore

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"dbx-conn-export/internal/model"
)

// Open opens the dbx SQLite database at path in read-only mode.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// readOnlyDSN builds a SQLite URI DSN that opens the file read-only and
// enforces query-only access as a safety net.
func readOnlyDSN(path string) string {
	p := strings.ReplaceAll(path, "\\", "/")
	var b strings.Builder
	b.WriteString("file:")
	for _, r := range p {
		if r == '/' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("-._~", r) {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "%%%02X", r)
		}
	}
	b.WriteString("?mode=ro&_pragma=query_only(1)")
	return b.String()
}

// Load reads all connections and their secrets from the database.
func Load(db *sql.DB) ([]*model.Connection, error) {
	rows, err := db.Query(`SELECT id, config_json FROM connections`)
	if err != nil {
		return nil, fmt.Errorf("read connections: %w", err)
	}
	defer rows.Close()

	var conns []*model.Connection
	for rows.Next() {
		var id, cfgJSON string
		if err := rows.Scan(&id, &cfgJSON); err != nil {
			return nil, fmt.Errorf("scan connection: %w", err)
		}
		var cfg map[string]any
		if err := json.Unmarshal([]byte(cfgJSON), &cfg); err != nil {
			return nil, fmt.Errorf("connection %s: parse config_json: %w", id, err)
		}
		conns = append(conns, &model.Connection{ID: id, Config: cfg})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read connections: %w", err)
	}

	secretRows, err := db.Query(`SELECT connection_id, key, secret FROM connection_secrets`)
	if err != nil {
		return nil, fmt.Errorf("read connection_secrets: %w", err)
	}
	defer secretRows.Close()

	byID := make(map[string]*model.Connection, len(conns))
	for _, c := range conns {
		c.Secrets = map[string]string{}
		byID[c.ID] = c
	}
	for secretRows.Next() {
		var cid, key, secret string
		if err := secretRows.Scan(&cid, &key, &secret); err != nil {
			return nil, fmt.Errorf("scan secret: %w", err)
		}
		if c, ok := byID[cid]; ok {
			c.Secrets[key] = secret
		}
	}
	if err := secretRows.Err(); err != nil {
		return nil, fmt.Errorf("read connection_secrets: %w", err)
	}
	return conns, nil
}
