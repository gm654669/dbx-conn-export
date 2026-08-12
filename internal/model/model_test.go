package model

import (
	"strings"
	"testing"
)

func TestMaskSecret(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"six", "123456", "******"},
		{"seven", "1234567", "123***567"},
		{"long", "abcdefghij", "abc***hij"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskSecret(tt.in); got != tt.want {
				t.Fatalf("MaskSecret(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestMergeSecretsOverrideConfig(t *testing.T) {
	c := &Connection{
		ID:      "c1",
		Config:  map[string]any{"password": "", "username": "u", "host": "h"},
		Secrets: map[string]string{"password": "123456", "ssh_password": "abc"},
	}
	m := c.Merge()
	if m["password"] != "123456" {
		t.Fatalf("password = %v, want 123456", m["password"])
	}
	if m["ssh_password"] != "abc" {
		t.Fatalf("ssh_password = %v, want abc", m["ssh_password"])
	}
	if m["username"] != "u" {
		t.Fatalf("username = %v, want u", m["username"])
	}
}

func TestMasked(t *testing.T) {
	c := &Connection{
		ID: "c1",
		Config: map[string]any{
			"username":          "u",
			"password":          "",
			"connection_string": "jdbc:mysql://h/db?password=123456",
		},
		Secrets: map[string]string{"password": "123456"},
	}
	m := c.Masked()
	if m["password"] != "******" {
		t.Fatalf("password = %v, want ******", m["password"])
	}
	if got := m["connection_string"].(string); strings.Contains(got, "123456") {
		t.Fatalf("connection_string still contains plaintext password: %s", got)
	} else if !strings.Contains(got, "******") {
		t.Fatalf("connection_string not redacted: %s", got)
	}
	if m["username"] != "u" {
		t.Fatalf("username = %v, want u", m["username"])
	}
}

func TestMaskedLongPassword(t *testing.T) {
	c := &Connection{
		ID:      "c1",
		Config:  map[string]any{},
		Secrets: map[string]string{"password": "abcdefghijk"},
	}
	m := c.Masked()
	if m["password"] != "abc***ijk" {
		t.Fatalf("password = %v, want abc***ijk", m["password"])
	}
}

func TestIsSensitiveKey(t *testing.T) {
	for _, k := range []string{"password", "ssh_password", "ssh_key_passphrase", "PASSWORD"} {
		if !IsSensitiveKey(k) {
			t.Fatalf("%q should be sensitive", k)
		}
	}
	if IsSensitiveKey("host") {
		t.Fatal("host should not be sensitive")
	}
}
