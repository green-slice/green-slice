package detect

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Common environment directories that explode files_changed when they are present
// and not ignored. green-slice never drops them from the receipt; detect only warns.
var noisyEnvDirs = []string{".venv", "venv", "node_modules"}

func envNoiseNotes(root string) []string {
	if !insideGitWorkTree(root) {
		return nil
	}
	var notes []string
	for _, name := range noisyEnvDirs {
		path := filepath.Join(root, name)
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			continue
		}
		if envDirShowsInStatus(root, name) {
			notes = append(notes, "Found unignored "+name+"/ in the work tree. Add it to .gitignore so receipts do not list thousands of environment files. green-slice does not drop those paths from the receipt.")
		}
	}
	return notes
}

func insideGitWorkTree(root string) bool {
	out, err := gitDetectOutput(root, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}

// envDirShowsInStatus is true when git status reports the directory as dirty.
// Without -uall, an untracked unignored directory appears as a single "?? name/" line,
// so this stays cheap even when the directory holds thousands of files.
func envDirShowsInStatus(root, name string) bool {
	out, err := gitDetectOutput(root, "status", "--porcelain=v1", "--", name)
	if err != nil {
		return false
	}
	prefix := []byte("?? " + name)
	for _, line := range bytes.Split(out, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		if bytes.HasPrefix(line, prefix) || bytes.Contains(line, []byte(" "+name+"/")) || bytes.HasSuffix(line, []byte(" "+name)) {
			return true
		}
		// Also match XY path forms where path is name or name/...
		fields := bytes.Fields(line)
		if len(fields) >= 2 {
			path := string(fields[len(fields)-1])
			if path == name || strings.HasPrefix(path, name+"/") {
				return true
			}
		}
	}
	return false
}

func gitDetectOutput(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}
