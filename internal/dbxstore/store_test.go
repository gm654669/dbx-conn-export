package dbxstore

import (
	"testing"

	"dbx-conn-export/internal/model"
	"dbx-conn-export/internal/testutil"
)

func TestLoad(t *testing.T) {
	dbPath := testutil.WriteFixture(t, t.TempDir())
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	conns, err := Load(db)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(conns) != 2 {
		t.Fatalf("want 2 connections, got %d", len(conns))
	}

	var c1 *model.Connection
	for _, c := range conns {
		if c.ID == "c1" {
			c1 = c
		}
	}
	if c1 == nil {
		t.Fatal("connection c1 not found")
	}
	if c1.Secrets["password"] != "123456" {
		t.Fatalf("password secret = %q, want 123456", c1.Secrets["password"])
	}
	if c1.Secrets["ssh_password"] != "abc" {
		t.Fatalf("ssh_password secret = %q, want abc", c1.Secrets["ssh_password"])
	}
	if c1.Config["host"] != "192.168.1.10" {
		t.Fatalf("host = %v, want 192.168.1.10", c1.Config["host"])
	}
}

func TestOpenReadOnly(t *testing.T) {
	dbPath := testutil.WriteFixture(t, t.TempDir())
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`INSERT INTO connections (id, config_json) VALUES ('x', '{}')`); err == nil {
		t.Fatal("write to read-only db should fail")
	}
}
