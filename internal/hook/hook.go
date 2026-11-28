// Package hook decides whether a commit may proceed from the latest receipt.
package hook

import (
	"fmt"
	"strings"

	"github.com/green-slice/green-slice/internal/gitinfo"
	"github.com/green-slice/green-slice/internal/receipt"
)

// ScriptFor is the pre-commit file init installs. bin is the green-slice to exec.
func ScriptFor(bin string) string {
	if bin == "" {
		bin = "green-slice"
	}
	return "#!/bin/sh\n# Installed by green-slice init.\n# green-slice hook pre-commit\nexec " + shellQuote(bin) + " hook pre-commit\n"
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Marker identifies a hook this project installed.
const Marker = "green-slice hook pre-commit"

// Check looks at the work tree. A clean tree is allowed. A dirty tree needs a
// fresh receipt that is not fail. A fresh unverified receipt is allowed.
func Check(root string) (message string, code int) {
	info, err := gitinfo.Inspect(root, nil)
	if err != nil {
		return fmt.Sprintf("内部错误：读取 git 状态失败：%v\n下一步：确认 git 可用后重新提交。\n", err), 2
	}
	if !info.InRepo {
		return "不是 git 仓库，hook 不拦截。\n", 0
	}
	if len(info.Files) == 0 {
		return "工作区没有未提交改动，hook 放行。\n", 0
	}
	rec, err := receipt.Read(root)
	if err != nil {
		if receipt.Missing(err) {
			return "没有回执，拒绝提交。下一步：先运行 green-slice verify --slice \"这一小步要做什么\"\n", 2
		}
		return fmt.Sprintf("回执无法读取：%v\n下一步：重新运行 green-slice verify --slice \"这一小步要做什么\"\n", err), 2
	}
	if rec.Result == "fail" {
		return "回执结果是 fail，拒绝提交。下一步：只修这一小步，然后重新运行 green-slice verify --slice \"" + rec.Slice + "\"\n", 2
	}
	if rec.Result != "pass" && rec.Result != "unverified" {
		return fmt.Sprintf("回执结果 %q 无法识别，拒绝提交。下一步：重新运行 green-slice verify。\n", rec.Result), 2
	}
	hash, err := gitinfo.ContentHash(root, info.Files)
	if err != nil {
		return fmt.Sprintf("内部错误：计算内容哈希失败：%v\n下一步：确认改动文件仍可读后重新提交。\n", err), 2
	}
	switch why := stale(info, rec, hash); why {
	case "":
		return "回执仍然有效，允许提交。\n", 0
	case "content":
		return "回执已过期：文件内容与验收时不一致，或回执还没有内容哈希，拒绝提交。下一步：重新运行 green-slice verify --slice \"" + rec.Slice + "\"\n", 2
	default:
		return "回执已过期：HEAD 或改动文件与现在的工作区不一致，拒绝提交。下一步：重新运行 green-slice verify --slice \"" + rec.Slice + "\"\n", 2
	}
}

func stale(info gitinfo.Info, rec receipt.Receipt, hash string) string {
	switch {
	case info.Head == nil && rec.GitHead == nil:
		// A new repository has no commit yet. Both sides are unborn, so compare paths and content.
	case info.Head == nil || rec.GitHead == nil:
		return "head"
	case *info.Head != *rec.GitHead:
		return "head"
	}
	if !samePaths(info.Files, rec.FilesChanged) {
		return "paths"
	}
	if rec.SchemaVersion < 2 || rec.ContentHash == "" || rec.ContentHash != hash {
		return "content"
	}
	return ""
}

func samePaths(gitFiles []gitinfo.Change, receiptFiles []receipt.FileChange) bool {
	if len(gitFiles) != len(receiptFiles) {
		return false
	}
	seen := map[string]int{}
	for _, f := range gitFiles {
		seen[f.Path]++
	}
	for _, f := range receiptFiles {
		seen[f.Path]--
		if seen[f.Path] < 0 {
			return false
		}
	}
	for _, n := range seen {
		if n != 0 {
			return false
		}
	}
	return true
}

// Ours reports whether an existing hook file was installed by green-slice.
func Ours(content string) bool {
	return strings.Contains(content, Marker)
}
