package gitinfo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNoGitUsesExplicitFiles(t *testing.T) {
	dir := t.TempDir()
	info, err := Inspect(dir, []string{"src/a.py", "src/b.py"})
	if err != nil {
		t.Fatal(err)
	}
	if info.InRepo || info.Head != nil {
		t.Fatalf("%+v", info)
	}
	if len(info.Files) != 2 || info.Files[0].Action != "modified" {
		t.Fatalf("%+v", info.Files)
	}
}

func TestGitStatus(t *testing.T) {
	if !Exists() {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "t@example.com")
	git(t, dir, "config", "user.name", "t")
	write(t, dir, "a.txt", "a\n")
	git(t, dir, "add", "a.txt")
	git(t, dir, "commit", "-m", "init")
	write(t, dir, "c.txt", "c\n")
	if err := os.Rename(filepath.Join(dir, "a.txt"), filepath.Join(dir, "a-renamed.txt")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")

	info, err := Inspect(dir, []string{"ignored-by-git.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if !info.InRepo || info.Head == nil || *info.Head == "" {
		t.Fatalf("head %+v", info)
	}
	actions := map[string]string{}
	for _, f := range info.Files {
		actions[f.Path] = f.Action
	}
	if actions["a-renamed.txt"] != "renamed" {
		t.Fatalf("rename: %+v", info.Files)
	}
	if actions["c.txt"] != "added" {
		t.Fatalf("add: %+v", info.Files)
	}
	if _, ok := actions["ignored-by-git.txt"]; ok {
		t.Fatal("--files must not replace git status inside a work tree")
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
