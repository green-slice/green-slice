package verify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/green-slice/green-slice/internal/detect"
)

func TestNarrowPytestExactCommand(t *testing.T) {
	got, note := narrow(t.TempDir(), "pytest", true, detect.Result{DefaultTest: "pytest"}, []string{"tests/test_ok.py"})
	if got != "pytest tests/test_ok.py" {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowLeavesPytestWithArgs(t *testing.T) {
	got, note := narrow(t.TempDir(), "pytest -q", false, detect.Result{DefaultTest: "pytest -q"}, []string{"tests/test_ok.py"})
	if got != "pytest -q" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(note, "无法可靠缩窄") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowJestWithoutLocalBinary(t *testing.T) {
	got, note := narrow(t.TempDir(), "npm test", false, detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"})
	if got != "npm test" {
		t.Fatalf("got %q note %s", got, note)
	}
	if strings.Contains(got, "npx") || !strings.Contains(note, "没有联网安装") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowJestUsesLocalBinary(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "node_modules", ".bin", "jest")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, note := narrow(dir, "npm test", false, detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"})
	if !strings.Contains(got, "node_modules/.bin/jest src/a.test.js") || strings.Contains(got, "npx") {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowVitestIgnoresNonExecutable(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "node_modules", ".bin", "vitest")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, note := narrow(dir, "npm test", false, detect.Result{DefaultTest: "npm test", Vitest: true}, []string{"src/a.test.js"})
	if got != "npm test" || strings.Contains(got, "node_modules") {
		t.Fatalf("got %q note %s", got, note)
	}
	if !strings.Contains(note, "没有联网安装") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowKeepsHandwrittenCommand(t *testing.T) {
	got, note := narrow(t.TempDir(), "node -e process.exit(0)", true, detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"})
	if got != "node -e process.exit(0)" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(note, "手写") {
		t.Fatalf("note %s", note)
	}
}

func TestVerifyKeepsHandwrittenWhenNoLockfile(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFixture(t, dir, "vitest.config.ts", "export default {}\n")
	writeFixture(t, dir, "src/a.test.js", "")
	writeFixture(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\ntimeout_seconds: 30\n")
	stdout, stderr, code := Execute(Options{
		Root:  dir,
		Slice: "手写优先",
		Files: []string{"src/a.test.js"},
		JSON:  true,
	})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, stdout, stderr)
	}
	if strings.Contains(stdout, "npx") || strings.Contains(stdout, "vitest") {
		t.Fatalf("handwritten command was replaced:\n%s", stdout)
	}
	if !strings.Contains(stdout, "process.exit(0)") {
		t.Fatalf("stdout %s", stdout)
	}
}

func writeFixture(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNarrowKeepsHandwrittenWhenDetectHasNoDefault(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "node_modules", ".bin", "vitest")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, note := narrow(dir, `node -e "process.exit(0)"`, true, detect.Result{Vitest: true}, []string{"src/a.test.js"})
	if got != `node -e "process.exit(0)"` {
		t.Fatalf("got %q note %s", got, note)
	}
}
