package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadExample(t *testing.T) {
	root := moduleRoot(t)
	data, err := os.ReadFile(filepath.Join(root, ".green-slice.yml.example"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(Path(dir), data, 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	test, ok := file.TestValue()
	if !ok || test != "npm test" {
		t.Fatalf("test = %q ok=%v", test, ok)
	}
	lint, ok := file.LintValue()
	if !ok || lint != "npm run lint" {
		t.Fatalf("lint = %q ok=%v", lint, ok)
	}
	if file.Timeout() != 60 {
		t.Fatalf("timeout %d", file.Timeout())
	}
	if file.AllowInstall == nil || *file.AllowInstall {
		t.Fatal("allow_install should be false")
	}
	if file.AllowFullBuild == nil || *file.AllowFullBuild {
		t.Fatal("allow_full_build should be false")
	}
}

func TestRoundTripExplicitEmptyTest(t *testing.T) {
	dir := t.TempDir()
	empty := ""
	timeout := 15
	file := File{Test: &empty, TimeoutSeconds: &timeout}
	if err := Save(dir, file); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	value, ok := got.TestValue()
	if !ok || value != "" {
		t.Fatalf("explicit empty test not preserved: %q ok=%v", value, ok)
	}
	if got.Timeout() != 15 {
		t.Fatalf("timeout %d", got.Timeout())
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
