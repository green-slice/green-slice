package run

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSplitQuotes(t *testing.T) {
	got, err := Split(`node -e "process.exit(0)"`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"node", "-e", "process.exit(0)"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %#v", got)
	}
}

func TestRunSuccess(t *testing.T) {
	out := Run(t.TempDir(), "node -e \"process.exit(0)\"", 5*time.Second)
	if out.StartErr != nil || out.TimedOut || out.ExitCode == nil || *out.ExitCode != 0 {
		t.Fatalf("%+v", out)
	}
}

func TestTimeoutKillsProcessGroup(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "hang.sh")
	body := "#!/bin/sh\necho $$ > \"$1\"/self.pid\nsleep 30 &\necho $! > \"$1\"/child.pid\nwait\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	out := Run(dir, "sh "+script+" "+dir, 400*time.Millisecond)
	if !out.TimedOut {
		t.Fatalf("expected timeout, got %+v stderr %s", out, out.Stderr)
	}
	if out.ExitCode != nil {
		t.Fatalf("timeout exit code should be nil, got %d", *out.ExitCode)
	}
	self := pidFile(t, filepath.Join(dir, "self.pid"))
	child := pidFile(t, filepath.Join(dir, "child.pid"))
	if !deadWithin(self, 2*time.Second) {
		t.Fatalf("shell %d still alive", self)
	}
	if !deadWithin(child, 2*time.Second) {
		t.Fatalf("child %d still alive", child)
	}
}

func TestTruncatesOutput(t *testing.T) {
	dir := t.TempDir()
	out := Run(dir, `python3 -c "print('x'*20000)"`, time.Second)
	if out.ExitCode == nil || *out.ExitCode != 0 {
		t.Fatalf("%+v %s", out, out.Stderr)
	}
	if !out.Truncated {
		t.Fatal("expected truncated output")
	}
	if len(out.Stdout) > maxCapture {
		t.Fatalf("stored %d bytes", len(out.Stdout))
	}
}

func pidFile(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func deadWithin(pid int, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for {
		if !alive(pid) {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func alive(pid int) bool {
	if zombie(pid) {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil
}

func zombie(pid int) bool {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	// pid (comm) state. comm may contain spaces and parentheses.
	text := string(data)
	i := strings.LastIndex(text, ")")
	if i < 0 || i+2 >= len(text) {
		return false
	}
	state := strings.TrimSpace(text[i+1:])
	return strings.HasPrefix(state, "Z")
}
