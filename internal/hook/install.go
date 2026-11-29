package hook

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// FallbackRule is the local Cursor rule init writes when the plugin is not what
// enforces the loop. It says the constraint is weaker without a Git hook.
const FallbackRule = `---
description: When the Cursor plugin is not installed, still accept before ending a code-change turn
alwaysApply: true
---

Before ending a turn that edits project source, accept. Prefer the green-slice MCP tool verify. Without MCP, run at the project root:

    green-slice verify --json --slice "what this step does"

On fail, fix only this step. On unverified, tell the user why.
Without a Git hook, this rule can be ignored and the constraint is weaker.
Cursor has no public Stop event. This rule cannot block a turn that never calls a tool.
`

// WriteRule writes the fallback rule. It replaces a previous copy from init.
func WriteRule(root string) error {
	path := filepath.Join(root, ".cursor", "rules", "green-slice.mdc")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(FallbackRule), 0o644)
}

// Install writes pre-commit where git will actually look. An unrelated existing hook is left in place.
func Install(root string) (string, int) {
	hooksDir, err := hooksDirectory(root)
	if err != nil {
		return fmt.Sprintf("internal error: failed to read the hooks directory: %v\nNext: make sure this is a git repository, then run green-slice init --yes again\n", err), 2
	}
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return "internal error: could not create the hooks directory. Next: check that the directory is writable.\n", 2
	}
	path := filepath.Join(hooksDir, "pre-commit")
	if data, err := os.ReadFile(path); err == nil && !Ours(string(data)) {
		return "Another pre-commit hook already exists (" + path + "). Did not overwrite it. Next: add `green-slice hook pre-commit` to the existing hook, or move that file and run green-slice init --yes again\n", 2
	}
	bin, resolved := resolveBinary()
	if err := os.WriteFile(path, []byte(ScriptFor(bin)), 0o755); err != nil {
		return "internal error: failed to write pre-commit. Next: check that the hooks directory is writable.\n", 2
	}
	msg := "Installed the pre-commit hook at " + path + ". When there are uncommitted changes, a missing, stale, or fail receipt rejects the commit; a fresh unverified receipt is allowed."
	if !resolved {
		msg += " Could not resolve an absolute path for green-slice, so the hook calls the command on PATH. Next: put green-slice on PATH."
	}
	return msg + "\n", 0
}

var lookExecutable = os.Executable

func resolveBinary() (string, bool) {
	exe, err := lookExecutable()
	if err != nil {
		return "green-slice", false
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil || !filepath.IsAbs(resolved) {
		if filepath.IsAbs(exe) {
			return exe, true
		}
		return "green-slice", false
	}
	return resolved, true
}

var hooksGitTimeout = 15 * time.Second

var readHooksGit = func(root string) ([]byte, error) {
	cmd := exec.Command("git", "rev-parse", "--git-path", "hooks")
	cmd.Dir = root
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	wait := make(chan error, 1)
	go func() { wait <- cmd.Wait() }()
	select {
	case err := <-wait:
		if err != nil {
			return nil, err
		}
		return stdout.Bytes(), nil
	case <-time.After(hooksGitTimeout):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-wait
		return nil, fmt.Errorf("git timed out reading the hooks directory")
	}
}

func hooksDirectory(root string) (string, error) {
	out, err := readHooksGit(root)
	if err != nil {
		return "", err
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		return "", fmt.Errorf("git did not return a hooks directory")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir, nil
}
