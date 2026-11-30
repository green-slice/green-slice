package detect

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvNoiseWarnsOnUnignoredVenv(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	if err := os.MkdirAll(filepath.Join(dir, ".venv", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, ".venv/bin/pytest", "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(filepath.Join(dir, ".venv", "bin", "pytest"), 0o755); err != nil {
		t.Fatal(err)
	}

	res := Scan(dir)
	joined := strings.Join(res.Notes, "\n")
	if !strings.Contains(joined, "unignored .venv/") {
		t.Fatalf("expected env noise note, got:\n%s", joined)
	}
	if !strings.Contains(joined, ".gitignore") {
		t.Fatalf("note should mention .gitignore:\n%s", joined)
	}
}

func TestEnvNoiseSilentWhenGitignored(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	writeFile(t, dir, ".gitignore", ".venv/\n")
	if err := os.MkdirAll(filepath.Join(dir, ".venv", "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, ".venv/lib/x", "x\n")

	res := Scan(dir)
	joined := strings.Join(res.Notes, "\n")
	if strings.Contains(joined, "unignored .venv/") {
		t.Fatalf("should not warn when .venv is gitignored:\n%s", joined)
	}
}

func TestEnvNoiseSilentWhenInnerGitignore(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "pyproject.toml", "[project]\nname = \"demo\"\ndependencies = [\"pytest\"]\n")
	if err := os.MkdirAll(filepath.Join(dir, ".venv", "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, ".venv/.gitignore", "*\n")
	writeFile(t, dir, ".venv/lib/x", "x\n")

	res := Scan(dir)
	joined := strings.Join(res.Notes, "\n")
	if strings.Contains(joined, "unignored .venv/") {
		t.Fatalf("Python 3.13-style .venv/.gitignore should silence the warning:\n%s", joined)
	}
}

func TestEnvNoiseWarnsOnNodeModules(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "node_modules/x/index.js", "module.exports = {}\n")

	res := Scan(dir)
	joined := strings.Join(res.Notes, "\n")
	if !strings.Contains(joined, "unignored node_modules/") {
		t.Fatalf("expected node_modules note, got:\n%s", joined)
	}
}

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmds := [][]string{
		{"init"},
		{"config", "user.email", "t@example.com"},
		{"config", "user.name", "t"},
	}
	for _, args := range cmds {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}
