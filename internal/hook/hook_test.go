package hook

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/green-slice/green-slice/internal/gitinfo"
	"github.com/green-slice/green-slice/internal/receipt"
)

func TestCleanTreeAllows(t *testing.T) {
	dir := gitRepo(t)
	msg, code := Check(dir)
	if code != 0 || !strings.Contains(msg, "No uncommitted changes") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestMissingReceiptRejects(t *testing.T) {
	dir := gitRepo(t)
	write(t, dir, "a.txt", "changed\n")
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "No receipt") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestFailRejects(t *testing.T) {
	dir := dirtyWithReceipt(t, "fail", nil)
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "fail") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestFreshPassAllows(t *testing.T) {
	dir := dirtyWithReceipt(t, "pass", nil)
	msg, code := Check(dir)
	if code != 0 {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestFreshUnverifiedAllows(t *testing.T) {
	reason := "no_test_command"
	dir := dirtyWithReceipt(t, "unverified", &reason)
	if _, code := Check(dir); code != 0 {
		t.Fatal(code)
	}
}

func TestStaleAfterSameFileEdit(t *testing.T) {
	dir := dirtyWithReceipt(t, "pass", nil)
	write(t, dir, "a.txt", "changed\nagain\n")
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "file contents") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestOldReceiptWithoutHashRejects(t *testing.T) {
	dir := dirtyWithReceipt(t, "pass", nil)
	rec, err := receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	rec.SchemaVersion = 1
	rec.ContentHash = ""
	if err := receipt.Write(dir, rec); err != nil {
		t.Fatal(err)
	}
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "no content hash") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestStaleAfterAnotherEdit(t *testing.T) {
	dir := dirtyWithReceipt(t, "pass", nil)
	write(t, dir, "b.txt", "more\n")
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "HEAD or the changed files") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestUnbornHeadAllowsMatchingReceipt(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "t@example.com")
	git(t, dir, "config", "user.name", "t")
	write(t, dir, "a.txt", "first\n")
	info, err := gitinfo.Inspect(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if info.Head != nil {
		t.Fatalf("expected unborn HEAD, got %s", *info.Head)
	}
	files := make([]receipt.FileChange, 0, len(info.Files))
	for _, f := range info.Files {
		files = append(files, receipt.FileChange{Path: f.Path, Action: f.Action})
	}
	hash, err := gitinfo.ContentHash(dir, info.Files)
	if err != nil {
		t.Fatal(err)
	}
	if err := receipt.Write(dir, receipt.Receipt{
		SchemaVersion: 2,
		Slice:         "第一次提交",
		RepoRoot:      dir,
		GitHead:       nil,
		FilesChanged:  files,
		ContentHash:   hash,
		Commands:      []receipt.Command{},
		Result:        "pass",
		Notes:         []string{},
	}); err != nil {
		t.Fatal(err)
	}
	msg, code := Check(dir)
	if code != 0 {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestStaleHead(t *testing.T) {
	dir := dirtyWithReceipt(t, "pass", nil)
	rec, err := receipt.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	bogus := "0000000"
	rec.GitHead = &bogus
	if err := receipt.Write(dir, rec); err != nil {
		t.Fatal(err)
	}
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "HEAD or the changed files") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func dirtyWithReceipt(t *testing.T, result string, reason *string) string {
	t.Helper()
	dir := gitRepo(t)
	write(t, dir, "a.txt", "changed\n")
	info, err := gitinfo.Inspect(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	files := make([]receipt.FileChange, 0, len(info.Files))
	for _, f := range info.Files {
		files = append(files, receipt.FileChange{Path: f.Path, Action: f.Action})
	}
	hash, err := gitinfo.ContentHash(dir, info.Files)
	if err != nil {
		t.Fatal(err)
	}
	err = receipt.Write(dir, receipt.Receipt{
		SchemaVersion:    2,
		Slice:            "这一小步",
		RepoRoot:         dir,
		GitHead:          info.Head,
		FilesChanged:     files,
		ContentHash:      hash,
		Commands:         []receipt.Command{},
		Result:           result,
		UnverifiedReason: reason,
		Notes:            []string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "t@example.com")
	git(t, dir, "config", "user.name", "t")
	write(t, dir, "README.md", "ok\n")
	git(t, dir, "add", "README.md")
	git(t, dir, "commit", "-m", "init")
	return dir
}

func TestResolveBinaryFallsBack(t *testing.T) {
	old := lookExecutable
	lookExecutable = func() (string, error) { return "", errors.New("missing") }
	t.Cleanup(func() { lookExecutable = old })
	bin, ok := resolveBinary()
	if ok || bin != "green-slice" {
		t.Fatalf("bin %q ok %v", bin, ok)
	}
	script := ScriptFor(bin)
	if !strings.Contains(script, "exec 'green-slice' hook pre-commit") || !Ours(script) {
		t.Fatal(script)
	}
}

func TestInstallHooksGitTimeoutKillsChildren(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	selfPath := filepath.Join(dir, "self.pid")
	childPath := filepath.Join(dir, "child.pid")
	script := "#!/bin/sh\necho $$ > " + strconv.Quote(selfPath) + "\nsleep 30 &\necho $! > " + strconv.Quote(childPath) + "\nwait\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	oldPath := os.Getenv("PATH")
	oldTimeout := hooksGitTimeout
	t.Cleanup(func() {
		os.Setenv("PATH", oldPath)
		hooksGitTimeout = oldTimeout
	})
	if err := os.Setenv("PATH", bin+string(os.PathListSeparator)+oldPath); err != nil {
		t.Fatal(err)
	}
	hooksGitTimeout = 400 * time.Millisecond
	start := time.Now()
	msg, code := Install(t.TempDir())
	elapsed := time.Since(start)
	if code != 2 || !strings.Contains(msg, "git timed out reading the hooks directory") {
		t.Fatalf("code %d msg %s", code, msg)
	}
	if elapsed > 3*time.Second {
		t.Fatalf("took %s, child kept the call open", elapsed)
	}
	self := pidFile(t, selfPath)
	child := pidFile(t, childPath)
	if !deadWithin(self, 2*time.Second) {
		t.Fatalf("git %d still alive", self)
	}
	if !deadWithin(child, 2*time.Second) {
		t.Fatalf("child %d still alive", child)
	}
}

func TestInstallReportsHooksGitTimeout(t *testing.T) {
	old := readHooksGit
	readHooksGit = func(string) ([]byte, error) {
		return nil, fmt.Errorf("git timed out reading the hooks directory")
	}
	t.Cleanup(func() { readHooksGit = old })
	msg, code := Install(t.TempDir())
	if code != 2 || !strings.Contains(msg, "git timed out reading the hooks directory") {
		t.Fatalf("code %d msg %s", code, msg)
	}
}

func TestScriptQuotesSpaces(t *testing.T) {
	script := ScriptFor("/tmp/my bin/green-slice")
	if !strings.Contains(script, "exec '/tmp/my bin/green-slice' hook pre-commit") {
		t.Fatal(script)
	}
}

func pidFile(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func deadWithin(pid int, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for {
		if !alive(pid) {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func alive(pid int) bool {
	if zombie(pid) {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil
}

func zombie(pid int) bool {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	text := string(data)
	i := strings.LastIndex(text, ")")
	if i < 0 || i+2 >= len(text) {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(text[i+1:]), "Z")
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
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
