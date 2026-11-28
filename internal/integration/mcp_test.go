package integration

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPVerifyNodePass(t *testing.T) {
	dir := copyFixture(t, "node-pass")
	cmd := exec.Command(binPath, "mcp")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}()
	reader := bufio.NewReader(stdout)

	send(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test", "version": "0"},
		},
	})
	initResp := recv(t, reader)
	if initResp["id"] != float64(1) {
		t.Fatalf("initialize %#v stderr %s", initResp, stderr.String())
	}

	send(t, stdin, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})

	send(t, stdin, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	listed := recv(t, reader)
	rawTools, _ := json.Marshal(listed["result"])
	for _, name := range []string{"detect", "verify", "receipt"} {
		if !strings.Contains(string(rawTools), name) {
			t.Fatalf("tools missing %s: %s", name, rawTools)
		}
	}

	send(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "verify",
			"arguments": map[string]any{
				"cwd":   dir,
				"slice": "示例通过",
			},
		},
	})
	called := recv(t, reader)
	result, _ := called["result"].(map[string]any)
	if result == nil {
		t.Fatalf("verify %#v stderr %s", called, stderr.String())
	}
	content, _ := result["content"].([]any)
	if len(content) == 0 {
		t.Fatalf("empty content %#v", result)
	}
	text, _ := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"result": "pass"`) {
		t.Fatalf("text %s\nstderr %s", text, stderr.String())
	}
	if result["isError"] == true {
		t.Fatalf("isError %s", text)
	}
	_ = stdin.Close()
}

func TestSkillCopiesMatch(t *testing.T) {
	root := moduleRoot()
	a, err := os.ReadFile(filepath.Join(root, "skills", "green-slice", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "cursor-plugin", "skills", "green-slice", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("plugin skill drifted from skills/green-slice/SKILL.md")
	}
}

func send(t *testing.T, w io.Writer, payload any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(w, "%s\n", body); err != nil {
		t.Fatal(err)
	}
}

func recv(t *testing.T, r *bufio.Reader) map[string]any {
	t.Helper()
	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(line, "Content-Length:") {
		t.Fatalf("response is not newline-delimited JSON: %s", line)
	}
	var msg map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &msg); err != nil {
		t.Fatalf("json %v body %s", err, line)
	}
	return msg
}
