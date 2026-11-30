// Package verify runs the configured test command and writes one receipt.
package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/green-slice/green-slice/internal/config"
	"github.com/green-slice/green-slice/internal/detect"
	"github.com/green-slice/green-slice/internal/gitinfo"
	"github.com/green-slice/green-slice/internal/receipt"
	"github.com/green-slice/green-slice/internal/run"
)

// Options is one verify invocation.
type Options struct {
	Root            string
	Slice           string
	Files           []string
	Timeout         time.Duration
	TimeoutSet      bool
	AllowUnverified bool
	Lint            bool
	JSON            bool
}

// Execute runs verify. Usage problems and internal failures both come back as code 2
// with a stderr message that says what to do next. A receipt is written whenever
// the command got far enough to judge pass, fail, or unverified.
func Execute(opts Options) (stdout, stderr string, code int) {
	slice := strings.TrimSpace(opts.Slice)
	if slice == "" {
		return "", "Missing --slice. Next: describe this step in one sentence, for example green-slice verify --slice \"add rate limiting to the login endpoint\"\n", 2
	}
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return "", fmt.Sprintf("internal error: %v\nNext: make sure --cwd points at a directory.\n", err), 2
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", fmt.Sprintf("Directory not found: %s. Next: point --cwd at the project root.\n", opts.Root), 2
	}

	file, existed, err := config.LoadOptional(root)
	if err != nil {
		return "", fmt.Sprintf("internal error: %v\nNext: check that .green-slice.yml is valid YAML.\n", err), 2
	}
	scan := detect.Scan(root)

	command := ""
	commandSet := false
	if existed {
		if value, ok := file.TestValue(); ok {
			command = value
			commandSet = true
		}
	}
	if !commandSet {
		command = scan.DefaultTest
	}

	timeout := time.Duration(file.Timeout()) * time.Second
	if !existed {
		timeout = 60 * time.Second
	}
	if opts.TimeoutSet {
		timeout = opts.Timeout
	}
	if timeout <= 0 {
		return "", "Timeout must be positive. Next: use --timeout 60, or set timeout_seconds in .green-slice.yml.\n", 2
	}

	lintCommand := ""
	lintSet := false
	if existed {
		if value, ok := file.LintValue(); ok {
			lintCommand = value
			lintSet = true
		}
	}
	if !lintSet {
		lintCommand = scan.DefaultLint
	}
	if opts.Lint && strings.TrimSpace(lintCommand) == "" {
		return "", "No lint command. Next: run green-slice detect, or set lint in .green-slice.yml, then pass --lint again.\n", 2
	}

	var notes []string
	notes = append(notes, scan.Notes...)
	if !existed {
		notes = append(notes, "No .green-slice.yml found. Ran with this detection and did not write a config file. Next: run green-slice detect to save the result.")
	}
	if !opts.Lint && strings.TrimSpace(lintCommand) != "" {
		notes = append(notes, "Config has lint ("+lintCommand+"). Pass --lint to run it.")
	}

	reason := ""
	var commands []receipt.Command
	var logBuf strings.Builder

	if installCmd, skip := installPlan(root, file, existed, scan); skip != "" {
		notes = append(notes, skip)
	} else if installCmd != "" {
		commands = append(commands, recordRun(root, installCmd, timeout, &logBuf, &notes, &reason, "install"))
		notes = append(notes, "Ran install ("+installCmd+") because allow_install is true.")
	}
	if buildCmd, skip := buildPlan(root, file, existed, scan); skip != "" {
		notes = append(notes, skip)
	} else if buildCmd != "" {
		commands = append(commands, recordRun(root, buildCmd, timeout, &logBuf, &notes, &reason, "build"))
		notes = append(notes, "Ran build ("+buildCmd+") because allow_full_build is true.")
	}

	switch {
	case strings.TrimSpace(command) == "":
		if scan.Language == "unknown" && !scan.HasNode && !scan.HasPython {
			reason = "detect_failed"
			notes = append(notes, "Could not recognize a Node or Python project, and there is no handwritten test command. Next: set test in .green-slice.yml, or add a test entry for that language.")
		} else {
			reason = "no_test_command"
			notes = append(notes, "No usable test command found in package.json, pyproject.toml, or a Makefile.")
		}
	default:
		narrowTmpl := ""
		if existed {
			if value, ok := file.NarrowValue(); ok {
				narrowTmpl = value
			}
		}
		runCmd, narrowNote := narrow(root, command, commandSet, scan, opts.Files, narrowTmpl)
		if narrowNote != "" {
			notes = append(notes, narrowNote)
		}
		commands = append(commands, recordRun(root, runCmd, timeout, &logBuf, &notes, &reason, "test"))
	}

	if opts.Lint {
		commands = append(commands, recordRun(root, lintCommand, timeout, &logBuf, &notes, &reason, "lint"))
		notes = append(notes, "Ran lint ("+lintCommand+").")
	}

	if logBuf.Len() > 0 {
		if logErr := writeLogFile(root, logBuf.String()); logErr != nil {
			return "", fmt.Sprintf("internal error: failed to write the log: %v\n", logErr), 2
		}
	}

	git, err := gitinfo.Inspect(root, opts.Files)
	if err != nil {
		return "", fmt.Sprintf("internal error: failed to read git status: %v\nNext: make sure git works, or retry in a directory that has no .git.\n", err), 2
	}
	contentHash, err := gitinfo.ContentHash(root, git.Files)
	if err != nil {
		return "", fmt.Sprintf("internal error: failed to hash file contents: %v\nNext: make sure the changed files are still readable, then run green-slice verify again.\n", err), 2
	}

	result := "pass"
	var reasonPtr *string
	if reason != "" {
		result = "unverified"
		reasonPtr = &reason
	} else if anyCommandFailed(commands) {
		result = "fail"
	}

	rec := receipt.Receipt{
		SchemaVersion:    2,
		Slice:            slice,
		RepoRoot:         root,
		CreatedAt:        time.Now().Format(time.RFC3339),
		GitHead:          git.Head,
		FilesChanged:     toFiles(git.Files),
		ContentHash:      contentHash,
		Commands:         commands,
		Result:           result,
		UnverifiedReason: reasonPtr,
		Notes:            notes,
	}
	if err := receipt.Write(root, rec); err != nil {
		return "", fmt.Sprintf("internal error: failed to write the receipt: %v\n", err), 2
	}

	code = exitCode(result, opts.AllowUnverified)
	body, err := receipt.MarshalJSONPretty(rec)
	if err != nil {
		return "", fmt.Sprintf("internal error: failed to encode the receipt: %v\n", err), 2
	}
	if opts.JSON {
		stdout = string(body)
		if code != 0 {
			stderr = nextStep(result, reason, slice)
		}
		return stdout, stderr, code
	}
	stdout = human(rec, config.ReceiptPath(root))
	if code != 0 {
		stderr = nextStep(result, reason, slice)
	}
	return stdout, stderr, code
}

func narrow(root, command string, fromConfig bool, scan detect.Result, files []string, template string) (string, string) {
	if len(files) == 0 {
		return command, ""
	}
	quoted := joinQuoted(files)
	if quoted == "" {
		return command, ""
	}
	template = strings.TrimSpace(template)
	prefix := ""
	if template != "" {
		if strings.Contains(template, "{files}") {
			return strings.ReplaceAll(template, "{files}", quoted), "Narrowed with the configured narrow template."
		}
		// Misconfigured template: ignore it and keep the other narrowing rules.
		prefix = "Configured narrow has no {files} placeholder. Ignored it. "
	}
	if pytestCommand(command) {
		return command + " " + quoted, prefix + "Appended --files to pytest."
	}
	// A configured test that is not the detected default is handwritten, including
	// when detection found no default at all. Never replace that command.
	if fromConfig && (scan.DefaultTest == "" || command != scan.DefaultTest) {
		return command, prefix + "Handwritten test takes priority. Did not narrow with --files."
	}
	if scan.Vitest || scan.Jest {
		if bin, note, ok := localNodeRunner(root, scan); ok {
			return bin + " " + quoted, prefix + note
		}
		return command, prefix + "The repo declares jest or vitest, but node_modules/.bin has no matching binary. Did not narrow, and did not install anything."
	}
	return command, prefix + "Could not reliably narrow to one file. Fell back to the default test command."
}

func pytestCommand(command string) bool {
	command = strings.TrimSpace(command)
	if command == "" || strings.ContainsAny(command, " \t") {
		return false
	}
	base := command
	if i := strings.LastIndexAny(command, `/\`); i >= 0 {
		base = command[i+1:]
	}
	return base == "pytest"
}

func localNodeRunner(root string, scan detect.Result) (string, string, bool) {
	vitestBin, vitestOK := localBin(root, "vitest")
	jestBin, jestOK := localBin(root, "jest")
	preferVitest := scan.Vitest && (!scan.Jest || hasFile(root, "vitest.config.ts", "vitest.config.js", "vitest.config.mjs", "vitest.config.cjs", "vitest.config.mts"))
	if preferVitest && vitestOK {
		return quoteArg(vitestBin) + " run", "Narrowed to the local vitest binary from --files. Did not use npx.", true
	}
	if scan.Jest && jestOK {
		return quoteArg(jestBin), "Narrowed to the local jest binary from --files. Did not use npx.", true
	}
	if scan.Vitest && vitestOK {
		return quoteArg(vitestBin) + " run", "Narrowed to the local vitest binary from --files. Did not use npx.", true
	}
	return "", "", false
}

func localBin(root, name string) (string, bool) {
	bin := filepath.Join(root, "node_modules", ".bin", name)
	info, err := os.Stat(bin)
	if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
		return "", false
	}
	return bin, true
}

func quoteArg(s string) string {
	if strings.ContainsAny(s, " \t\"'") {
		return strconv.Quote(s)
	}
	return s
}

func hasFile(root string, names ...string) bool {
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(root, name)); err == nil {
			return true
		}
	}
	return false
}

func joinQuoted(files []string) string {
	parts := make([]string, 0, len(files))
	for _, f := range files {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if strings.ContainsAny(f, " \t\"'") {
			parts = append(parts, strconv.Quote(f))
		} else {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, " ")
}

func recordRun(root, command string, timeout time.Duration, logBuf *strings.Builder, notes *[]string, reason *string, label string) receipt.Command {
	ran := run.Run(root, command, timeout)
	appendLog(logBuf, command, ran)
	if ran.Truncated {
		*notes = append(*notes, "Stdout or stderr was truncated. See .green-slice/logs/latest.log.")
	}
	cmd := receipt.Command{
		Cmd:        command,
		Cwd:        ".",
		ExitCode:   ran.ExitCode,
		DurationMS: durationMS(ran.Duration),
		TimedOut:   ran.TimedOut,
	}
	switch {
	case ran.TimedOut:
		if *reason == "" {
			*reason = "timeout"
		}
		title := label
		if label == "test" {
			title = "Command"
		} else if len(label) > 0 {
			title = strings.ToUpper(label[:1]) + label[1:]
		}
		*notes = append(*notes, fmt.Sprintf("%s timed out (%s). The child process was killed. Next: raise --timeout, or make this step smaller.", title, timeout))
	case ran.StartErr != nil:
		if *reason == "" {
			*reason = "detect_failed"
		}
		*notes = append(*notes, fmt.Sprintf("Could not start %s %q: %v. Next: make sure the command exists, or change the config.", label, command, ran.StartErr))
	}
	return cmd
}

func appendLog(b *strings.Builder, command string, ran run.Output) {
	if b.Len() > 0 {
		b.WriteByte('\n')
	}
	fmt.Fprintf(b, "$ %s\n", command)
	if ran.TimedOut {
		b.WriteString("timed_out: true\n")
	}
	if ran.StartErr != nil {
		fmt.Fprintf(b, "start_error: %v\n", ran.StartErr)
	}
	b.WriteString("--- stdout ---\n")
	b.Write(ran.Stdout)
	if len(ran.Stdout) > 0 && !bytesHasNL(ran.Stdout) {
		b.WriteByte('\n')
	}
	b.WriteString("--- stderr ---\n")
	b.Write(ran.Stderr)
	if len(ran.Stderr) > 0 && !bytesHasNL(ran.Stderr) {
		b.WriteByte('\n')
	}
}

func writeLogFile(root, body string) error {
	path := config.LogPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}

func anyCommandFailed(commands []receipt.Command) bool {
	for _, c := range commands {
		if c.ExitCode == nil || *c.ExitCode != 0 {
			return true
		}
	}
	return false
}

func bytesHasNL(b []byte) bool {
	return len(b) > 0 && b[len(b)-1] == '\n'
}

func durationMS(d time.Duration) int {
	ms := int(d.Milliseconds())
	if ms < 0 {
		return 0
	}
	return ms
}

func toFiles(in []gitinfo.Change) []receipt.FileChange {
	out := make([]receipt.FileChange, 0, len(in))
	for _, c := range in {
		out = append(out, receipt.FileChange{Path: c.Path, Action: c.Action})
	}
	return out
}

func exitCode(result string, allowUnverified bool) int {
	switch result {
	case "pass":
		return 0
	case "fail":
		return 1
	case "unverified":
		if allowUnverified {
			return 0
		}
		return 2
	default:
		return 2
	}
}

func human(r receipt.Receipt, path string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Result: %s\n", r.Result)
	if r.UnverifiedReason != nil {
		fmt.Fprintf(&b, "Unverified: %s\n", *r.UnverifiedReason)
	}
	fmt.Fprintf(&b, "slice: %s\n", r.Slice)
	if len(r.Commands) == 0 {
		b.WriteString("Command: (none)\n")
	}
	for _, c := range r.Commands {
		exit := "none"
		if c.ExitCode != nil {
			exit = strconv.Itoa(*c.ExitCode)
		}
		fmt.Fprintf(&b, "Command: %s\nExit code: %s\nDuration: %dms\n", c.Cmd, exit, c.DurationMS)
		if c.TimedOut {
			b.WriteString("Timed out: yes\n")
		}
	}
	fmt.Fprintf(&b, "Receipt: %s\n", path)
	return b.String()
}

func nextStep(result, reason, slice string) string {
	quoted := strconv.Quote(slice)
	switch {
	case result == "fail":
		return "Next: fix only this step, then run green-slice verify --slice " + quoted + " again\n"
	case reason == "timeout":
		return "Next: raise --timeout, or make this step smaller, then run green-slice verify --slice " + quoted + " again\n"
	case reason == "no_test_command":
		return "Next: add a test command in the project, or run green-slice detect and set test in .green-slice.yml. To accept unverified, add --allow-unverified.\n"
	case reason == "detect_failed":
		return "Next: check that the test command exists. If the language was not recognized, set test in .green-slice.yml.\n"
	default:
		return "Next: read the notes in .green-slice/receipt.json.\n"
	}
}
