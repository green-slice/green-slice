package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/green-slice/green-slice/internal/receipt"
)

func TestHelpAndInit(t *testing.T) {
	out, errOut := capture(t)
	if code := Main([]string{"--help"}); code != 0 {
		t.Fatalf("help %d %s", code, errOut.String())
	}
	help := out.String()
	if !strings.Contains(help, "detect") || !strings.Contains(help, "Failure:") {
		t.Fatalf("help:\n%s", help)
	}
	if strings.Contains(help, "用法") || strings.Contains(help, "失败示例") {
		t.Fatalf("help is still Chinese:\n%s", help)
	}

	out.Reset()
	errOut.Reset()
	if code := Main([]string{"verify", "--slice", "--allow-unverified"}); code != 2 {
		t.Fatalf("slice flag %d %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "must not start with -") {
		t.Fatalf("stderr:\n%s", errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Main([]string{"verify"}); code != 2 {
		t.Fatalf("verify %d", code)
	}
	if !strings.Contains(errOut.String(), "--slice") {
		t.Fatalf("stderr:\n%s", errOut.String())
	}

	out.Reset()
	errOut.Reset()
	dir := t.TempDir()
	if code := Main([]string{"--cwd", dir, "receipt"}); code != 2 {
		t.Fatalf("receipt %d", code)
	}
	if !strings.Contains(errOut.String(), "No receipt yet") {
		t.Fatalf("stderr:\n%s", errOut.String())
	}
}

func TestVerifyUsesHandwrittenCommand(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(1)\""}}`)
	write(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\ntimeout_seconds: 30\nallow_install: false\nallow_full_build: false\n")

	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "--json", "verify", "--slice", "手写命令优先"})
	if code != 0 {
		t.Fatalf("code %d\nstdout %s\nstderr %s", code, out.String(), errOut.String())
	}
	rec, err := receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Result != "pass" || rec.GitHead != nil {
		t.Fatalf("%+v", rec)
	}
	if len(rec.Commands) != 1 || !strings.Contains(rec.Commands[0].Cmd, "process.exit(0)") {
		t.Fatalf("cmd %+v", rec.Commands)
	}
	if !strings.Contains(out.String(), `"result": "pass"`) {
		t.Fatalf("stdout %s", out.String())
	}
}

func TestVerifyAllowFullBuildAndInstall(t *testing.T) {
	dir := t.TempDir()
	bin := t.TempDir()
	stub := "#!/bin/sh\n" +
		"if [ \"$1\" = install ]; then mkdir -p node_modules && exit 0; fi\n" +
		"if [ \"$1\" = run ] && [ \"$2\" = build ]; then node -e \"require('fs').writeFileSync('built','1')\" && exit 0; fi\n" +
		"exit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "pnpm"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	write(t, dir, "package.json", `{"scripts":{"build":"node -e \"require('fs').writeFileSync('built','1')\"","test":"node -e \"process.exit(0)\""}}`)
	write(t, dir, "pnpm-lock.yaml", "lockfileVersion: '9.0'\n")
	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(require('fs').existsSync('built')?0:1)\"\ntimeout_seconds: 30\nallow_install: false\nallow_full_build: true\ndetected:\n  language: node\n  package_manager: pnpm\n  test_candidates: []\n  lint_candidates: []\n")
	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}

	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "--json", "verify", "--slice", "build then test"})
	if code != 0 {
		t.Fatalf("build %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, err := receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Result != "pass" || len(rec.Commands) != 2 {
		t.Fatalf("%+v", rec)
	}
	if rec.Commands[0].Cmd != "pnpm run build" {
		t.Fatalf("first cmd %+v", rec.Commands[0])
	}
	joined := strings.Join(rec.Notes, "\n")
	if !strings.Contains(joined, "Ran build (pnpm run build) because allow_full_build is true.") {
		t.Fatalf("notes %#v", rec.Notes)
	}

	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\ntimeout_seconds: 30\nallow_install: true\nallow_full_build: false\ndetected:\n  language: node\n  package_manager: pnpm\n  test_candidates: []\n  lint_candidates: []\n")
	out.Reset()
	errOut.Reset()
	code = Main([]string{"--cwd", dir, "--json", "verify", "--slice", "skip install"})
	if code != 0 {
		t.Fatalf("install skip %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, err = receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Commands) != 1 {
		t.Fatalf("commands %+v", rec.Commands)
	}
	joined = strings.Join(rec.Notes, "\n")
	if !strings.Contains(joined, "node_modules already present, skipped install") {
		t.Fatalf("notes %#v", rec.Notes)
	}

	if err := os.RemoveAll(filepath.Join(dir, "node_modules")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	code = Main([]string{"--cwd", dir, "--json", "verify", "--slice", "run install"})
	if code != 0 {
		t.Fatalf("install %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, err = receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Commands) != 2 || rec.Commands[0].Cmd != "pnpm install" {
		t.Fatalf("commands %+v", rec.Commands)
	}
	joined = strings.Join(rec.Notes, "\n")
	if !strings.Contains(joined, "Ran install (pnpm install) because allow_install is true.") {
		t.Fatalf("notes %#v", rec.Notes)
	}
}

func TestVerifyLintFlag(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\nlint: node -e \"process.exit(0)\"\ntimeout_seconds: 30\nallow_install: false\nallow_full_build: false\n")

	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "--json", "verify", "--slice", "default skips lint"})
	if code != 0 {
		t.Fatalf("default %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, err := receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Commands) != 1 {
		t.Fatalf("default commands %+v", rec.Commands)
	}
	joined := strings.Join(rec.Notes, "\n")
	if !strings.Contains(joined, "Pass --lint to run it") {
		t.Fatalf("notes %#v", rec.Notes)
	}

	out.Reset()
	errOut.Reset()
	code = Main([]string{"--cwd", dir, "--json", "verify", "--slice", "run lint too", "--lint"})
	if code != 0 {
		t.Fatalf("lint %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, err = receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Result != "pass" || len(rec.Commands) != 2 {
		t.Fatalf("%+v", rec)
	}
	if !strings.Contains(rec.Commands[1].Cmd, "process.exit(0)") {
		t.Fatalf("lint cmd %+v", rec.Commands[1])
	}
	joined = strings.Join(rec.Notes, "\n")
	if !strings.Contains(joined, "Ran lint (") {
		t.Fatalf("notes %#v", rec.Notes)
	}

	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\nlint: node -e \"process.exit(1)\"\ntimeout_seconds: 30\nallow_install: false\nallow_full_build: false\n")
	out.Reset()
	errOut.Reset()
	code = Main([]string{"--cwd", dir, "--json", "verify", "--slice", "lint fails", "--lint"})
	if code != 1 {
		t.Fatalf("lint fail %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec, err = receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Result != "fail" || len(rec.Commands) != 2 {
		t.Fatalf("%+v", rec)
	}

	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\ntimeout_seconds: 30\nallow_install: false\nallow_full_build: false\n")
	out.Reset()
	errOut.Reset()
	code = Main([]string{"--cwd", dir, "verify", "--slice", "no lint", "--lint"})
	if code != 2 {
		t.Fatalf("missing lint %d\n%s\n%s", code, out.String(), errOut.String())
	}
	if !strings.Contains(errOut.String(), "No lint command") {
		t.Fatalf("stderr %s", errOut.String())
	}
}

func TestSliceEqualsFormKeepsLeadingDash(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".green-slice.yml", "test: node -e \"process.exit(0)\"\ntimeout_seconds: 30\n")
	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "--json", "verify", "--slice=-文本"})
	if code != 0 {
		t.Fatalf("code %d\nstdout %s\nstderr %s", code, out.String(), errOut.String())
	}
	rec, err := receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Slice != "-文本" {
		t.Fatalf("slice %q", rec.Slice)
	}
}

func TestTimeoutEqualsNegativeStillFails(t *testing.T) {
	out, errOut := capture(t)
	code := Main([]string{"--timeout=-1", "detect", "--help"})
	if code != 2 {
		t.Fatalf("code %d stdout %s stderr %s", code, out.String(), errOut.String())
	}
	if !strings.Contains(errOut.String(), "could not parse timeout") {
		t.Fatalf("stderr %s", errOut.String())
	}
}

func TestPlainDirectoryVerify(t *testing.T) {
	dir := t.TempDir()
	out, errOut := capture(t)
	code := Main([]string{"verify", "--cwd", dir, "--slice", "空目录", "--allow-unverified"})
	if code != 0 {
		t.Fatalf("code %d stderr %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "detect_failed") {
		t.Fatalf("stdout %s", out.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".green-slice", "receipt.json")); err != nil {
		t.Fatal(err)
	}
}

func capture(t *testing.T) (*bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errOut bytes.Buffer
	oldOut, oldErr := stdout, stderr
	stdout = &out
	stderr = &errOut
	t.Cleanup(func() {
		stdout = oldOut
		stderr = oldErr
	})
	return &out, &errOut
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
