package detect

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type makeScan struct {
	tests []string
	lints []string
}

var makeTarget = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_.-]*)\s*:`)

func scanMake(root string) makeScan {
	var out makeScan
	path := filepath.Join(root, "Makefile")
	if _, err := os.Stat(path); err != nil {
		path = filepath.Join(root, "makefile")
		if _, err := os.Stat(path); err != nil {
			return out
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()

	found := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, " ") {
			continue
		}
		m := makeTarget.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := m[1]
		rest := strings.TrimSpace(line[len(name):])
		if strings.HasPrefix(rest, ":=") {
			continue
		}
		found[name] = true
	}
	// test is the usual default; check is the other acceptance target.
	if found["test"] {
		out.tests = append(out.tests, "make test")
	}
	if found["check"] {
		out.tests = append(out.tests, "make check")
	}
	if found["lint"] {
		out.lints = append(out.lints, "make lint")
	}
	return out
}
