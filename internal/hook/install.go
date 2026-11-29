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
description: 没有装上 Cursor 插件时，改代码结束前仍要验收
alwaysApply: true
---

改项目源码的回合，结束前要验收。优先调用 MCP 工具 green-slice 的 verify。没有 MCP 时，在项目根目录运行：

    green-slice verify --json --slice "这一小步要做什么"

结果为 fail 时只修这一步。结果为 unverified 时必须把原因告诉使用者。
没有安装 Git hook 时，这条规则可以被忽略，约束会变弱。
Cursor 没有公开的 Stop 事件，这条规则拦不住一个不调用工具的回合。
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
