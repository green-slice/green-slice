// Package gitinfo reads HEAD and the working tree. A directory without git still works.
package gitinfo

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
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
	out, err := gitOutput(root, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}

func gitOutput(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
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

// Exists reports whether git is callable. Tests skip cleanly when it is not.
func Exists() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
