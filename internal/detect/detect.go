// Package detect finds test and lint commands that already exist in a repo.
package detect

import (
	"fmt"
	"strings"

	"github.com/green-slice/green-slice/internal/config"
)

// Result is one scan. Candidates include the default. Nothing here is invented
// from the network or from a runner the repo did not declare.
type Result struct {
	Language       string
	PackageManager string
	TestCandidates []string
	LintCandidates []string
	DefaultTest    string
	DefaultLint    string
	Notes          []string
	Jest           bool
	Vitest         bool
	HasNode        bool
	HasPython      bool
}

// Scan reads the repo once. It does not write the config file.
func Scan(root string) Result {
	node := scanNode(root)
	py := scanPython(root)
	mk := scanMake(root)

	scriptBlocksMake := node.scriptsExist || py.ownScriptsExist
	var tests []string
	tests = append(tests, node.tests...)
	tests = append(tests, py.tests...)
	if scriptBlocksMake {
		if len(tests) > 0 {
			tests = append(tests, mk.tests...)
		}
	} else {
		tests = append(tests, mk.tests...)
	}

	lintBlocksMake := node.lintScriptsExist || py.ownLintExist
	var lints []string
	lints = append(lints, node.lints...)
	lints = append(lints, py.lints...)
	if lintBlocksMake {
		if len(lints) > 0 {
			lints = append(lints, mk.lints...)
		}
	} else {
		lints = append(lints, mk.lints...)
	}

	tests = unique(tests)
	lints = unique(lints)

	res := Result{
		TestCandidates: tests,
		LintCandidates: lints,
		Jest:           node.jest,
		Vitest:         node.vitest,
		HasNode:        node.present,
		HasPython:      py.present,
	}
	if len(tests) > 0 {
		res.DefaultTest = tests[0]
	}
	if len(lints) > 0 {
		res.DefaultLint = lints[0]
	}
	res.Language = chooseLanguage(node.present, py.present, res.DefaultTest, node.tests, py.tests)
	res.PackageManager = "unknown"
	switch res.Language {
	case "node":
		res.PackageManager = node.packageManager
	case "python":
		res.PackageManager = py.packageManager
	}
	res.Notes = append(res.Notes, node.notes...)
	res.Notes = append(res.Notes, py.notes...)
	if scriptBlocksMake && len(mk.tests) > 0 && len(tests) == 0 {
		res.Notes = append(res.Notes, "Found Makefile test targets, but the language's own scripts already exist. Did not use Makefile as the default command.")
	}
	if res.Language == "unknown" && res.DefaultTest == "" && !node.present && !py.present {
		res.Notes = append(res.Notes, "Could not recognize a Node or Python project.")
	}
	res.Notes = append(res.Notes, envNoiseNotes(root)...)
	return res
}

// Apply merges a scan into the config and writes .green-slice.yml.
// Existing test and lint stay unless force is set. Timeout and allow_* stay either way.
func Apply(root string, force bool) (config.File, Result, error) {
	res := Scan(root)
	existing, ok, err := config.LoadOptional(root)
	if err != nil {
		return config.File{}, Result{}, err
	}
	file := merge(existing, ok, res, force)
	if err := config.Save(root, file); err != nil {
		return config.File{}, Result{}, err
	}
	return file, res, nil
}

func merge(existing config.File, existed bool, res Result, force bool) config.File {
	file := existing
	if !existed {
		file = config.File{}
	}
	timeout := file.Timeout()
	file.TimeoutSeconds = &timeout
	if file.AllowInstall == nil {
		f := false
		file.AllowInstall = &f
	}
	if file.AllowFullBuild == nil {
		f := false
		file.AllowFullBuild = &f
	}
	file.Detected = &config.Detected{
		Language:       res.Language,
		PackageManager: res.PackageManager,
		TestCandidates: append([]string{}, res.TestCandidates...),
		LintCandidates: append([]string{}, res.LintCandidates...),
	}
	if file.Detected.TestCandidates == nil {
		file.Detected.TestCandidates = []string{}
	}
	if file.Detected.LintCandidates == nil {
		file.Detected.LintCandidates = []string{}
	}

	if force || file.Test == nil {
		if res.DefaultTest == "" {
			file.Test = nil
		} else {
			s := res.DefaultTest
			file.Test = &s
		}
	}
	if force || file.Lint == nil {
		if res.DefaultLint == "" {
			file.Lint = nil
		} else {
			s := res.DefaultLint
			file.Lint = &s
		}
	}
	return file
}

// FormatReport is the human detect output: what will run, then what else was found.
func FormatReport(file config.File, res Result) string {
	test, testSet := file.TestValue()
	lint, lintSet := file.LintValue()
	var b strings.Builder
	b.WriteString("What will run by default\n")
	if testSet && test != "" {
		fmt.Fprintf(&b, "  test: %s\n", test)
	} else {
		b.WriteString("  test: (none)\n")
	}
	if lintSet && lint != "" {
		fmt.Fprintf(&b, "  lint: %s\n", lint)
	} else {
		b.WriteString("  lint: (none)\n")
	}
	b.WriteString("  (verify runs test by default; pass --lint to run lint)\n")
	b.WriteString("What else was found\n")
	extrasTest := others(res.TestCandidates, test)
	extrasLint := others(res.LintCandidates, lint)
	if len(extrasTest) == 0 && len(extrasLint) == 0 {
		b.WriteString("  no other candidate commands\n")
	} else {
		if len(extrasTest) > 0 {
			b.WriteString("  test:\n")
			for _, c := range extrasTest {
				fmt.Fprintf(&b, "    - %s\n", c)
			}
		}
		if len(extrasLint) > 0 {
			b.WriteString("  lint:\n")
			for _, c := range extrasLint {
				fmt.Fprintf(&b, "    - %s\n", c)
			}
		}
	}
	fmt.Fprintf(&b, "  language: %s\n", res.Language)
	fmt.Fprintf(&b, "  package_manager: %s\n", emptyAs(res.PackageManager, "unknown"))
	if len(res.Notes) > 0 {
		b.WriteString("Notes\n")
		for _, n := range res.Notes {
			fmt.Fprintf(&b, "  - %s\n", n)
		}
	}
	return b.String()
}

// JSONSummary is the machine-readable detect result after merging config.
type JSONSummary struct {
	Test           string   `json:"test"`
	Lint           string   `json:"lint"`
	TimeoutSeconds int      `json:"timeout_seconds"`
	AllowInstall   bool     `json:"allow_install"`
	AllowFullBuild bool     `json:"allow_full_build"`
	Language       string   `json:"language"`
	PackageManager string   `json:"package_manager"`
	TestCandidates []string `json:"test_candidates"`
	LintCandidates []string `json:"lint_candidates"`
	Notes          []string `json:"notes"`
}

// Summary builds the JSON object printed by detect --json.
func Summary(file config.File, res Result) JSONSummary {
	test, _ := file.TestValue()
	lint, _ := file.LintValue()
	allowInstall := false
	if file.AllowInstall != nil {
		allowInstall = *file.AllowInstall
	}
	allowBuild := false
	if file.AllowFullBuild != nil {
		allowBuild = *file.AllowFullBuild
	}
	cands := res.TestCandidates
	if cands == nil {
		cands = []string{}
	}
	lc := res.LintCandidates
	if lc == nil {
		lc = []string{}
	}
	notes := res.Notes
	if notes == nil {
		notes = []string{}
	}
	return JSONSummary{
		Test:           test,
		Lint:           lint,
		TimeoutSeconds: file.Timeout(),
		AllowInstall:   allowInstall,
		AllowFullBuild: allowBuild,
		Language:       res.Language,
		PackageManager: emptyAs(res.PackageManager, "unknown"),
		TestCandidates: cands,
		LintCandidates: lc,
		Notes:          notes,
	}
}

func chooseLanguage(hasNode, hasPy bool, defaultCmd string, nodeTests, pyTests []string) string {
	if len(nodeTests) > 0 && defaultCmd == nodeTests[0] {
		return "node"
	}
	if len(pyTests) > 0 && defaultCmd == pyTests[0] {
		return "python"
	}
	if hasNode && !hasPy {
		return "node"
	}
	if hasPy && !hasNode {
		return "python"
	}
	if hasNode {
		return "node"
	}
	if hasPy {
		return "python"
	}
	return "unknown"
}

func others(candidates []string, chosen string) []string {
	var out []string
	for _, c := range candidates {
		if c == chosen {
			continue
		}
		out = append(out, c)
	}
	return out
}

func unique(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func emptyAs(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
