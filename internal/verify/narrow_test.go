package verify

import (
	"strings"
	"testing"

	"github.com/green-slice/green-slice/internal/detect"
)

func TestNarrowPytestExactCommand(t *testing.T) {
	got, note := narrow(t.TempDir(), "pytest", detect.Result{DefaultTest: "pytest"}, []string{"tests/test_ok.py"})
	if got != "pytest tests/test_ok.py" {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowLeavesPytestWithArgs(t *testing.T) {
	got, note := narrow(t.TempDir(), "pytest -q", detect.Result{DefaultTest: "pytest -q"}, []string{"tests/test_ok.py"})
	if got != "pytest -q" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(note, "无法可靠缩窄") {
		t.Fatalf("note %s", note)
	}
}

func TestNarrowJestWhenDeclared(t *testing.T) {
	got, note := narrow(t.TempDir(), "npm test", detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"})
	if got != "npx jest src/a.test.js" {
		t.Fatalf("got %q note %s", got, note)
	}
}

func TestNarrowKeepsHandwrittenCommand(t *testing.T) {
	got, note := narrow(t.TempDir(), "node -e process.exit(0)", detect.Result{DefaultTest: "npm test", Jest: true}, []string{"src/a.test.js"})
	if got != "node -e process.exit(0)" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(note, "手写") {
		t.Fatalf("note %s", note)
	}
}
