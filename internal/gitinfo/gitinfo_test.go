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

func TestContentHashChangesWhenBytesChange(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.txt", "one\n")
	files := []Change{{Path: "a.txt", Action: "modified"}}
	first, err := ContentHash(dir, files)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ContentHash(dir, []Change{{Path: "a.txt", Action: "modified"}})
	if err != nil || again != first {
		t.Fatalf("stable hash %s vs %s err %v", first, again, err)
	}
	write(t, dir, "a.txt", "two\n")
	changed, err := ContentHash(dir, files)
	if err != nil || changed == first {
		t.Fatalf("content change was not hashed: %s", changed)
	}
	deleted, err := ContentHash(dir, []Change{{Path: "a.txt", Action: "deleted"}})
	if err != nil || deleted == changed {
		t.Fatalf("deleted hash %s", deleted)
	}
}

func TestContentHashSymlinkDoesNotFollow(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "target.txt", "body\n")
	if err := os.Symlink("target.txt", filepath.Join(dir, "link.txt")); err != nil {
		t.Fatal(err)
	}
	files := []Change{{Path: "link.txt", Action: "added"}}
	first, err := ContentHash(dir, files)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "target.txt", "other\n")
	again, err := ContentHash(dir, files)
	if err != nil || again != first {
		t.Fatalf("symlink hash followed the target: %s vs %s", first, again)
	}
}

func TestContentHashUsesRepositoryRoot(t *testing.T) {
	if !Exists() {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	git(t, dir, "init")
	write(t, dir, "top.txt", "top\n")
	if err := os.MkdirAll(filepath.Join(dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "pkg/inner.txt", "inner\n")
	fromRoot, err := Inspect(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	rootHash, err := ContentHash(dir, fromRoot.Files)
	if err != nil {
		t.Fatal(err)
	}
	subHash, err := ContentHash(filepath.Join(dir, "pkg"), fromRoot.Files)
	if err != nil || subHash != rootHash {
		t.Fatalf("subdir hash %s root %s err %v", subHash, rootHash, err)
	}
}

func TestSubmoduleDirtyHashDoesNotFail(t *testing.T) {
	if !Exists() {
		t.Skip("git is not installed")
	}
	parent := t.TempDir()
	child := filepath.Join(parent, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, child, "init")
	git(t, child, "config", "user.email", "t@example.com")
	git(t, child, "config", "user.name", "t")
	write(t, child, "lib.txt", "one\n")
	git(t, child, "add", "lib.txt")
	git(t, child, "commit", "-m", "lib")
	main := filepath.Join(parent, "main")
	if err := os.MkdirAll(main, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, main, "init")
	git(t, main, "config", "user.email", "t@example.com")
	git(t, main, "config", "user.name", "t")
	write(t, main, "README.md", "ok\n")
	git(t, main, "add", "README.md")
	git(t, main, "commit", "-m", "init")
	git(t, main, "-c", "protocol.file.allow=always", "submodule", "add", child, "sub")
	info, err := Inspect(main, nil)
	if err != nil {
		t.Fatal(err)
	}
	first, err := ContentHash(main, info.Files)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(main, "sub"), "lib.txt", "two\n")
	info, err = Inspect(main, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ContentHash(main, info.Files)
	if err != nil || second == first {
		t.Fatalf("dirty submodule hash %s -> %s err %v files %+v", first, second, err, info.Files)
	}
	t.Setenv("GIT_INDEX_FILE", ".git/index")
	t.Setenv("GIT_DIR", ".git")
	withEnv, err := ContentHash(main, info.Files)
	if err != nil || withEnv != second {
		t.Fatalf("inherited git env changed hash or failed: %s vs %s err %v", withEnv, second, err)
	}
	write(t, filepath.Join(main, "sub"), "lib.txt", "three\n")
	info, err = Inspect(main, nil)
	if err != nil {
		t.Fatal(err)
	}
	third, err := ContentHash(main, info.Files)
	if err != nil || third == second {
		t.Fatalf("already-dirty submodule content was not hashed: %s -> %s err %v", second, third, err)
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
