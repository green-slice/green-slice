package verify

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/green-slice/green-slice/internal/config"
	"github.com/green-slice/green-slice/internal/detect"
)

func TestInstallPlanSkippedByDefault(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{"scripts":{"test":"node -e \"process.exit(0)\""}}`)
	write(t, dir, "pnpm-lock.yaml", "lockfileVersion: '9.0'\n")
	falseVal := false
	file := config.File{AllowInstall: &falseVal, Detected: &config.Detected{PackageManager: "pnpm"}}
	cmd, note := installPlan(dir, file, true, detect.Result{PackageManager: "pnpm"})
	if cmd != "" || note != "" {
		t.Fatalf("default false should skip silently: cmd=%q note=%q", cmd, note)
	}
}

func TestInstallPlanRunsWhenMissingNodeModules(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{"scripts":{"test":"true"}}`)
	write(t, dir, "pnpm-lock.yaml", "lockfileVersion: '9.0'\n")
	trueVal := true
	file := config.File{AllowInstall: &trueVal, Detected: &config.Detected{PackageManager: "pnpm"}}
	cmd, note := installPlan(dir, file, true, detect.Result{PackageManager: "pnpm"})
	if cmd != "pnpm install" || note != "" {
		t.Fatalf("got cmd=%q note=%q", cmd, note)
	}

	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd, note = installPlan(dir, file, true, detect.Result{PackageManager: "pnpm"})
	if cmd != "" || note == "" {
		t.Fatalf("expected skip note, got cmd=%q note=%q", cmd, note)
	}
}

func TestBuildPlanRequiresScript(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", `{"scripts":{"test":"true"}}`)
	write(t, dir, "pnpm-lock.yaml", "lockfileVersion: '9.0'\n")
	trueVal := true
	file := config.File{AllowFullBuild: &trueVal, Detected: &config.Detected{PackageManager: "pnpm"}}
	cmd, note := buildPlan(dir, file, true, detect.Result{PackageManager: "pnpm"})
	if cmd != "" || note == "" {
		t.Fatalf("no build script: cmd=%q note=%q", cmd, note)
	}

	write(t, dir, "package.json", `{"scripts":{"build":"node -e \"process.exit(0)\"","test":"true"}}`)
	cmd, note = buildPlan(dir, file, true, detect.Result{PackageManager: "pnpm"})
	if cmd != "pnpm run build" || note != "" {
		t.Fatalf("got cmd=%q note=%q", cmd, note)
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
