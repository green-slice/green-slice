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
		fmt.Fprintf(stderr, "%s\n下一步：运行 green-slice --help\n", err.Error())
		return exitUsage
	}
	if g.help && cmd == "" {
		fmt.Fprint(stdout, rootHelp)
		return exitOK
	}
	if cmd == "" {
		fmt.Fprint(stderr, rootHelp)
		fmt.Fprint(stderr, "下一步：在项目根目录运行 green-slice detect\n")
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
		fmt.Fprintf(stderr, "未知命令 %q。下一步：运行 green-slice --help 查看 detect、verify、receipt、init。\n", cmd)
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
			return g, "", nil, fmt.Errorf("未知参数 %s", a)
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
			return "", 0, fmt.Errorf("%s 缺少取值", name)
		}
		if strings.HasPrefix(v, "-") {
			return "", 0, fmt.Errorf("%s 的取值不能以 - 开头（收到 %s）。下一步：用一句普通的话，例如 %s \"给登录接口加上限流\"", name, v, name)
		}
		return v, 0, nil
	}
	if i+1 >= len(args) {
		return "", 0, fmt.Errorf("%s 缺少取值", name)
	}
	if strings.HasPrefix(args[i+1], "-") {
		return "", 0, fmt.Errorf("%s 的取值不能以 - 开头（收到 %s）。下一步：用一句普通的话，例如 %s \"给登录接口加上限流\"", name, args[i+1], name)
	}
	return args[i+1], 1, nil
}

func parseTimeout(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("--timeout 缺少取值")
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
			return 0, fmt.Errorf("超时必须是正数，收到 %q", s)
		}
		return time.Duration(n) * time.Second, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("无法解析超时 %q。下一步：用秒数（如 60）或时长（如 500ms）", s)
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
			fmt.Fprintf(stderr, "detect 不认识参数 %s。下一步：运行 green-slice detect --help\n", a)
			return exitUsage
		}
	}
	file, res, err := detect.Apply(g.cwd, force)
	if err != nil {
		fmt.Fprintf(stderr, "内部错误：%v\n下一步：确认 --cwd 是可写的项目目录。\n", err)
		return exitUsage
	}
	if g.json {
		raw, err := json.MarshalIndent(detect.Summary(file, res), "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "内部错误：%v\n", err)
			return exitUsage
		}
		fmt.Fprintf(stdout, "%s\n", raw)
		return exitOK
	}
	fmt.Fprint(stdout, detect.FormatReport(file, res))
	fmt.Fprintf(stdout, "配置: %s\n", filepath.Join(g.cwd, ".green-slice.yml"))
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
				fmt.Fprintf(stderr, "%s\n下一步：green-slice verify --slice \"给登录接口加上限流\"\n", err.Error())
				return exitUsage
			}
			opts.Slice = val
			i += n
		case a == "--files" || strings.HasPrefix(a, "--files="):
			val, n, err := takeValue(rest, i, a, "--files")
			if err != nil {
				fmt.Fprintf(stderr, "%s\n下一步：用逗号分隔文件，例如 --files src/a.py,src/b.py\n", err.Error())
				return exitUsage
			}
			opts.Files = splitFiles(val)
			i += n
		case a == "--allow-unverified":
			opts.AllowUnverified = true
		case a == "-h" || a == "--help":
			fmt.Fprint(stdout, verifyHelp)
			return exitOK
		default:
			fmt.Fprintf(stderr, "verify 不认识参数 %s。下一步：运行 green-slice verify --help\n", a)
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
		fmt.Fprintf(stderr, "receipt 不认识参数 %s。下一步：运行 green-slice receipt --help\n", a)
		return exitUsage
	}
	rec, err := receipt.Read(g.cwd)
	if err != nil {
		if receipt.Missing(err) {
			fmt.Fprint(stderr, "还没有回执。下一步：先运行 green-slice verify --slice \"这一小步要做什么\"\n")
			return exitUsage
		}
		fmt.Fprintf(stderr, "内部错误：%v\n下一步：若文件损坏，重新运行 green-slice verify。\n", err)
		return exitUsage
	}
	raw, err := receipt.MarshalJSONPretty(rec)
	if err != nil {
		fmt.Fprintf(stderr, "内部错误：%v\n", err)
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
			fmt.Fprintf(stderr, "init 不认识参数 %s。下一步：运行 green-slice init --help\n", a)
			return exitUsage
		}
	}
	if yes && noHook {
		fmt.Fprint(stderr, "--yes 和 --no-hook 不能同时使用。下一步：安装 hook 用 --yes，跳过 hook 用 --no-hook。\n")
		return exitUsage
	}
	root := g.cwd
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "找不到目录 %s。下一步：用 --cwd 指向项目根目录。\n", root)
		return exitUsage
	}
	if err := hook.WriteRule(root); err != nil {
		fmt.Fprintf(stderr, "内部错误：%v\n下一步：确认项目目录可写。\n", err)
		return exitUsage
	}
	gitState, err := gitinfo.Inspect(root, nil)
	if err != nil {
		fmt.Fprintf(stderr, "内部错误：读取 git 状态失败：%v\n", err)
		return exitUsage
	}
	if noHook || !gitState.InRepo {
		if !gitState.InRepo {
			fmt.Fprint(stdout, "已写入 .cursor/rules/green-slice.mdc。这里不是 git 仓库，没有安装 hook。下一步：在 git 仓库根目录运行 green-slice init --yes\n")
			return exitOK
		}
		fmt.Fprint(stdout, "已写入 .cursor/rules/green-slice.mdc。按 --no-hook 跳过了 hook。没有 hook 时，这条规则可以被忽略。\n")
		return exitOK
	}
	if !yes {
		fmt.Fprint(stderr, "要安装 pre-commit hook 吗？它会在回执缺失、过期或 fail 时拒绝提交。[y/N] ")
		var answer string
		if _, err := fmt.Fscanln(stdin, &answer); err != nil {
			answer = ""
		}
		answer = strings.TrimSpace(strings.ToLower(answer))
		yes = answer == "y" || answer == "yes"
		if !yes {
			fmt.Fprint(stdout, "已写入 .cursor/rules/green-slice.mdc。未安装 hook。没有 hook 时，这条规则可以被忽略。\n")
			return exitOK
		}
	}
	msg, code := hook.Install(root)
	fmt.Fprint(stdout, "已写入 .cursor/rules/green-slice.mdc。\n")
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
		fmt.Fprint(stderr, "只实现了 hook pre-commit。下一步：由 git 调用，或运行 green-slice hook pre-commit\n")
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
		fmt.Fprintf(stderr, "mcp 不认识参数 %s。下一步：运行 green-slice mcp --help\n", a)
		return exitUsage
	}
	if err := mcp.Serve(stdin, stdout); err != nil && err != io.EOF {
		fmt.Fprintf(stderr, "内部错误：%v\n下一步：确认客户端按一行一条 JSON 发送 MCP 消息。\n", err)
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
