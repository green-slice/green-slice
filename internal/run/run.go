// Package run starts one acceptance command and stops its whole process group on timeout.
package run

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const maxCapture = 8 * 1024

// Output is the outcome of one command. Stdout and Stderr are truncated.
type Output struct {
	ExitCode  *int
	Duration  time.Duration
	TimedOut  bool
	Stdout    []byte
	Stderr    []byte
	Truncated bool
	StartErr  error
}

// Run executes command in root. timeout must be positive.
// The command is not passed through a shell. Arguments are split on whitespace and quotes.
func Run(root, command string, timeout time.Duration) Output {
	start := time.Now()
	out := Output{}
	argv, err := Split(command)
	if err != nil {
		out.Duration = time.Since(start)
		out.StartErr = err
		return out
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout := &capture{}
	stderr := &capture{}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		out.Duration = time.Since(start)
		out.StartErr = err
		out.Stdout = stdout.bytes()
		out.Stderr = stderr.bytes()
		out.Truncated = stdout.truncated || stderr.truncated
		return out
	}

	wait := make(chan error, 1)
	go func() { wait <- cmd.Wait() }()

	select {
	case err := <-wait:
		out.Duration = time.Since(start)
		out.ExitCode = exitCode(err)
		if err != nil && out.ExitCode == nil {
			out.StartErr = err
		}
	case <-time.After(timeout):
		out.TimedOut = true
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-wait
		out.Duration = time.Since(start)
	}
	out.Stdout = stdout.bytes()
	out.Stderr = stderr.bytes()
	out.Truncated = stdout.truncated || stderr.truncated
	return out
}

func exitCode(err error) *int {
	if err == nil {
		code := 0
		return &code
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code := exitErr.ExitCode()
		return &code
	}
	return nil
}

// Split breaks a command into arguments. Single and double quotes group words.
func Split(s string) ([]string, error) {
	var args []string
	var b strings.Builder
	var quote rune
	escaped := false
	flush := func() {
		if b.Len() > 0 {
			args = append(args, b.String())
			b.Reset()
		}
	}
	for _, r := range s {
		if escaped {
			b.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
				continue
			}
			b.WriteRune(r)
			continue
		}
		switch r {
		case '\'', '"':
			quote = r
		default:
			if unicode.IsSpace(r) {
				flush()
				continue
			}
			b.WriteRune(r)
		}
	}
	if escaped || quote != 0 {
		return nil, fmt.Errorf("unclosed quote in command: %s", s)
	}
	flush()
	if len(args) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	return args, nil
}

type capture struct {
	buf       bytes.Buffer
	truncated bool
}

func (c *capture) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	remain := maxCapture - c.buf.Len()
	if remain > 0 {
		if len(p) > remain {
			_, _ = c.buf.Write(p[:remain])
			c.truncated = true
		} else {
			_, _ = c.buf.Write(p)
		}
	} else {
		c.truncated = true
	}
	return len(p), nil
}

func (c *capture) bytes() []byte {
	return append([]byte(nil), c.buf.Bytes()...)
}
