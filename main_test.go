package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_noArgs(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("stderr missing Usage, got: %s", stderr.String())
	}
}

func TestRun_help(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"--help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("stderr missing Usage, got: %s", stderr.String())
	}
}

func TestRun_unknownFlag(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"--verbose"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRun_invalidUmask(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"-umask", "9999", "echo", "hi"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid umask") {
		t.Errorf("stderr missing 'invalid umask', got: %s", stderr.String())
	}
}

func TestRun_echoCommand(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"echo", "hello"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0, stderr: %s", code, stderr.String())
	}
	if got := stdout.String(); got != "hello\n" {
		t.Errorf("stdout = %q, want %q", got, "hello\n")
	}
}

func TestRun_exitCodePassthrough(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"sh", "-c", "exit 7"}, &stdout, &stderr)
	if code != 7 {
		t.Fatalf("exit code = %d, want 7", code)
	}
}

func TestRun_signalExitCode(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"sh", "-c", "kill -TERM $$"}, &stdout, &stderr)
	if code != 143 {
		t.Fatalf("exit code = %d, want 143 (128+SIGTERM)", code)
	}
}

func TestRun_stdinIsEOF(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	// cat reads stdin; with /dev/null it must see EOF and exit instead of blocking.
	code := run([]string{"cat"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0, stderr: %s", code, stderr.String())
	}
	if got := stdout.String(); got != "" {
		t.Errorf("stdout = %q, want empty", got)
	}
}

func TestRun_normalizesCarriageReturns(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	// A progress-style rewrite with \r must arrive as separate clean lines.
	code := run([]string{"printf", "x\ry\n"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0, stderr: %s", code, stderr.String())
	}
	if got := stdout.String(); got != "x\ny\n" {
		t.Errorf("stdout = %q, want %q", got, "x\ny\n")
	}
}

func TestRun_outputFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "out.log")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-o", path, "echo", "hi"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0, stderr: %s", code, stderr.String())
	}
	if got := stdout.String(); got != "hi\n" {
		t.Errorf("stdout = %q, want %q", got, "hi\n")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if got := string(content); got != "hi\n" {
		t.Errorf("output file = %q, want %q", got, "hi\n")
	}
}

func TestRun_nonexistentCommand(t *testing.T) {
	t.Parallel()
	var stdout, stderr bytes.Buffer
	code := run([]string{"/nonexistent-binary-xyz"}, &stdout, &stderr)
	if code != 126 {
		t.Fatalf("exit code = %d, want 126", code)
	}
}
