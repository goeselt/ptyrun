// ptyrun starts a child process inside a pseudo-terminal (PTY), normalizes its output line endings,
// and optionally captures the output to a file.
//
// Usage: ptyrun [-o <file>] [-umask MASK] <command> [args...]
//
// The child runs in a PTY so that C runtime stdio stays line-buffered.
// Output line endings (\r\n and isolated \r) are normalized to \n.
//
// Exit codes:
//
//	0     - child exited successfully
//	1-125 - child exit code
//	2     - usage error
//	126   - child could not be started
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/creack/pty"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout *os.File, stderr io.Writer) int {
	fs := flag.NewFlagSet("ptyrun", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outFile := fs.String("o", "", "write output to `file`")
	umaskStr := fs.String("umask", "", "set umask before exec (octal, e.g. 0022)")
	fs.Usage = func() {
		_, _ = fmt.Fprintf(stderr, "Usage: ptyrun [-o <file>] [-umask MASK] <command> [args...]\n\n")
		_, _ = fmt.Fprintf(stderr, "Run a command inside a PTY with normalized line endings.\n\n")
		_, _ = fmt.Fprintf(stderr, "Options:\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	cmdArgs := fs.Args()
	if len(cmdArgs) == 0 {
		fs.Usage()
		return 2
	}

	// Validate and apply umask before starting the child.
	if *umaskStr != "" {
		mask, err := strconv.ParseUint(*umaskStr, 8, 16)
		if err != nil || mask > 0o777 {
			_, _ = fmt.Fprintf(stderr, "ptyrun: invalid umask %q (expected octal 0000-0777)\n", *umaskStr)
			return 2
		}
		syscall.Umask(int(mask))
	}

	// Prepare output writer.
	var w io.Writer = stdout
	if *outFile != "" {
		f, err := os.Create(*outFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "ptyrun: %s\n", err)
			return 126
		}
		defer func() {
			if cerr := f.Close(); cerr != nil {
				_, _ = fmt.Fprintf(stderr, "ptyrun: close output file: %s\n", cerr)
			}
		}()
		w = io.MultiWriter(stdout, f)
	}

	// Start child inside a PTY.
	// Lifecycle is managed via signal forwarding, not context cancellation.
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...) //nolint:gosec,noctx // G204: CLI wrapper, args from user
	ptmx, err := pty.Start(cmd)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ptyrun: %s\n", err)
		return 126
	}
	defer func() {
		if cerr := ptmx.Close(); cerr != nil {
			_, _ = fmt.Fprintf(stderr, "ptyrun: close pty: %s\n", cerr)
		}
	}()

	// Forward signals to the child process.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go forwardSignals(sigCh, cmd.Process)

	// Stream normalized PTY output.
	copyDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(w, NewNormalizer(ptmx))
		close(copyDone)
	}()

	// Wait for child to exit, then drain remaining output.
	waitErr := cmd.Wait()
	signal.Stop(sigCh)
	close(sigCh)
	<-copyDone

	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			return exitErr.ExitCode()
		}
		_, _ = fmt.Fprintf(stderr, "ptyrun: %s\n", waitErr)
		return 126
	}
	return 0
}

// forwardSignals relays signals from ch to the child process. After each forwarded signal a 5-second kill timer starts;
// if the child has not exited by then, SIGKILL is sent.
func forwardSignals(ch <-chan os.Signal, proc *os.Process) {
	for sig := range ch {
		_ = proc.Signal(sig)
		go func() {
			time.Sleep(5 * time.Second)
			_ = proc.Signal(syscall.SIGKILL)
		}()
	}
}
