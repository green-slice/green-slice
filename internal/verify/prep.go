package verify

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/green-slice/green-slice/internal/config"
	"github.com/green-slice/green-slice/internal/detect"
)

func allowInstall(file config.File, existed bool) bool {
	return existed && file.AllowInstall != nil && *file.AllowInstall
}

func allowFullBuild(file config.File, existed bool) bool {
	return existed && file.AllowFullBuild != nil && *file.AllowFullBuild
}

func packageManager(file config.File, existed bool, scan detect.Result) string {
	if existed && file.Detected != nil {
		pm := strings.TrimSpace(file.Detected.PackageManager)
		if pm != "" && pm != "unknown" {
			return pm
		}
	}
	pm := strings.TrimSpace(scan.PackageManager)
	if pm == "" {
		return "unknown"
	}
	return pm
}

// installPlan returns the install command when allow_install should run one.
// skipNote explains why nothing ran; empty when a command is returned.
func installPlan(root string, file config.File, existed bool, scan detect.Result) (cmd string, skipNote string) {
	if !allowInstall(file, existed) {
		return "", ""
	}
	pm := packageManager(file, existed, scan)
	switch pm {
	case "npm", "pnpm", "yarn", "bun":
		if !needsNodeInstall(root) {
			return "", "allow_install is true; node_modules already present, skipped install."
		}
		return nodeInstallCommand(pm), ""
	case "poetry":
		if !needsPythonVenv(root) {
			return "", "allow_install is true; a local venv already exists, skipped poetry install."
		}
		return "poetry install", ""
	case "uv":
		if !needsPythonVenv(root) {
			return "", "allow_install is true; a local venv already exists, skipped uv sync."
		}
		return "uv sync", ""
	default:
		return "", "allow_install is true, but no install command was determined (unknown or unsupported package manager)."
	}
}

// buildPlan returns the build command when allow_full_build should run one.
func buildPlan(root string, file config.File, existed bool, scan detect.Result) (cmd string, skipNote string) {
	if !allowFullBuild(file, existed) {
		return "", ""
	}
	pm := packageManager(file, existed, scan)
	switch pm {
	case "npm", "pnpm", "yarn", "bun":
		if !nodeHasBuildScript(root) {
			return "", "allow_full_build is true, but package.json has no build script."
		}
		return nodeBuildCommand(pm), ""
	default:
		return "", "allow_full_build is true, but no build command was determined (Node package managers only in this version)."
	}
}

func needsNodeInstall(root string) bool {
	info, err := os.Stat(filepath.Join(root, "node_modules"))
	return err != nil || !info.IsDir()
}

func needsPythonVenv(root string) bool {
	for _, name := range []string{".venv", "venv"} {
		info, err := os.Stat(filepath.Join(root, name))
		if err == nil && info.IsDir() {
			return false
		}
	}
	return true
}

func nodeInstallCommand(pm string) string {
	switch pm {
	case "npm":
		return "npm install"
	case "pnpm":
		return "pnpm install"
	case "yarn":
		return "yarn install"
	case "bun":
		return "bun install"
	default:
		return ""
	}
}

func nodeBuildCommand(pm string) string {
	switch pm {
	case "npm":
		return "npm run build"
	case "pnpm":
		return "pnpm run build"
	case "yarn":
		return "yarn build"
	case "bun":
		return "bun run build"
	default:
		return ""
	}
}

func nodeHasBuildScript(root string) bool {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return false
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}
	_, ok := pkg.Scripts["build"]
	return ok
}
