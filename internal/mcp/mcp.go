// Package mcp serves detect, verify, and receipt over stdio using the MCP JSON-RPC framing.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/green-slice/green-slice/internal/detect"
	"github.com/green-slice/green-slice/internal/receipt"
	"github.com/green-slice/green-slice/internal/verify"
)

const supportedProtocol = "2024-11-05"

// Serve reads MCP messages until stdin closes. It does not run tests itself;
// verify goes through the same code as the CLI.
func Serve(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	for {
		msg, err := readMessage(reader)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		var req request
		if err := json.Unmarshal(msg, &req); err != nil {
			_ = writeMessage(out, errorResponse(nil, -32700, "无法解析 JSON-RPC"))
			continue
		}
		if req.ID == nil || strings.HasPrefix(req.Method, "notifications/") {
			continue
		}
		result, rpcErr := dispatch(req)
		if rpcErr != nil {
			if err := writeMessage(out, errorResponse(req.ID, rpcErr.code, rpcErr.message)); err != nil {
				return err
			}
			continue
		}
		if err := writeMessage(out, resultResponse(req.ID, result)); err != nil {
			return err
		}
	}
}

type request struct {
	Method string          `json:"method"`
	ID     json.RawMessage `json:"id"`
	Params json.RawMessage `json:"params"`
}

type rpcError struct {
	code    int
	message string
}

func dispatch(req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		version := supportedProtocol
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		if params.ProtocolVersion == supportedProtocol {
			version = params.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities": map[string]any{
				"tools": map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{"name": "green-slice", "version": "0.1.0"},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": tools()}, nil
	case "tools/call":
		return callTool(req.Params)
	default:
		return nil, &rpcError{code: -32601, message: "未知方法 " + req.Method}
	}
}

func tools() []map[string]any {
	cwd := map[string]any{"type": "string", "description": "项目根目录，默认当前目录"}
	return []map[string]any{
		{
			"name":        "detect",
			"description": "探测当前仓库的测试和检查命令，写入 .green-slice.yml。不会联网，也不会安装依赖。",
			"inputSchema": objectSchema(map[string]any{
				"cwd":   cwd,
				"force": map[string]any{"type": "boolean", "description": "为 true 时重建 test、lint 和 detected"},
			}, nil),
		},
		{
			"name":        "verify",
			"description": "运行配置里的 test 并写出回执。第一周和第二周都不跑 lint。失败时不要扩大范围。",
			"inputSchema": objectSchema(map[string]any{
				"slice":            map[string]any{"type": "string", "description": "这一小步的一句话意图"},
				"cwd":              cwd,
				"files":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "要尝试缩窄的文件"},
				"timeout":          map[string]any{"type": "integer", "description": "单条命令超时秒数，默认 60"},
				"allow_unverified": map[string]any{"type": "boolean", "description": "unverified 时仍视为工具成功"},
			}, []string{"slice"}),
		},
		{
			"name":        "receipt",
			"description": "读取最近一次 .green-slice/receipt.json。",
			"inputSchema": objectSchema(map[string]any{"cwd": cwd}, nil),
		},
	}
}

func objectSchema(props map[string]any, required []string) map[string]any {
	schema := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func callTool(raw json.RawMessage) (any, *rpcError) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{code: -32602, message: "tools/call 参数无效"}
	}
	switch params.Name {
	case "detect":
		return toolDetect(params.Arguments)
	case "verify":
		return toolVerify(params.Arguments)
	case "receipt":
		return toolReceipt(params.Arguments)
	default:
		return toolText("未知工具 "+params.Name+"。下一步：使用 detect、verify 或 receipt。", true), nil
	}
}

func toolDetect(raw json.RawMessage) (any, *rpcError) {
	var args struct {
		Cwd   string `json:"cwd"`
		Force bool   `json:"force"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.Cwd == "" {
		args.Cwd = "."
	}
	file, res, err := detect.Apply(args.Cwd, args.Force)
	if err != nil {
		return toolText(fmt.Sprintf("内部错误：%v\n下一步：确认 cwd 是可写的项目目录。", err), true), nil
	}
	body, err := json.MarshalIndent(detect.Summary(file, res), "", "  ")
	if err != nil {
		return toolText(err.Error(), true), nil
	}
	return toolText(string(body), false), nil
}

func toolVerify(raw json.RawMessage) (any, *rpcError) {
	var args struct {
		Slice           string   `json:"slice"`
		Cwd             string   `json:"cwd"`
		Files           []string `json:"files"`
		Timeout         int      `json:"timeout"`
		AllowUnverified bool     `json:"allow_unverified"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.Cwd == "" {
		args.Cwd = "."
	}
	opts := verify.Options{
		Root:            args.Cwd,
		Slice:           args.Slice,
		Files:           args.Files,
		AllowUnverified: args.AllowUnverified,
		JSON:            true,
	}
	if args.Timeout > 0 {
		opts.Timeout = time.Duration(args.Timeout) * time.Second
		opts.TimeoutSet = true
	}
	stdout, stderr, code := verify.Execute(opts)
	text := stdout
	if strings.TrimSpace(text) == "" {
		text = stderr
	} else if code != 0 && strings.TrimSpace(stderr) != "" {
		text = stdout + "\n" + stderr
	}
	return toolText(text, code != 0), nil
}

func toolReceipt(raw json.RawMessage) (any, *rpcError) {
	var args struct {
		Cwd string `json:"cwd"`
	}
	_ = json.Unmarshal(raw, &args)
	if args.Cwd == "" {
		args.Cwd = "."
	}
	rec, err := receipt.Read(args.Cwd)
	if err != nil {
		if receipt.Missing(err) {
			return toolText("还没有回执。下一步：先调用 verify。", true), nil
		}
		return toolText(fmt.Sprintf("内部错误：%v", err), true), nil
	}
	body, err := receipt.MarshalJSONPretty(rec)
	if err != nil {
		return toolText(err.Error(), true), nil
	}
	return toolText(string(body), false), nil
}

func toolText(text string, isError bool) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isError,
	}
}

func resultResponse(id json.RawMessage, result any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(id), "result": result}
}

func errorResponse(id json.RawMessage, code int, message string) map[string]any {
	resp := map[string]any{
		"jsonrpc": "2.0",
		"error":   map[string]any{"code": code, "message": message},
	}
	if id != nil {
		resp["id"] = json.RawMessage(id)
	}
	return resp
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	for {
		b, err := r.Peek(1)
		if err != nil {
			return nil, err
		}
		if b[0] == '\n' || b[0] == '\r' || b[0] == ' ' || b[0] == '\t' {
			_, _ = r.ReadByte()
			continue
		}
		break
	}
	b, err := r.Peek(1)
	if err != nil {
		return nil, err
	}
	if b[0] == '{' {
		line, err := r.ReadBytes('\n')
		if err != nil && len(line) == 0 {
			return nil, err
		}
		return bytes.TrimSpace(line), nil
	}
	var length int
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			n, err := strconv.Atoi(strings.TrimSpace(line[len("content-length:"):]))
			if err != nil {
				return nil, fmt.Errorf("Content-Length 无效")
			}
			length = n
		}
	}
	if length <= 0 {
		return nil, fmt.Errorf("缺少 Content-Length")
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func writeMessage(w io.Writer, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if bytes.Contains(body, []byte("\n")) {
		return fmt.Errorf("MCP 消息不能包含换行")
	}
	_, err = fmt.Fprintf(w, "%s\n", body)
	return err
}
