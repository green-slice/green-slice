package hook

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/green-slice/green-slice/internal/gitinfo"
	"github.com/green-slice/green-slice/internal/receipt"
)

func TestCleanTreeAllows(t *testing.T) {
	dir := gitRepo(t)
	msg, code := Check(dir)
	if code != 0 || !strings.Contains(msg, "没有未提交改动") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestMissingReceiptRejects(t *testing.T) {
	dir := gitRepo(t)
	write(t, dir, "a.txt", "changed\n")
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "没有回执") {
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
	if code != 2 || !strings.Contains(msg, "内容") {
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
	if code != 2 || !strings.Contains(msg, "内容哈希") {
		t.Fatalf("code %d %s", code, msg)
	}
}

func TestStaleAfterAnotherEdit(t *testing.T) {
	dir := dirtyWithReceipt(t, "pass", nil)
	write(t, dir, "b.txt", "more\n")
	msg, code := Check(dir)
	if code != 2 || !strings.Contains(msg, "过期") {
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
	if code != 2 || !strings.Contains(msg, "过期") {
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

func TestScriptQuotesSpaces(t *testing.T) {
	script := ScriptFor("/tmp/my bin/green-slice")
	if !strings.Contains(script, "exec '/tmp/my bin/green-slice' hook pre-commit") {
		t.Fatal(script)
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
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
