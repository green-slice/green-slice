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
	JSON            bool
}

// Execute runs verify. Usage problems and internal failures both come back as code 2
// with a stderr message that says what to do next. A receipt is written whenever
// the command got far enough to judge pass, fail, or unverified.
func Execute(opts Options) (stdout, stderr string, code int) {
	slice := strings.TrimSpace(opts.Slice)
	if slice == "" {
		return "", "缺少 --slice。下一步：用一句话说明这一小步，例如 green-slice verify --slice \"给登录接口加上限流\"\n", 2
	}
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return "", fmt.Sprintf("内部错误：%v\n下一步：确认 --cwd 指向一个目录。\n", err), 2
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", fmt.Sprintf("找不到目录 %s。下一步：用 --cwd 指向项目根目录。\n", opts.Root), 2
	}

	file, existed, err := config.LoadOptional(root)
	if err != nil {
		return "", fmt.Sprintf("内部错误：%v\n下一步：检查 .green-slice.yml 是不是合法的 YAML。\n", err), 2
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
		return "", "超时必须是正数。下一步：用 --timeout 60 或在 .green-slice.yml 里设置 timeout_seconds。\n", 2
	}

	var notes []string
	notes = append(notes, scan.Notes...)
	if !existed {
		notes = append(notes, "未找到 .green-slice.yml，已按本次探测执行，没有写配置文件。下一步：可以运行 green-slice detect 把结果存下来。")
	}
	if lint, ok := file.LintValue(); ok && lint != "" {
		notes = append(notes, "配置里有 lint（"+lint+"）。这一版 verify 只运行 test。")
	}

	reason := ""
	var commands []receipt.Command
	switch {
	case strings.TrimSpace(command) == "":
		if scan.Language == "unknown" && !scan.HasNode && !scan.HasPython {
			reason = "detect_failed"
			notes = append(notes, "未能识别 Node 或 Python 项目，也没有手写测试命令。下一步：在 .green-slice.yml 写上 test，或加上该语言的测试入口。")
		} else {
			reason = "no_test_command"
			notes = append(notes, "未在 package.json、pyproject.toml 或 Makefile 中发现可用的测试命令。")
		}
	default:
		runCmd, narrowNote := narrow(root, command, commandSet, scan, opts.Files)
		if narrowNote != "" {
			notes = append(notes, narrowNote)
		}
		ran := run.Run(root, runCmd, timeout)
		if logErr := writeLog(root, runCmd, ran); logErr != nil {
			return "", fmt.Sprintf("内部错误：写入日志失败：%v\n", logErr), 2
		}
		if ran.Truncated {
			notes = append(notes, "标准输出或错误输出已截断，见 .green-slice/logs/latest.log。")
		}
		cmd := receipt.Command{
			Cmd:        runCmd,
			Cwd:        ".",
			ExitCode:   ran.ExitCode,
			DurationMS: durationMS(ran.Duration),
			TimedOut:   ran.TimedOut,
		}
		commands = []receipt.Command{cmd}
		switch {
		case ran.TimedOut:
			reason = "timeout"
			notes = append(notes, fmt.Sprintf("命令超时（%s），已杀掉子进程。下一步：加长 --timeout，或把这一小步拆得更短。", timeout))
		case ran.StartErr != nil:
			reason = "detect_failed"
			notes = append(notes, fmt.Sprintf("无法启动命令 %q：%v。下一步：确认命令存在，或在 .green-slice.yml 里改掉 test。", runCmd, ran.StartErr))
		}
	}

	git, err := gitinfo.Inspect(root, opts.Files)
	if err != nil {
		return "", fmt.Sprintf("内部错误：读取 git 状态失败：%v\n下一步：确认 git 可用，或在没有 .git 的目录里重试。\n", err), 2
	}
	contentHash, err := gitinfo.ContentHash(root, git.Files)
	if err != nil {
		return "", fmt.Sprintf("内部错误：计算内容哈希失败：%v\n下一步：确认改动文件仍可读后重新运行 green-slice verify。\n", err), 2
	}

	result := "pass"
	var reasonPtr *string
	if reason != "" {
		result = "unverified"
		reasonPtr = &reason
	} else if len(commands) > 0 && (commands[0].ExitCode == nil || *commands[0].ExitCode != 0) {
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
		return "", fmt.Sprintf("内部错误：写回执失败：%v\n", err), 2
	}

	code = exitCode(result, opts.AllowUnverified)
	body, err := receipt.MarshalJSONPretty(rec)
	if err != nil {
		return "", fmt.Sprintf("内部错误：编码回执失败：%v\n", err), 2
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

func narrow(root, command string, fromConfig bool, scan detect.Result, files []string) (string, string) {
	if len(files) == 0 {
		return command, ""
	}
	quoted := joinQuoted(files)
	if quoted == "" {
		return command, ""
	}
	if pytestCommand(command) {
		return command + " " + quoted, "已把 --files 附加到 pytest。"
	}
	// A configured test that is not the detected default is handwritten, including
	// when detection found no default at all. Never replace that command.
	if fromConfig && (scan.DefaultTest == "" || command != scan.DefaultTest) {
		return command, "手写的 test 优先，未按 --files 缩窄。"
	}
	if scan.Vitest || scan.Jest {
		if bin, note, ok := localNodeRunner(root, scan); ok {
			return bin + " " + quoted, note
		}
		return command, "仓库声明了 jest 或 vitest，但没有 node_modules/.bin 里的对应二进制，未缩窄，也没有联网安装。"
	}
	return command, "无法可靠缩窄到单文件，已退回默认测试命令。"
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
		return quoteArg(vitestBin) + " run", "已按 --files 缩窄为本地 vitest，未使用 npx。", true
	}
	if scan.Jest && jestOK {
		return quoteArg(jestBin), "已按 --files 缩窄为本地 jest，未使用 npx。", true
	}
	if scan.Vitest && vitestOK {
		return quoteArg(vitestBin) + " run", "已按 --files 缩窄为本地 vitest，未使用 npx。", true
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

func writeLog(root, command string, ran run.Output) error {
	var b strings.Builder
	fmt.Fprintf(&b, "$ %s\n", command)
	if ran.TimedOut {
		b.WriteString("timed_out: true\n")
	}
	if ran.StartErr != nil {
		fmt.Fprintf(&b, "start_error: %v\n", ran.StartErr)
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
	path := config.LogPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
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
	fmt.Fprintf(&b, "结果: %s\n", r.Result)
	if r.UnverifiedReason != nil {
		fmt.Fprintf(&b, "未验证: %s\n", *r.UnverifiedReason)
	}
	fmt.Fprintf(&b, "slice: %s\n", r.Slice)
	if len(r.Commands) == 0 {
		b.WriteString("命令: （无）\n")
	}
	for _, c := range r.Commands {
		exit := "无"
		if c.ExitCode != nil {
			exit = strconv.Itoa(*c.ExitCode)
		}
		fmt.Fprintf(&b, "命令: %s\n退出码: %s\n耗时: %dms\n", c.Cmd, exit, c.DurationMS)
		if c.TimedOut {
			b.WriteString("超时: 是\n")
		}
	}
	fmt.Fprintf(&b, "回执: %s\n", path)
	return b.String()
}

func nextStep(result, reason, slice string) string {
	quoted := strconv.Quote(slice)
	switch {
	case result == "fail":
		return "下一步：只修这一小步，然后重新运行 green-slice verify --slice " + quoted + "\n"
	case reason == "timeout":
		return "下一步：加长 --timeout，或缩小这一小步后再运行 green-slice verify --slice " + quoted + "\n"
	case reason == "no_test_command":
		return "下一步：在项目里加上测试命令，或运行 green-slice detect 后手写 .green-slice.yml 的 test。若接受未验证，可加 --allow-unverified。\n"
	case reason == "detect_failed":
		return "下一步：检查 test 命令是否存在。语言无法识别时，在 .green-slice.yml 写上 test。\n"
	default:
		return "下一步：查看 .green-slice/receipt.json 里的 notes。\n"
	}
}
