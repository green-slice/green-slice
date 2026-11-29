package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitNoHook(t *testing.T) {
	dir := t.TempDir()
	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "init", "--no-hook"})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".cursor", "rules", "green-slice.mdc")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
		t.Fatal("hook should not be installed")
	}
}

func TestInitYesInstallsHook(t *testing.T) {
	dir := gitRepo(t)
	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "init", "--yes"})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out.String(), errOut.String())
	}
	body, err := os.ReadFile(filepath.Join(dir, ".git", "hooks", "pre-commit"))
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if resolved, symErr := filepath.EvalSymlinks(exe); symErr == nil {
		exe = resolved
	}
	if !strings.Contains(string(body), "green-slice hook pre-commit") || !strings.Contains(string(body), exe) {
		t.Fatalf("hook:\n%s", body)
	}
	info, err := os.Stat(filepath.Join(dir, ".git", "hooks", "pre-commit"))
	if err != nil || info.Mode()&0o111 == 0 {
		t.Fatalf("hook should be executable: %v", info)
	}
}

func TestInitRefusesForeignHook(t *testing.T) {
	dir := gitRepo(t)
	path := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "#!/bin/sh\necho other\n"
	if err := os.WriteFile(path, []byte(original), 0o755); err != nil {
		t.Fatal(err)
	}
	_, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "init", "--yes"})
	if code != 2 || !strings.Contains(errOut.String(), "Did not overwrite") {
		t.Fatalf("code %d %s", code, errOut.String())
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != original {
		t.Fatalf("hook changed: %s", body)
	}
}

func TestInitUsesHooksPath(t *testing.T) {
	dir := gitRepo(t)
	if err := os.MkdirAll(filepath.Join(dir, ".husky"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "config", "core.hooksPath", ".husky")
	out, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "init", "--yes"})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out.String(), errOut.String())
	}
	body, err := os.ReadFile(filepath.Join(dir, ".husky", "pre-commit"))
	if err != nil || !strings.Contains(string(body), "green-slice hook pre-commit") {
		t.Fatalf("hooksPath install: %v\n%s", err, body)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
		t.Fatal("hook was written to .git/hooks even though core.hooksPath is set")
	}
	if !strings.Contains(out.String(), ".husky") {
		t.Fatalf("message should name the real path:\n%s", out.String())
	}
}

func TestInitRefusesForeignHookOnHooksPath(t *testing.T) {
	dir := gitRepo(t)
	path := filepath.Join(dir, ".husky", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "#!/bin/sh\necho husky\n"
	if err := os.WriteFile(path, []byte(original), 0o755); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "config", "core.hooksPath", ".husky")
	_, errOut := capture(t)
	code := Main([]string{"--cwd", dir, "init", "--yes"})
	if code != 2 || !strings.Contains(errOut.String(), ".husky") {
		t.Fatalf("code %d %s", code, errOut.String())
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != original {
		t.Fatalf("foreign hook changed: %s", body)
	}
}

func TestInitInstallsHookInWorktree(t *testing.T) {
	parent := t.TempDir()
	main := filepath.Join(parent, "main")
	if err := os.MkdirAll(main, 0o755); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, main, "init")
	gitCmd(t, main, "config", "user.email", "t@example.com")
	gitCmd(t, main, "config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(main, "README.md"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, main, "add", "README.md")
	gitCmd(t, main, "commit", "-m", "init")
	wt := filepath.Join(parent, "wt")
	gitCmd(t, main, "worktree", "add", "--detach", wt)
	info, err := os.Stat(filepath.Join(wt, ".git"))
	if err != nil || info.IsDir() {
		t.Fatalf(".git should be a file in a worktree: %v", info)
	}
	out, errOut := capture(t)
	code := Main([]string{"--cwd", wt, "init", "--yes"})
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out.String(), errOut.String())
	}
	cmd := exec.Command("git", "rev-parse", "--git-path", "hooks")
	cmd.Dir = wt
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	hooks := strings.TrimSpace(string(raw))
	if !filepath.IsAbs(hooks) {
		hooks = filepath.Join(wt, hooks)
	}
	body, err := os.ReadFile(filepath.Join(hooks, "pre-commit"))
	if err != nil || !strings.Contains(string(body), "green-slice hook pre-commit") {
		t.Fatalf("worktree hook %s: %v\n%s", hooks, err, body)
	}
	if !strings.Contains(out.String(), hooks) {
		t.Fatalf("message should name %s:\n%s", hooks, out.String())
	}
}

func TestInitPromptDecline(t *testing.T) {
	dir := gitRepo(t)
	out, _ := capture(t)
	old := stdin
	stdin = strings.NewReader("n\n")
	t.Cleanup(func() { stdin = old })
	code := Main([]string{"--cwd", dir, "init"})
	if code != 0 || !strings.Contains(out.String(), "Did not install the hook") {
		t.Fatalf("code %d %s", code, out.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "hooks", "pre-commit")); !os.IsNotExist(err) {
		t.Fatal("declined init should not install a hook")
	}
}

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	gitCmd(t, dir, "config", "user.email", "t@example.com")
	gitCmd(t, dir, "config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "README.md")
	gitCmd(t, dir, "commit", "-m", "init")
	return dir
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
