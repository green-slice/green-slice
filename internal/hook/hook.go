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
		return fmt.Sprintf("internal error: failed to read git status: %v\nNext: make sure git works, then commit again.\n", err), 2
	}
	if !info.InRepo {
		return "Not a git repository. The hook does not block.\n", 0
	}
	if len(info.Files) == 0 {
		return "No uncommitted changes. The hook allows the commit.\n", 0
	}
	rec, err := receipt.Read(root)
	if err != nil {
		if receipt.Missing(err) {
			return "No receipt. Commit rejected. Next: run green-slice verify --slice \"what this step does\"\n", 2
		}
		return fmt.Sprintf("Could not read the receipt: %v\nNext: run green-slice verify --slice \"what this step does\" again\n", err), 2
	}
	if rec.Result == "fail" {
		return "Receipt result is fail. Commit rejected. Next: fix only this step, then run green-slice verify --slice \"" + rec.Slice + "\" again\n", 2
	}
	if rec.Result != "pass" && rec.Result != "unverified" {
		return fmt.Sprintf("Receipt result %q is not recognized. Commit rejected. Next: run green-slice verify again.\n", rec.Result), 2
	}
	hash, err := gitinfo.ContentHash(root, info.Files)
	if err != nil {
		return fmt.Sprintf("internal error: failed to hash file contents: %v\nNext: make sure the changed files are still readable, then commit again.\n", err), 2
	}
	switch why := stale(info, rec, hash); why {
	case "":
		return "The receipt is still valid. Commit allowed.\n", 0
	case "content":
		return "Receipt is stale: file contents differ from verification, or the receipt has no content hash. Commit rejected. Next: run green-slice verify --slice \"" + rec.Slice + "\" again\n", 2
	default:
		return "Receipt is stale: HEAD or the changed files do not match the current workspace. Commit rejected. Next: run green-slice verify --slice \"" + rec.Slice + "\" again\n", 2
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
