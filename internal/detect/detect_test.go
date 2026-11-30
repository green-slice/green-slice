package detect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/green-slice/green-slice/internal/config"
)

func TestNodeOnlyNpmTest(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	file, res := apply(t, dir, false)
	test, _ := file.TestValue()
	if test != "npm test" {
		t.Fatalf("test %q", test)
	}
	if _, ok := file.LintValue(); ok {
		t.Fatal("lint should be absent")
	}
	if res.Language != "node" || res.PackageManager != "npm" {
		t.Fatalf("lang %s pm %s", res.Language, res.PackageManager)
	}
	assertReport(t, file, res)
}

func TestNodeTestAndLint(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{
		"scripts": {
			"test": "node -e \"process.exit(0)\"",
			"test:unit": "node -e \"process.exit(0)\"",
			"lint": "node -e \"process.exit(0)\""
		}
	}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	file, res := apply(t, dir, false)
	test, _ := file.TestValue()
	lint, _ := file.LintValue()
	if test != "npm test" {
		t.Fatalf("test %q", test)
	}
	if lint != "npm run lint" {
		t.Fatalf("lint %q", lint)
	}
	if !contains(res.TestCandidates, "npm run test:unit") {
		t.Fatalf("candidates %v", res.TestCandidates)
	}
	report := assertReport(t, file, res)
	if !strings.Contains(report, "npm run test:unit") {
		t.Fatalf("report missing extra candidate:\n%s", report)
	}
}

func TestPythonPytest(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "pyproject.toml", "[project]\nname = \"demo\"\nversion = \"0.0.1\"\ndependencies = [\"pytest>=7\"]\n")
	writeFile(t, dir, "pytest.ini", "[pytest]\n")
	file, res := apply(t, dir, false)
	test, _ := file.TestValue()
	if test != "pytest" {
		t.Fatalf("test %q candidates %v", test, res.TestCandidates)
	}
	if res.Language != "python" {
		t.Fatalf("language %s", res.Language)
	}
	assertReport(t, file, res)
}

func TestPythonUsesLocalVenvPytest(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "pyproject.toml", "[project]\nname = \"demo\"\ndependencies = [\"pytest\"]\n")
	writeFile(t, dir, "uv.lock", "")
	bin := filepath.Join(dir, ".venv", "bin", "pytest")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	file, res := apply(t, dir, false)
	test, _ := file.TestValue()
	if test != ".venv/bin/pytest" {
		t.Fatalf("test %q candidates %v", test, res.TestCandidates)
	}
}

func TestPythonUvWithoutVenvExplains(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "pyproject.toml", "[project]\nname = \"demo\"\ndependencies = [\"pytest\"]\n")
	writeFile(t, dir, "uv.lock", "")
	_, res := apply(t, dir, false)
	if res.DefaultTest != "pytest" {
		t.Fatalf("default %q", res.DefaultTest)
	}
	joined := strings.Join(res.Notes, "\n")
	if !strings.Contains(joined, "Did not install") {
		t.Fatalf("notes %v", res.Notes)
	}
}

func TestPythonEmpty(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "pyproject.toml", "[project]\nname = \"empty\"\nversion = \"0.0.1\"\n")
	file, res := apply(t, dir, false)
	if _, ok := file.TestValue(); ok {
		t.Fatal("empty python repo should not invent a test command")
	}
	if res.Language != "python" {
		t.Fatalf("language %s", res.Language)
	}
	if res.DefaultTest != "" {
		t.Fatalf("default %q", res.DefaultTest)
	}
	assertReport(t, file, res)
}

func TestHandwrittenTestWins(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(1)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	hand := "node -e \"process.exit(0)\""
	timeout := 15
	install := false
	build := false
	if err := config.Save(dir, config.File{
		Test:           &hand,
		TimeoutSeconds: &timeout,
		AllowInstall:   &install,
		AllowFullBuild: &build,
	}); err != nil {
		t.Fatal(err)
	}
	file, _ := apply(t, dir, false)
	test, _ := file.TestValue()
	if test != hand {
		t.Fatalf("handwritten test overwritten: %q", test)
	}
	if file.Timeout() != 15 {
		t.Fatalf("timeout %d", file.Timeout())
	}

	forced, res := apply(t, dir, true)
	test, _ = forced.TestValue()
	if test != "npm test" {
		t.Fatalf("force test %q", test)
	}
	if res.DefaultTest != "npm test" {
		t.Fatalf("default %q", res.DefaultTest)
	}
	if forced.Timeout() != 15 {
		t.Fatalf("force should keep timeout, got %d", forced.Timeout())
	}
}

func TestHandwrittenNarrowSurvivesForce(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	hand := "pnpm test"
	tmpl := "node scripts/test.mjs {files}"
	timeout := 30
	install := false
	build := false
	if err := config.Save(dir, config.File{
		Test:           &hand,
		Narrow:         &tmpl,
		TimeoutSeconds: &timeout,
		AllowInstall:   &install,
		AllowFullBuild: &build,
	}); err != nil {
		t.Fatal(err)
	}
	forced, _ := apply(t, dir, true)
	narrow, ok := forced.NarrowValue()
	if !ok || narrow != tmpl {
		t.Fatalf("force dropped narrow: ok=%v value=%q", ok, narrow)
	}
}

func TestMakefileOnlyWhenLanguageScriptsMissing(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile", "test:\n\tpython3 -c 'raise SystemExit(0)'\nlint:\n\tpython3 -c 'raise SystemExit(0)'\n")
	file, res := apply(t, dir, false)
	test, _ := file.TestValue()
	if test != "make test" {
		t.Fatalf("test %q", test)
	}
	lint, _ := file.LintValue()
	if lint != "make lint" {
		t.Fatalf("lint %q", lint)
	}
	if res.Language != "unknown" {
		t.Fatalf("language %s", res.Language)
	}

	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	writeFile(t, dir, "package-lock.json", `{"name":"t","lockfileVersion":3}`)
	file, res = apply(t, dir, true)
	test, _ = file.TestValue()
	if test != "npm test" {
		t.Fatalf("node script should beat makefile, got %q", test)
	}
	if !contains(res.TestCandidates, "make test") {
		t.Fatalf("makefile should stay a candidate: %v", res.TestCandidates)
	}
}

func TestPoetryScriptBeatsPytest(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "pyproject.toml", `
[tool.poetry.dependencies]
pytest = "^7"

[tool.poetry.scripts]
test = "demo:main"
`)
	writeFile(t, dir, "poetry.lock", "# lock\n")
	_, res := apply(t, dir, false)
	if res.DefaultTest != "poetry run test" {
		t.Fatalf("default %q candidates %v", res.DefaultTest, res.TestCandidates)
	}
	if !contains(res.TestCandidates, "pytest") {
		t.Fatalf("pytest should remain a candidate: %v", res.TestCandidates)
	}
	if res.PackageManager != "poetry" {
		t.Fatalf("pm %s", res.PackageManager)
	}
}

func TestUnknownPackageManagerDoesNotInventNpm(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	file, res := apply(t, dir, false)
	if _, ok := file.TestValue(); ok {
		t.Fatal("should not invent npm test without a lockfile")
	}
	if res.PackageManager != "unknown" || res.Language != "node" {
		t.Fatalf("lang %s pm %s", res.Language, res.PackageManager)
	}
	report := detectReport(file, res)
	if !strings.Contains(report, "Did not invent") {
		t.Fatalf("report:\n%s", report)
	}
}

func apply(t *testing.T, dir string, force bool) (config.File, Result) {
	t.Helper()
	file, res, err := Apply(dir, force)
	if err != nil {
		t.Fatal(err)
	}
	return file, res
}

func assertReport(t *testing.T, file config.File, res Result) string {
	t.Helper()
	report := detectReport(file, res)
	if !strings.Contains(report, "What will run by default") || !strings.Contains(report, "What else was found") {
		t.Fatalf("report missing headings:\n%s", report)
	}
	return report
}

func detectReport(file config.File, res Result) string {
	return FormatReport(file, res)
}

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
