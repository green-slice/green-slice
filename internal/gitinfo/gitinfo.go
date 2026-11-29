// Package gitinfo reads HEAD and the working tree. A directory without git still works.
package gitinfo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Change is one path in the receipt.
type Change struct {
	Path   string
	Action string
}

// Info is empty when root is not inside a work tree.
type Info struct {
	InRepo bool
	Head   *string
	Files  []Change
}

// Inspect collects git state. explicitFiles is used only when root is not a git work tree:
// each path is recorded as modified. Inside a work tree, the file list comes from git status.
func Inspect(root string, explicitFiles []string) (Info, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Info{}, err
	}
	info := Info{Files: []Change{}}
	if !insideWorkTree(root) {
		for _, f := range explicitFiles {
			rel := relativize(root, f)
			if rel == "" || strings.HasPrefix(rel, ".green-slice/") {
				continue
			}
			info.Files = append(info.Files, Change{Path: rel, Action: "modified"})
		}
		return info, nil
	}
	info.InRepo = true
	if head, err := gitOutput(root, "rev-parse", "HEAD"); err == nil {
		h := strings.TrimSpace(string(head))
		if h != "" {
			info.Head = &h
		}
	}
	status, err := gitOutput(root, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		return info, err
	}
	info.Files = parsePorcelain(status)
	return info, nil
}

func insideWorkTree(root string) bool {
	return workTree(root, false)
}

func workTree(root string, isolate bool) bool {
	out, err := gitCommand(root, isolate, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}

func gitOutput(root string, args ...string) ([]byte, error) {
	return gitCommand(root, false, args...)
}

func gitCommand(root string, isolate bool, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	if isolate {
		cmd.Env = gitEnvWithoutInheritedRepo()
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}

func gitEnvWithoutInheritedRepo() []string {
	drop := map[string]struct{}{
		"GIT_INDEX_FILE": {},
		"GIT_DIR":        {},
		"GIT_WORK_TREE":  {},
		"GIT_COMMON_DIR": {},
	}
	env := os.Environ()
	out := make([]string, 0, len(env))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if _, skip := drop[key]; skip {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func parsePorcelain(data []byte) []Change {
	var out []Change
	for len(data) > 0 {
		i := bytes.IndexByte(data, 0)
		if i < 0 {
			break
		}
		entry := string(data[:i])
		data = data[i+1:]
		if len(entry) < 4 {
			continue
		}
		xy := entry[:2]
		path := entry[3:]
		if strings.ContainsRune(xy, 'R') || strings.ContainsRune(xy, 'C') {
			j := bytes.IndexByte(data, 0)
			if j >= 0 {
				data = data[j+1:]
			}
		}
		if path == "" || path == ".green-slice" || strings.HasPrefix(path, ".green-slice/") {
			continue
		}
		out = append(out, Change{Path: filepath.ToSlash(path), Action: actionOf(xy)})
	}
	if out == nil {
		out = []Change{}
	}
	return out
}

func actionOf(xy string) string {
	if xy == "??" {
		return "added"
	}
	x, y := xy[0], xy[1]
	switch {
	case x == 'R' || y == 'R':
		return "renamed"
	case x == 'C' || y == 'C':
		return "added"
	case x == 'D' || y == 'D':
		return "deleted"
	case x == 'A' || y == 'A':
		return "added"
	default:
		return "modified"
	}
}

func relativize(root, file string) string {
	file = strings.TrimSpace(file)
	if file == "" {
		return ""
	}
	if filepath.IsAbs(file) {
		if rel, err := filepath.Rel(root, file); err == nil && !strings.HasPrefix(rel, "..") {
			file = rel
		}
	}
	return filepath.ToSlash(filepath.Clean(file))
}

// ContentHash is the SHA-256 of a canonical manifest of the dirty paths.
// It hashes worktree bytes, not git diff text. Deleted paths use the marker "deleted".
// Symlinks contribute their target, not the file they point at.
func ContentHash(root string, files []Change) (string, error) {
	return contentHash(root, files, false)
}

func contentHash(root string, files []Change, isolate bool) (string, error) {
	base, err := hashBase(root, isolate)
	if err != nil {
		return "", err
	}
	sorted := append([]Change(nil), files...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Path == sorted[j].Path {
			return sorted[i].Action < sorted[j].Action
		}
		return sorted[i].Path < sorted[j].Path
	})
	var manifest bytes.Buffer
	for _, f := range sorted {
		mode, sum, err := fileDigest(base, f)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&manifest, "%s\n%s\n%s\n%s\n", f.Path, f.Action, mode, sum)
	}
	total := sha256.Sum256(manifest.Bytes())
	return hex.EncodeToString(total[:]), nil
}

func fileDigest(root string, f Change) (string, string, error) {
	if f.Action == "deleted" {
		sum := sha256.Sum256([]byte("deleted"))
		return "deleted", hex.EncodeToString(sum[:]), nil
	}
	path, err := absUnder(root, f.Path)
	if err != nil {
		return "", "", err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", "", err
	}
	if info.IsDir() {
		return submoduleDigest(path, f.Path)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return "", "", err
		}
		sum := sha256.Sum256([]byte(target))
		return "symlink", hex.EncodeToString(sum[:]), nil
	}
	if !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("%s is not a regular file", f.Path)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return "", "", err
	}
	return fmt.Sprintf("%o", info.Mode().Perm()), hex.EncodeToString(h.Sum(nil)), nil
}

func hashBase(start string, isolate bool) (string, error) {
	start, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	if !workTree(start, isolate) {
		return start, nil
	}
	out, err := gitCommand(start, isolate, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	top := strings.TrimSpace(string(out))
	if top == "" {
		return "", fmt.Errorf("git did not return a repository root")
	}
	return top, nil
}

func submoduleDigest(path, rel string) (string, string, error) {
	if !workTree(path, true) {
		return "", "", fmt.Errorf("%s is not a regular file", rel)
	}
	head := "unborn"
	if out, err := gitCommand(path, true, "rev-parse", "HEAD"); err == nil {
		if h := strings.TrimSpace(string(out)); h != "" {
			head = h
		}
	}
	status, err := gitCommand(path, true, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		return "", "", err
	}
	inner, err := contentHash(path, parsePorcelain(status), true)
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256([]byte(head + "\n" + inner))
	return "submodule", hex.EncodeToString(sum[:]), nil
}

func absUnder(root, rel string) (string, error) {
	clean := filepath.Clean(filepath.Join(root, filepath.FromSlash(rel)))
	got, err := filepath.Rel(root, clean)
	if err != nil || got == ".." || strings.HasPrefix(got, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes the repository: %s", rel)
	}
	return clean, nil
}

// Exists reports whether git is callable. Tests skip cleanly when it is not.
func Exists() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
