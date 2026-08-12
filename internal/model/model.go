// Package model defines the dbx connection data model, secrets merging, and
// masking rules.
package model

import "strings"

// Connection is a single dbx connection: the parsed config_json fields plus
// the separate secrets entries keyed by secret name.
type Connection struct {
	ID      string
	Config  map[string]any
	Secrets map[string]string
}

// Name returns the display name, falling back to the connection ID.
func (c *Connection) Name() string {
	if s, ok := c.Config["name"].(string); ok && s != "" {
		return s
	}
	return c.ID
}

// Type returns the db_type field.
func (c *Connection) Type() string {
	if s, ok := c.Config["db_type"].(string); ok {
		return s
	}
	return ""
}

// Merge returns the output representation: config_json fields plus secrets,
// with secret keys overriding config keys of the same name (e.g. password).
func (c *Connection) Merge() map[string]any {
	out := make(map[string]any, len(c.Config)+len(c.Secrets))
	for k, v := range c.Config {
		out[k] = v
	}
	for k, v := range c.Secrets {
		out[k] = v
	}
	return out
}

// Masked returns the output representation with credentials masked. Secret
// values are masked in place, and plaintext password occurrences embedded in
// connection strings are redacted as well.
func (c *Connection) Masked() map[string]any {
	out := c.Merge()
	for k, v := range out {
		if s, ok := v.(string); ok && IsSensitiveKey(k) {
			out[k] = MaskSecret(s)
		}
	}
	if pw, ok := c.Secrets["password"]; ok && pw != "" {
		replacement := MaskSecret(pw)
		for k, v := range out {
			s, ok := v.(string)
			if !ok || !strings.Contains(s, pw) {
				continue
			}
			if k == "connection_string" || strings.HasSuffix(strings.ToLower(k), "connection_string") {
				out[k] = strings.ReplaceAll(s, pw, replacement)
			}
		}
	}
	return out
}

// sensitiveKeys are the secret keys treated as credentials for masking.
var sensitiveKeys = map[string]bool{
	"password":           true,
	"ssh_password":       true,
	"ssh_passphrase":     true,
	"ssh_key_passphrase": true,
}

// IsSensitiveKey reports whether the given secret key is credential-like.
func IsSensitiveKey(k string) bool {
	return sensitiveKeys[strings.ToLower(k)]
}

// MaskSecret masks a secret value: length <= 6 is fully replaced with
// "******", otherwise the first 3 and last 3 runes are kept with "***"
// between them (e.g. "123***456").
func MaskSecret(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	if len(r) <= 6 {
		return "******"
	}
	return string(r[:3]) + "***" + string(r[len(r)-3:])
}
