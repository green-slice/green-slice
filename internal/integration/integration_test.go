package integration

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

var binPath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "green-slice-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binPath = filepath.Join(dir, "green-slice")
	cmd := exec.Command("go", "build", "-o", binPath, "./cmd/green-slice")
	cmd.Dir = moduleRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestNodePass(t *testing.T) {
	dir := copyFixture(t, "node-pass")
	stdout, stderr, code := run(t, dir, "detect")
	if code != 0 {
		t.Fatalf("detect %d\n%s\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "What will run by default") || !strings.Contains(stdout, "npm test") {
		t.Fatalf("detect output:\n%s", stdout)
	}
	stdout, stderr, code = run(t, dir, "--json", "verify", "--slice", "示例通过")
	if code != 0 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec := decode(t, stdout)
	if rec["result"] != "pass" {
		t.Fatalf("result %#v", rec["result"])
	}
	validate(t, []byte(stdout))
	if rec["git_head"] != nil {
		t.Fatalf("git_head %#v", rec["git_head"])
	}
	out, errOut, code := run(t, dir, "receipt")
	if code != 0 {
		t.Fatalf("receipt %d %s", code, errOut)
	}
	if !strings.Contains(out, `"result": "pass"`) {
		t.Fatalf("receipt %s", out)
	}
}

func TestNodeFail(t *testing.T) {
	dir := copyFixture(t, "node-fail")
	if _, stderr, code := run(t, dir, "detect"); code != 0 {
		t.Fatal(stderr)
	}
	stdout, stderr, code := run(t, dir, "--json", "verify", "--slice", "示例失败")
	if code != 1 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec := decode(t, stdout)
	if rec["result"] != "fail" {
		t.Fatalf("%#v", rec["result"])
	}
	validate(t, []byte(stdout))
	cmds := rec["commands"].([]any)
	cmd := cmds[0].(map[string]any)
	if cmd["exit_code"].(float64) != 1 || cmd["timed_out"].(bool) {
		t.Fatalf("command %#v", cmd)
	}
}

func TestPythonPass(t *testing.T) {
	dir := copyFixture(t, "python-pass")
	stdout, stderr, code := run(t, dir, "detect")
	if code != 0 {
		t.Fatalf("detect %d\n%s\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "make test") {
		t.Fatalf("detect:\n%s", stdout)
	}
	stdout, stderr, code = run(t, dir, "--json", "verify", "--slice", "python 通过")
	if code != 0 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec := decode(t, stdout)
	if rec["result"] != "pass" {
		t.Fatalf("%#v notes %#v", rec["result"], rec["notes"])
	}
	validate(t, []byte(stdout))
}

func TestPythonEmpty(t *testing.T) {
	dir := copyFixture(t, "python-empty")
	if _, stderr, code := run(t, dir, "detect"); code != 0 {
		t.Fatal(stderr)
	}
	stdout, stderr, code := run(t, dir, "--json", "verify", "--slice", "没有测试")
	if code != 2 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec := decode(t, stdout)
	if rec["result"] != "unverified" || rec["unverified_reason"] != "no_test_command" {
		t.Fatalf("%#v", rec)
	}
	validate(t, []byte(stdout))
	if !strings.Contains(stderr, "Next: add a test command") {
		t.Fatalf("stderr %s", stderr)
	}

	stdout, stderr, code = run(t, dir, "--json", "verify", "--slice", "没有测试", "--allow-unverified")
	if code != 0 {
		t.Fatalf("allow %d\n%s\n%s", code, stdout, stderr)
	}
	rec = decode(t, stdout)
	if rec["unverified_reason"] != "no_test_command" {
		t.Fatalf("%#v", rec["unverified_reason"])
	}
}

func TestVerifyLint(t *testing.T) {
	dir := t.TempDir()
	body := "test: node -e \"process.exit(0)\"\nlint: node -e \"process.exit(0)\"\ntimeout_seconds: 30\n"
	if err := os.WriteFile(filepath.Join(dir, ".green-slice.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := run(t, dir, "--json", "verify", "--slice", "lint pass", "--lint")
	if code != 0 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec := decode(t, stdout)
	if rec["result"] != "pass" {
		t.Fatalf("%#v", rec["result"])
	}
	cmds := rec["commands"].([]any)
	if len(cmds) != 2 {
		t.Fatalf("commands %#v", cmds)
	}
	validate(t, []byte(stdout))

	body = "test: node -e \"process.exit(0)\"\nlint: node -e \"process.exit(1)\"\ntimeout_seconds: 30\n"
	if err := os.WriteFile(filepath.Join(dir, ".green-slice.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code = run(t, dir, "--json", "verify", "--slice", "lint fail", "--lint")
	if code != 1 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec = decode(t, stdout)
	if rec["result"] != "fail" {
		t.Fatalf("%#v", rec["result"])
	}
	validate(t, []byte(stdout))
}

func TestTimeoutKillsCommand(t *testing.T) {
	dir := t.TempDir()
	marker := "GREEN_SLICE_TIMEOUT_MARKER"
	body := "test: node -e \"setTimeout(() => {}, 60000); /* " + marker + " */\"\ntimeout_seconds: 60\n"
	if err := os.WriteFile(filepath.Join(dir, ".green-slice.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := run(t, dir, "--timeout", "1", "--json", "verify", "--slice", "超时")
	if code != 2 {
		t.Fatalf("verify %d\n%s\n%s", code, stdout, stderr)
	}
	rec := decode(t, stdout)
	if rec["result"] != "unverified" || rec["unverified_reason"] != "timeout" {
		t.Fatalf("%#v", rec)
	}
	cmds := rec["commands"].([]any)
	cmd := cmds[0].(map[string]any)
	if cmd["timed_out"] != true || cmd["exit_code"] != nil {
		t.Fatalf("command %#v", cmd)
	}
	validate(t, []byte(stdout))
	if out, err := exec.Command("pgrep", "-f", marker).CombinedOutput(); err == nil {
		t.Fatalf("process still running:\n%s", out)
	}
}

func run(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	}
	t.Fatalf("run: %v\n%s", err, stderr.String())
	return "", "", 2
}

func decode(t *testing.T, stdout string) map[string]any {
	t.Helper()
	var rec map[string]any
	if err := json.Unmarshal([]byte(stdout), &rec); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	return rec
}

func validate(t *testing.T, data []byte) {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	schemaPath := filepath.Join(moduleRoot(), "schemas", "receipt.schema.json")
	sch, err := compiler.Compile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := sch.Validate(inst); err != nil {
		t.Fatalf("schema: %v\n%s", err, data)
	}
}

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join(moduleRoot(), "testdata", name)
	dst := t.TempDir()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, body, info.Mode())
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func moduleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("go.mod not found")
		}
		dir = parent
	}
}
