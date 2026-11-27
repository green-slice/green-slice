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
	default:
		fmt.Fprintf(stderr, "未知命令 %q。下一步：运行 green-slice --help 查看 detect、verify、receipt。\n", cmd)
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
		return v, 0, nil
	}
	if i+1 >= len(args) {
		return "", 0, fmt.Errorf("%s 缺少取值", name)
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
	for _, a := range rest {
		if a == "-h" || a == "--help" {
			fmt.Fprint(stdout, initHelp)
			return exitOK
		}
	}
	fmt.Fprint(stderr, "init 将在第二周实现：安装 Git hook 与 Cursor 插件说明。本周请直接使用 detect、verify、receipt。下一步：在项目根目录运行 green-slice detect\n")
	return exitUsage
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
