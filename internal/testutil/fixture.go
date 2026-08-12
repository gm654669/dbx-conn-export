// Package testutil builds synthetic dbx.db fixtures for tests. It never reads
// real user data.
package testutil

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// WriteFixture creates a dbx.db with two connections (an Oracle-style network
// connection with secrets, and a file-based SQLite connection) inside dir and
// returns the path to the database file.
func WriteFixture(t *testing.T, dir string) string {
	t.Helper()
	dbPath := filepath.Join(dir, "dbx.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open fixture db: %v", err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE connections (id TEXT PRIMARY KEY, config_json TEXT)`,
		`CREATE TABLE connection_secrets (connection_id TEXT, key TEXT, secret TEXT, PRIMARY KEY (connection_id, key))`,
		`INSERT INTO connections (id, config_json) VALUES ('c1', '{"name":"prod-orders","db_type":"oracle","driver_label":"Oracle","host":"192.168.1.10","port":1521,"database":"ORCL","username":"app_user","password":"","connection_string":"jdbc:oracle:thin:@//192.168.1.10:1521/ORCL?password=123456","ssl":false}')`,
		`INSERT INTO connections (id, config_json) VALUES ('c2', '{"name":"local-sqlite","db_type":"sqlite","database":"C:/data/app.db","username":"","password":"","connection_string":null}')`,
		`INSERT INTO connection_secrets (connection_id, key, secret) VALUES ('c1', 'password', '123456')`,
		`INSERT INTO connection_secrets (connection_id, key, secret) VALUES ('c1', 'ssh_password', 'abc')`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("seed fixture: %v", err)
		}
	}
	return dbPath
}
