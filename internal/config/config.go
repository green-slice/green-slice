// Package config reads and writes .green-slice.yml.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	FileName    = ".green-slice.yml"
	DirName     = ".green-slice"
	ReceiptFile = "receipt.json"
	LogFile     = "logs/latest.log"
)

// File is the on-disk configuration. Nil pointers mean the key was absent.
// An empty string pointer means someone set the key to an empty value on purpose.
type File struct {
	Test           *string   `yaml:"test,omitempty"`
	Lint           *string   `yaml:"lint,omitempty"`
	TimeoutSeconds *int      `yaml:"timeout_seconds,omitempty"`
	AllowInstall   *bool     `yaml:"allow_install,omitempty"`
	AllowFullBuild *bool     `yaml:"allow_full_build,omitempty"`
	Detected       *Detected `yaml:"detected,omitempty"`
}

// Detected is the last automatic scan. detect rewrites this block.
type Detected struct {
	Language       string   `yaml:"language"`
	PackageManager string   `yaml:"package_manager"`
	TestCandidates []string `yaml:"test_candidates"`
	LintCandidates []string `yaml:"lint_candidates"`
}

// Path is the config file inside root.
func Path(root string) string {
	return filepath.Join(root, FileName)
}

// ReceiptPath is .green-slice/receipt.json inside root.
func ReceiptPath(root string) string {
	return filepath.Join(root, DirName, ReceiptFile)
}

// LogPath is the truncated command log inside root.
func LogPath(root string) string {
	return filepath.Join(root, DirName, LogFile)
}

// Load reads an existing config file.
func Load(root string) (File, error) {
	data, err := os.ReadFile(Path(root))
	if err != nil {
		return File{}, err
	}
	var file File
	if err := yaml.Unmarshal(data, &file); err != nil {
		return File{}, fmt.Errorf("解析 %s: %w", FileName, err)
	}
	normalizeLists(&file)
	return file, nil
}

// LoadOptional returns ok=false when the file does not exist.
func LoadOptional(root string) (File, bool, error) {
	file, err := Load(root)
	if errors.Is(err, os.ErrNotExist) {
		return File{}, false, nil
	}
	if err != nil {
		return File{}, false, err
	}
	return file, true, nil
}

// Save writes the config, replacing any previous file.
func Save(root string, file File) error {
	normalizeLists(&file)
	body, err := yaml.Marshal(file)
	if err != nil {
		return err
	}
	text := "# 由 green-slice detect 生成。不带 --force 时会保留已写的 test / lint。\n" + string(body)
	return writeAtomic(Path(root), []byte(text), 0o644)
}

// TestValue returns the test command and whether the key is present.
func (f File) TestValue() (string, bool) {
	if f.Test == nil {
		return "", false
	}
	return *f.Test, true
}

// LintValue returns the lint command and whether the key is present.
func (f File) LintValue() (string, bool) {
	if f.Lint == nil {
		return "", false
	}
	return *f.Lint, true
}

// Timeout returns the configured timeout in seconds, or 60 when unset or invalid.
func (f File) Timeout() int {
	if f.TimeoutSeconds == nil || *f.TimeoutSeconds <= 0 {
		return 60
	}
	return *f.TimeoutSeconds
}

func normalizeLists(file *File) {
	if file.Detected == nil {
		return
	}
	if file.Detected.TestCandidates == nil {
		file.Detected.TestCandidates = []string{}
	}
	if file.Detected.LintCandidates == nil {
		file.Detected.LintCandidates = []string{}
	}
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
