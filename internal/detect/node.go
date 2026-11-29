package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type nodeScan struct {
	present          bool
	packageManager   string
	tests            []string
	lints            []string
	scriptsExist     bool
	lintScriptsExist bool
	jest             bool
	vitest           bool
	notes            []string
}

var nodeTestScripts = []string{"test", "test:unit", "test:ci"}
var nodeLintScripts = []string{"lint", "typecheck", "types"}

func scanNode(root string) nodeScan {
	var out nodeScan
	out.packageManager = "unknown"
	pkgPath := filepath.Join(root, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return out
	}
	out.present = true

	var pkg struct {
		Scripts          map[string]string `json:"scripts"`
		Dependencies     map[string]string `json:"dependencies"`
		DevDependencies  map[string]string `json:"devDependencies"`
		PeerDependencies map[string]string `json:"peerDependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		out.notes = append(out.notes, "Could not parse package.json. Skipped its scripts.")
		return out
	}

	pm, extras := nodePackageManager(root)
	out.packageManager = pm
	for _, name := range extras {
		out.notes = append(out.notes, "Also found a lockfile for package manager "+name+". Using "+pm+" by default.")
	}

	out.jest = runnerDeclared(root, []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies}, "jest", []string{
		"jest.config.js", "jest.config.ts", "jest.config.cjs", "jest.config.mjs", "jest.config.json",
	})
	out.vitest = runnerDeclared(root, []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies}, "vitest", []string{
		"vitest.config.js", "vitest.config.ts", "vitest.config.mjs", "vitest.config.cjs", "vitest.config.mts",
	})

	for _, name := range nodeTestScripts {
		if _, ok := pkg.Scripts[name]; ok {
			out.scriptsExist = true
			if cmd, ok := nodeScriptCommand(pm, name); ok {
				out.tests = append(out.tests, cmd)
			}
		}
	}
	for _, name := range nodeLintScripts {
		if _, ok := pkg.Scripts[name]; ok {
			out.lintScriptsExist = true
			if cmd, ok := nodeScriptCommand(pm, name); ok {
				out.lints = append(out.lints, cmd)
			}
		}
	}
	if (out.scriptsExist || out.lintScriptsExist) && pm == "unknown" {
		out.notes = append(out.notes, "Found package.json scripts, but no lockfile. Did not invent a package-manager command.")
	}
	return out
}

func nodePackageManager(root string) (string, []string) {
	type pair struct {
		file string
		pm   string
	}
	order := []pair{
		{"package-lock.json", "npm"},
		{"pnpm-lock.yaml", "pnpm"},
		{"yarn.lock", "yarn"},
		{"bun.lock", "bun"},
		{"bun.lockb", "bun"},
	}
	var found []string
	seen := map[string]bool{}
	for _, item := range order {
		if _, err := os.Stat(filepath.Join(root, item.file)); err != nil {
			continue
		}
		if seen[item.pm] {
			continue
		}
		seen[item.pm] = true
		found = append(found, item.pm)
	}
	if len(found) == 0 {
		return "unknown", nil
	}
	return found[0], found[1:]
}

func nodeScriptCommand(pm, script string) (string, bool) {
	switch pm {
	case "npm":
		if script == "test" {
			return "npm test", true
		}
		return "npm run " + script, true
	case "pnpm":
		if script == "test" {
			return "pnpm test", true
		}
		return "pnpm run " + script, true
	case "yarn":
		return "yarn " + script, true
	case "bun":
		// bun test is the built-in runner. Package scripts go through bun run.
		return "bun run " + script, true
	default:
		return "", false
	}
}

func runnerDeclared(root string, groups []map[string]string, name string, configs []string) bool {
	for _, g := range groups {
		if _, ok := g[name]; ok {
			return true
		}
	}
	for _, cfg := range configs {
		if _, err := os.Stat(filepath.Join(root, cfg)); err == nil {
			return true
		}
	}
	return false
}
