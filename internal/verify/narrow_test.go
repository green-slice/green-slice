package verify

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/green-slice/green-slice/internal/detect"
	"github.com/green-slice/green-slice/internal/gitinfo"
	"github.com/green-slice/green-slice/internal/hook"
)

func TestNarrowPytestExactCommand(t *testing.T) {
	got, note := narrow(t.TempDir(), "pytest", true, detect.Result{DefaultTest: "pytest"}, []string{"tests/test_ok.py"}, "")
	if got != "pytest tests/test_ok.py" {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowLocalVenvPytest(t *testing.T) {
	got, note := narrow(t.TempDir(), ".venv/bin/pytest", true, detect.Result{DefaultTest: ".venv/bin/pytest"}, []string{"tests/test_a.py"}, "")
	if got != ".venv/bin/pytest tests/test_a.py" {
		t.Fatalf("got %q note %s", got, note)
	}
	got, note = narrow(t.TempDir(), "venv/bin/pytest", false, detect.Result{DefaultTest: "venv/bin/pytest"}, []string{"tests/test_a.py"}, "")
	if got != "venv/bin/pytest tests/test_a.py" {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowLeavesPytestWithArgs(t *testing.T) {
	got, note := narrow(t.TempDir(), "pytest -q", false, detect.Result{DefaultTest: "pytest -q"}, []string{"tests/test_ok.py"}, "")
	if got != "pytest -q" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(note, "Could not reliably narrow") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowJestWithoutLocalBinary(t *testing.T) {
	got, note := narrow(t.TempDir(), "npm test", false, detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"}, "")
	if got != "npm test" {
		t.Fatalf("got %q note %s", got, note)
	}
	if strings.Contains(got, "npx") || !strings.Contains(note, "did not install") {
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
	got, note := narrow(dir, "npm test", false, detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"}, "")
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
	got, note := narrow(dir, "npm test", false, detect.Result{DefaultTest: "npm test", Vitest: true}, []string{"src/a.test.js"}, "")
	if got != "npm test" || strings.Contains(got, "node_modules") {
		t.Fatalf("got %q note %s", got, note)
	}
	if !strings.Contains(note, "did not install") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowKeepsHandwrittenCommand(t *testing.T) {
	got, note := narrow(t.TempDir(), "node -e process.exit(0)", true, detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"}, "")
	if got != "node -e process.exit(0)" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(note, "Handwritten") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowUsesConfiguredTemplate(t *testing.T) {
	got, note := narrow(t.TempDir(), "pnpm test", false, detect.Result{DefaultTest: "pnpm test"}, []string{"test/text.test.mjs"}, "node scripts/test.mjs {files}")
	if got != "node scripts/test.mjs test/text.test.mjs" {
		t.Fatalf("got %q note %s", got, note)
	}
	if !strings.Contains(note, "configured narrow template") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowTemplateBeatsHandwritten(t *testing.T) {
	got, note := narrow(t.TempDir(), "node -e process.exit(0)", true, detect.Result{DefaultTest: "npm test"}, []string{"a.test.js"}, "node scripts/test.mjs {files}")
	if got != "node scripts/test.mjs a.test.js" {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowTemplateQuotesSpaces(t *testing.T) {
	got, note := narrow(t.TempDir(), "pnpm test", false, detect.Result{DefaultTest: "pnpm test"}, []string{"test/my file.test.mjs"}, "node scripts/test.mjs {files}")
	if got != `node scripts/test.mjs "test/my file.test.mjs"` {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowTemplateWithoutPlaceholderIgnored(t *testing.T) {
	got, note := narrow(t.TempDir(), "pnpm test", false, detect.Result{DefaultTest: "pnpm test"}, []string{"test/a.test.mjs"}, "node scripts/test.mjs")
	if got != "pnpm test" {
		t.Fatalf("got %q note %s", got, note)
	}
	if !strings.Contains(note, "{files}") || !strings.Contains(note, "Could not reliably narrow") {
		t.Fatalf("note %s", note)
	}
}

func TestVerifyHashFollowsCommandEdits(t *testing.T) {
	if !gitinfo.Exists() {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	gitCmd(t, dir, "config", "user.email", "t@example.com")
	gitCmd(t, dir, "config", "user.name", "t")
	writeFixture(t, dir, "a.txt", "before\n")
	writeFixture(t, dir, "append.sh", "#!/bin/sh\nprintf 'after\\n' >> a.txt\n")
	if err := os.Chmod(filepath.Join(dir, "append.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, dir, ".green-slice.yml", "test: ./append.sh\ntimeout_seconds: 30\n")
	stdout, stderr, code := Execute(Options{Root: dir, Slice: "测试会改文件", JSON: true})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, stdout, stderr)
	}
	msg, hookCode := hook.Check(dir)
	if hookCode != 0 {
		t.Fatalf("hook %d %s", hookCode, msg)
	}
}

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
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

func TestVerifyUsesNarrowTemplate(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "scripts/test.mjs", "process.exit(process.argv[2] === 'src/a.test.js' ? 0 : 1)\n")
	writeFixture(t, dir, "src/a.test.js", "")
	writeFixture(t, dir, ".green-slice.yml", "test: node -e \"process.exit(1)\"\nnarrow: \"node scripts/test.mjs {files}\"\ntimeout_seconds: 30\n")
	stdout, stderr, code := Execute(Options{
		Root:  dir,
		Slice: "narrow template",
		Files: []string{"src/a.test.js"},
		JSON:  true,
	})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "scripts/test.mjs") || !strings.Contains(stdout, "configured narrow template") {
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
	got, note := narrow(dir, `node -e "process.exit(0)"`, true, detect.Result{Vitest: true}, []string{"src/a.test.js"}, "")
	if got != `node -e "process.exit(0)"` {
		t.Fatalf("got %q note %s", got, note)
	}
}
