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
		return fmt.Sprintf("内部错误：读取 hooks 目录失败：%v\n下一步：确认这是 git 仓库后重新运行 green-slice init --yes\n", err), 2
	}
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return "内部错误：无法创建 hooks 目录。下一步：检查该目录是否可写。\n", 2
	}
	path := filepath.Join(hooksDir, "pre-commit")
	if data, err := os.ReadFile(path); err == nil && !Ours(string(data)) {
		return "已有别的 pre-commit hook（" + path + "），没有覆盖。下一步：把 `green-slice hook pre-commit` 加进现有 hook，或移走该文件后重新运行 green-slice init --yes\n", 2
	}
	bin, resolved := resolveBinary()
	if err := os.WriteFile(path, []byte(ScriptFor(bin)), 0o755); err != nil {
		return "内部错误：写入 pre-commit 失败。下一步：检查 hooks 目录是否可写。\n", 2
	}
	msg := "已安装 pre-commit hook：" + path + "。有未提交改动时，回执缺失、过期或 fail 会拒绝提交；新鲜的 unverified 可以提交。"
	if !resolved {
		msg += " 未能解析 green-slice 的绝对路径，hook 调用 PATH 里的命令。下一步：把 green-slice 加入 PATH。"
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
		return nil, fmt.Errorf("git 读取 hooks 目录超时")
	}
}

func hooksDirectory(root string) (string, error) {
	out, err := readHooksGit(root)
	if err != nil {
		return "", err
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		return "", fmt.Errorf("git 没有返回 hooks 目录")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir, nil
}
