// Package export assembles the final JSON document.
package export

import (
	"encoding/json"
	"time"

	"dbx-conn-export/internal/model"
	"dbx-conn-export/internal/version"
)

// Options controls document assembly.
type Options struct {
	// Masked enables credential masking (default true in the CLI).
	Masked bool
	// DataFile is the source dbx.db path recorded in the document.
	DataFile string
}

// Document is the root JSON structure.
type Document struct {
	Tool            string           `json:"tool"`
	Version         string           `json:"version"`
	GeneratedAt     string           `json:"generated_at"`
	DBXDataFile     string           `json:"dbx_data_file"`
	ConnectionCount int              `json:"connection_count"`
	Masked          bool             `json:"masked"`
	Connections     []map[string]any `json:"connections"`
}

// Build assembles the document from the loaded connections.
func Build(conns []*model.Connection, opts Options) *Document {
	doc := &Document{
		Tool:            "dbx-conn-export",
		Version:         version.Version,
		GeneratedAt:     time.Now().Format(time.RFC3339),
		DBXDataFile:     opts.DataFile,
		ConnectionCount: len(conns),
		Masked:          opts.Masked,
		Connections:     make([]map[string]any, 0, len(conns)),
	}
	for _, c := range conns {
		if opts.Masked {
			doc.Connections = append(doc.Connections, c.Masked())
		} else {
			doc.Connections = append(doc.Connections, c.Merge())
		}
	}
	return doc
}

// JSON renders the document as indented JSON.
func (d *Document) JSON() ([]byte, error) {
	return json.MarshalIndent(d, "", "  ")
}
