package detect

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type pythonScan struct {
	present         bool
	packageManager  string
	tests           []string
	lints           []string
	ownScriptsExist bool
	ownLintExist    bool
	notes           []string
}

var pytestToken = regexp.MustCompile(`(?i)(^|[^a-z0-9_])pytest([^a-z0-9_]|$)`)

func scanPython(root string) pythonScan {
	var out pythonScan
	out.packageManager = "unknown"

	pyproject := filepath.Join(root, "pyproject.toml")
	pytestINI := filepath.Join(root, "pytest.ini")
	setupCFG := filepath.Join(root, "setup.cfg")
	toxINI := filepath.Join(root, "tox.ini")
	_, pyprojectErr := os.Stat(pyproject)
	_, pytestErr := os.Stat(pytestINI)
	_, setupErr := os.Stat(setupCFG)
	_, toxErr := os.Stat(toxINI)
	if pyprojectErr != nil && pytestErr != nil && setupErr != nil && toxErr != nil {
		return out
	}
	out.present = true

	pm, pmNotes := pythonPackageManager(root)
	out.packageManager = pm
	out.notes = append(out.notes, pmNotes...)

	pytestSeen := pytestErr == nil
	if setupErr == nil && fileContainsSection(setupCFG, "[tool:pytest]") {
		pytestSeen = true
	}
	if toxErr == nil && fileContainsToken(toxINI, pytestToken) {
		pytestSeen = true
	}

	if pyprojectErr == nil {
		ownTests, ownLints, skipped, poetryPytest := parsePyproject(pyproject)
		if poetryPytest {
			pytestSeen = true
		}
		if len(ownTests) > 0 || len(skipped) > 0 {
			out.ownScriptsExist = true
		}
		if len(ownLints) > 0 {
			out.ownLintExist = true
		}
		out.tests = append(out.tests, ownTests...)
		out.lints = append(out.lints, ownLints...)
		for _, name := range skipped {
			out.notes = append(out.notes, "Found pyproject script "+name+". It needs an install before it can run. Did not install anything, and did not write it as a command.")
		}
	}
	if pytestSeen {
		if bin, ok := localPytest(root); ok {
			out.tests = append(out.tests, bin)
		} else if out.packageManager == "uv" || out.packageManager == "poetry" || out.packageManager == "pip" {
			out.notes = append(out.notes, "Default test command is pytest, but there is no runnable .venv/bin/pytest or venv/bin/pytest. Did not install anything, and did not switch to uv run or poetry run, which could install dependencies.")
		}
		out.tests = append(out.tests, "pytest")
	}
	return out
}

func localPytest(root string) (string, bool) {
	for _, rel := range []string{".venv/bin/pytest", "venv/bin/pytest"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
			continue
		}
		return rel, true
	}
	return "", false
}

func pythonPackageManager(root string) (string, []string) {
	type pair struct {
		file string
		pm   string
	}
	order := []pair{
		{"uv.lock", "uv"},
		{"poetry.lock", "poetry"},
		{"Pipfile.lock", "pip"},
	}
	var found []string
	var notes []string
	seen := map[string]bool{}
	for _, item := range order {
		if _, err := os.Stat(filepath.Join(root, item.file)); err != nil {
			continue
		}
		notes = append(notes, "Found "+item.file+". Recorded the environment only. Did not install anything.")
		if seen[item.pm] {
			continue
		}
		seen[item.pm] = true
		found = append(found, item.pm)
	}
	if len(found) == 0 {
		return "unknown", notes
	}
	if len(found) > 1 {
		notes = append(notes, "Also found multiple Python environment locks. Recording "+found[0]+" by default.")
	}
	return found[0], notes
}

func parsePyproject(path string) (tests, lints, skipped []string, pytest bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, false
	}
	defer f.Close()

	table := ""
	poetry := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			table = strings.TrimSpace(line[1 : len(line)-1])
			table = strings.Trim(table, "\"")
			if strings.HasPrefix(table, "tool.pytest") {
				pytest = true
			}
			if table == "tool.poetry" || strings.HasPrefix(table, "tool.poetry.") {
				poetry = true
			}
			continue
		}
		if isDependencyTable(table) && pytestToken.MatchString(line) {
			pytest = true
		}
		if !isScriptTable(table) {
			continue
		}
		key, value, ok := splitTOML(line)
		if !ok {
			continue
		}
		switch key {
		case "test", "check", "lint":
		default:
			continue
		}
		cmd, entrypoint := scriptCommand(table, key, value, poetry)
		if entrypoint {
			skipped = append(skipped, key)
			continue
		}
		if cmd == "" {
			continue
		}
		if key == "lint" {
			lints = append(lints, cmd)
		} else {
			tests = append(tests, cmd)
		}
	}
	return tests, lints, skipped, pytest
}

func isDependencyTable(table string) bool {
	return table == "project" || strings.Contains(table, "dependencies")
}

func isScriptTable(table string) bool {
	return table == "project.scripts" || strings.HasSuffix(table, ".scripts")
}

func scriptCommand(table, key, value string, poetry bool) (string, bool) {
	value = strings.TrimSpace(value)
	value = trimQuotes(value)
	if strings.ContainsAny(value, " \t") {
		return value, false
	}
	if table == "tool.poetry.scripts" || (poetry && strings.HasSuffix(table, ".scripts") && strings.Contains(table, "poetry")) {
		return "poetry run " + key, false
	}
	if looksLikeEntrypoint(value) {
		return "", true
	}
	if value != "" {
		return value, false
	}
	return "", true
}

func looksLikeEntrypoint(value string) bool {
	if !strings.Contains(value, ":") {
		return false
	}
	return !strings.ContainsAny(value, " \t")
}

func splitTOML(line string) (string, string, bool) {
	eq := strings.Index(line, "=")
	if eq <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(line[:eq])
	key = trimQuotes(key)
	if key == "" || strings.ContainsAny(key, " \t[]") {
		return "", "", false
	}
	return key, strings.TrimSpace(line[eq+1:]), true
}

func trimQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func fileContainsSection(path, section string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), section)
}

func fileContainsToken(path string, re *regexp.Regexp) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return re.Match(data)
}
