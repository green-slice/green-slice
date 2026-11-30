// Package cli is the green-slice command line.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/green-slice/green-slice/internal/detect"
	"github.com/green-slice/green-slice/internal/gitinfo"
	"github.com/green-slice/green-slice/internal/hook"
	"github.com/green-slice/green-slice/internal/mcp"
	"github.com/green-slice/green-slice/internal/receipt"
	"github.com/green-slice/green-slice/internal/verify"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
	stdin  io.Reader = os.Stdin
)

// Main runs the CLI and returns the process exit code.
func Main(args []string) int {
	g, cmd, rest, err := parseGlobals(args)
	if err != nil {
		fmt.Fprintf(stderr, "%s\nNext: run green-slice --help\n", err.Error())
		return exitUsage
	}
	if g.help && cmd == "" {
		fmt.Fprint(stdout, rootHelp)
		return exitOK
	}
	if cmd == "" {
		fmt.Fprint(stderr, rootHelp)
		fmt.Fprint(stderr, "Next: run green-slice detect in the project root\n")
		return exitUsage
	}
	if g.cwd == "" {
		g.cwd = "."
	}
	switch cmd {
	case "detect":
		return cmdDetect(g, rest)
	case "verify":
		return cmdVerify(g, rest)
	case "receipt":
		return cmdReceipt(g, rest)
	case "init":
		return cmdInit(g, rest)
	case "hook":
		return cmdHook(g, rest)
	case "mcp":
		return cmdMCP(rest)
	default:
		fmt.Fprintf(stderr, "Unknown command %q. Next: run green-slice --help to see detect, verify, receipt, and init.\n", cmd)
		return exitUsage
	}
}

type globals struct {
	cwd        string
	json       bool
	timeout    time.Duration
	timeoutSet bool
	help       bool
}

func parseGlobals(args []string) (globals, string, []string, error) {
	var g globals
	var cmd string
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--cwd" || strings.HasPrefix(a, "--cwd="):
			val, n, err := takeValue(args, i, a, "--cwd")
			if err != nil {
				return g, "", nil, err
			}
			g.cwd = val
			i += n
		case a == "--timeout" || strings.HasPrefix(a, "--timeout="):
			val, n, err := takeValue(args, i, a, "--timeout")
			if err != nil {
				return g, "", nil, err
			}
			d, err := parseTimeout(val)
			if err != nil {
				return g, "", nil, err
			}
			g.timeout = d
			g.timeoutSet = true
			i += n
		case a == "--json":
			g.json = true
		case a == "-h" || a == "--help":
			g.help = true
		case strings.HasPrefix(a, "-") && cmd == "":
			return g, "", nil, fmt.Errorf("unknown flag %s", a)
		default:
			if cmd == "" {
				cmd = a
			} else {
				rest = append(rest, a)
			}
		}
	}
	return g, cmd, rest, nil
}

func takeValue(args []string, i int, raw, name string) (string, int, error) {
	if v, ok := strings.CutPrefix(raw, name+"="); ok {
		if v == "" {
			return "", 0, fmt.Errorf("%s needs a value", name)
		}
		return v, 0, nil
	}
	if i+1 >= len(args) {
		return "", 0, fmt.Errorf("%s needs a value", name)
	}
	if strings.HasPrefix(args[i+1], "-") {
		return "", 0, fmt.Errorf("%s value must not start with - (got %s). Next: use a plain sentence, for example %s \"add rate limiting to the login endpoint\"", name, args[i+1], name)
	}
	return args[i+1], 1, nil
}

func parseTimeout(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("--timeout needs a value")
	}
	digits := true
	for _, r := range s {
		if r < '0' || r > '9' {
			digits = false
			break
		}
	}
	if digits {
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("timeout must be positive, got %q", s)
		}
		return time.Duration(n) * time.Second, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("could not parse timeout %q. Next: use seconds (such as 60) or a duration (such as 500ms)", s)
	}
	return d, nil
}

func cmdDetect(g globals, rest []string) int {
	if g.help {
		fmt.Fprint(stdout, detectHelp)
		return exitOK
	}
	force := false
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--force":
			force = true
		case a == "-h" || a == "--help":
			fmt.Fprint(stdout, detectHelp)
			return exitOK
		default:
			fmt.Fprintf(stderr, "detect does not recognize %s. Next: run green-slice detect --help\n", a)
			return exitUsage
		}
	}
	file, res, err := detect.Apply(g.cwd, force)
	if err != nil {
		fmt.Fprintf(stderr, "internal error: %v\nNext: make sure --cwd is a writable project directory.\n", err)
		return exitUsage
	}
	if g.json {
		raw, err := json.MarshalIndent(detect.Summary(file, res), "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "internal error: %v\n", err)
			return exitUsage
		}
		fmt.Fprintf(stdout, "%s\n", raw)
		return exitOK
	}
	fmt.Fprint(stdout, detect.FormatReport(file, res))
	fmt.Fprintf(stdout, "Config: %s\n", filepath.Join(g.cwd, ".green-slice.yml"))
	return exitOK
}

func cmdVerify(g globals, rest []string) int {
	if g.help {
		fmt.Fprint(stdout, verifyHelp)
		return exitOK
	}
	opts := verify.Options{
		Root:       g.cwd,
		Timeout:    g.timeout,
		TimeoutSet: g.timeoutSet,
		JSON:       g.json,
	}
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--slice" || strings.HasPrefix(a, "--slice="):
			val, n, err := takeValue(rest, i, a, "--slice")
			if err != nil {
				fmt.Fprintf(stderr, "%s\nNext: green-slice verify --slice \"add rate limiting to the login endpoint\"\n", err.Error())
				return exitUsage
			}
			opts.Slice = val
			i += n
		case a == "--files" || strings.HasPrefix(a, "--files="):
			val, n, err := takeValue(rest, i, a, "--files")
			if err != nil {
				fmt.Fprintf(stderr, "%s\nNext: separate files with commas, for example --files src/a.py,src/b.py\n", err.Error())
				return exitUsage
			}
			opts.Files = splitFiles(val)
			i += n
		case a == "--allow-unverified":
			opts.AllowUnverified = true
		case a == "--lint":
			opts.Lint = true
		case a == "-h" || a == "--help":
			fmt.Fprint(stdout, verifyHelp)
			return exitOK
		default:
			fmt.Fprintf(stderr, "verify does not recognize %s. Next: run green-slice verify --help\n", a)
			return exitUsage
		}
	}
	out, errOut, code := verify.Execute(opts)
	if out != "" {
		fmt.Fprint(stdout, out)
	}
	if errOut != "" {
		fmt.Fprint(stderr, errOut)
	}
	return code
}

func cmdReceipt(g globals, rest []string) int {
	if g.help {
		fmt.Fprint(stdout, receiptHelp)
		return exitOK
	}
	for _, a := range rest {
		if a == "-h" || a == "--help" {
			fmt.Fprint(stdout, receiptHelp)
			return exitOK
		}
		fmt.Fprintf(stderr, "receipt does not recognize %s. Next: run green-slice receipt --help\n", a)
		return exitUsage
	}
	rec, err := receipt.Read(g.cwd)
	if err != nil {
		if receipt.Missing(err) {
			fmt.Fprint(stderr, "No receipt yet. Next: run green-slice verify --slice \"what this step does\" first\n")
			return exitUsage
		}
		fmt.Fprintf(stderr, "internal error: %v\nNext: if the file is damaged, run green-slice verify again.\n", err)
		return exitUsage
	}
	raw, err := receipt.MarshalJSONPretty(rec)
	if err != nil {
		fmt.Fprintf(stderr, "internal error: %v\n", err)
		return exitUsage
	}
	fmt.Fprint(stdout, string(raw))
	return exitOK
}

func cmdInit(g globals, rest []string) int {
	if g.help {
		fmt.Fprint(stdout, initHelp)
		return exitOK
	}
	yes, noHook := false, false
	for _, a := range rest {
		switch a {
		case "--yes":
			yes = true
		case "--no-hook":
			noHook = true
		case "-h", "--help":
			fmt.Fprint(stdout, initHelp)
			return exitOK
		default:
			fmt.Fprintf(stderr, "init does not recognize %s. Next: run green-slice init --help\n", a)
			return exitUsage
		}
	}
	if yes && noHook {
		fmt.Fprint(stderr, "--yes and --no-hook cannot be used together. Next: use --yes to install the hook, or --no-hook to skip it.\n")
		return exitUsage
	}
	root := g.cwd
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "Directory not found: %s. Next: point --cwd at the project root.\n", root)
		return exitUsage
	}
	if err := hook.WriteRule(root); err != nil {
		fmt.Fprintf(stderr, "internal error: %v\nNext: make sure the project directory is writable.\n", err)
		return exitUsage
	}
	gitState, err := gitinfo.Inspect(root, nil)
	if err != nil {
		fmt.Fprintf(stderr, "internal error: failed to read git status: %v\n", err)
		return exitUsage
	}
	if noHook || !gitState.InRepo {
		if !gitState.InRepo {
			fmt.Fprint(stdout, "Wrote .cursor/rules/green-slice.mdc. This is not a git repository, so no hook was installed. Next: run green-slice init --yes at a git repository root\n")
			return exitOK
		}
		fmt.Fprint(stdout, "Wrote .cursor/rules/green-slice.mdc. Skipped the hook because of --no-hook. Without a hook, this rule can be ignored.\n")
		return exitOK
	}
	if !yes {
		fmt.Fprint(stderr, "Install the pre-commit hook? It rejects commits when the receipt is missing, stale, or fail. [y/N] ")
		var answer string
		if _, err := fmt.Fscanln(stdin, &answer); err != nil {
			answer = ""
		}
		answer = strings.TrimSpace(strings.ToLower(answer))
		yes = answer == "y" || answer == "yes"
		if !yes {
			fmt.Fprint(stdout, "Wrote .cursor/rules/green-slice.mdc. Did not install the hook. Without a hook, this rule can be ignored.\n")
			return exitOK
		}
	}
	msg, code := hook.Install(root)
	fmt.Fprint(stdout, "Wrote .cursor/rules/green-slice.mdc.\n")
	if code == 0 {
		fmt.Fprint(stdout, msg)
	} else {
		fmt.Fprint(stderr, msg)
	}
	return code
}

func cmdHook(g globals, rest []string) int {
	if g.help || (len(rest) == 1 && (rest[0] == "-h" || rest[0] == "--help")) {
		fmt.Fprint(stdout, hookHelp)
		return exitOK
	}
	if len(rest) != 1 || rest[0] != "pre-commit" {
		fmt.Fprint(stderr, "Only hook pre-commit is implemented. Next: let git call it, or run green-slice hook pre-commit\n")
		return exitUsage
	}
	msg, code := hook.Check(g.cwd)
	if code == 0 {
		fmt.Fprint(stdout, msg)
	} else {
		fmt.Fprint(stderr, msg)
	}
	return code
}

func cmdMCP(rest []string) int {
	for _, a := range rest {
		if a == "-h" || a == "--help" {
			fmt.Fprint(stdout, mcpHelp)
			return exitOK
		}
		fmt.Fprintf(stderr, "mcp does not recognize %s. Next: run green-slice mcp --help\n", a)
		return exitUsage
	}
	if err := mcp.Serve(stdin, stdout); err != nil && err != io.EOF {
		fmt.Fprintf(stderr, "internal error: %v\nNext: make sure the client sends one JSON MCP message per line.\n", err)
		return exitUsage
	}
	return exitOK
}

func splitFiles(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
