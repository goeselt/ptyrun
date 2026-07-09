package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRun_noArgs(t *testing.T) {
	t.Parallel()
	stdout := makeTempFile(t)
	var stderr bytes.Buffer
	code := run(nil, stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("stderr missing Usage, got: %s", stderr.String())
	}
}

func TestRun_help(t *testing.T) {
	t.Parallel()
	stdout := makeTempFile(t)
	var stderr bytes.Buffer
	code := run([]string{"--help"}, stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("stderr missing Usage, got: %s", stderr.String())
	}
}

func TestRun_unknownFlag(t *testing.T) {
	t.Parallel()
	stdout := makeTempFile(t)
	var stderr bytes.Buffer
	code := run([]string{"--verbose"}, stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRun_invalidUmask(t *testing.T) {
	t.Parallel()
	stdout := makeTempFile(t)
	var stderr bytes.Buffer
	code := run([]string{"-umask", "9999", "echo", "hi"}, stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "invalid umask") {
		t.Errorf("stderr missing 'invalid umask', got: %s", stderr.String())
	}
}

func TestRun_echoCommand(t *testing.T) {
	t.Parallel()
	stdout := makeTempFile(t)
	var stderr bytes.Buffer
	code := run([]string{"echo", "hello"}, stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0, stderr: %s", code, stderr.String())
	}
}

func TestRun_nonexistentCommand(t *testing.T) {
	t.Parallel()
	stdout := makeTempFile(t)
	var stderr bytes.Buffer
	code := run([]string{"/nonexistent-binary-xyz"}, stdout, &stderr)
	if code != 126 {
		t.Fatalf("exit code = %d, want 126", code)
	}
}

func makeTempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}
