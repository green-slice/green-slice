// Package receipt is the only on-disk fact format for a slice.
package receipt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/green-slice/green-slice/internal/config"
)

// Receipt matches schemas/receipt.schema.json.
type Receipt struct {
	SchemaVersion    int          `json:"schema_version"`
	Slice            string       `json:"slice"`
	RepoRoot         string       `json:"repo_root"`
	CreatedAt        string       `json:"created_at"`
	GitHead          *string      `json:"git_head"`
	FilesChanged     []FileChange `json:"files_changed"`
	ContentHash      string       `json:"content_hash"`
	Commands         []Command    `json:"commands"`
	Result           string       `json:"result"`
	UnverifiedReason *string      `json:"unverified_reason"`
	Notes            []string     `json:"notes"`
}

// FileChange is one path touched by this slice.
type FileChange struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

// Command is one acceptance command. Output lives in the side log, not here.
type Command struct {
	Cmd        string `json:"cmd"`
	Cwd        string `json:"cwd"`
	ExitCode   *int   `json:"exit_code"`
	DurationMS int    `json:"duration_ms"`
	TimedOut   bool   `json:"timed_out"`
}

// Normalize fills slices so JSON encodes [] instead of null.
func (r *Receipt) Normalize() {
	if r.SchemaVersion == 0 {
		r.SchemaVersion = 2
	}
	if r.CreatedAt == "" {
		r.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if r.FilesChanged == nil {
		r.FilesChanged = []FileChange{}
	}
	if r.Commands == nil {
		r.Commands = []Command{}
	}
	if r.Notes == nil {
		r.Notes = []string{}
	}
}

// MarshalJSONPretty encodes a receipt with trailing newline.
func MarshalJSONPretty(r Receipt) ([]byte, error) {
	r.Normalize()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Write stores the receipt at .green-slice/receipt.json.
func Write(root string, r Receipt) error {
	data, err := MarshalJSONPretty(r)
	if err != nil {
		return err
	}
	return writeAtomic(config.ReceiptPath(root), data, 0o644)
}

// Read loads the latest receipt.
func Read(root string) (Receipt, error) {
	data, err := os.ReadFile(config.ReceiptPath(root))
	if err != nil {
		return Receipt{}, err
	}
	var r Receipt
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Receipt{}, fmt.Errorf("parse receipt: %w", err)
	}
	r.Normalize()
	return r, nil
}

// Missing reports whether err means the receipt file is not there.
func Missing(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
