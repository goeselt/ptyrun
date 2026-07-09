# ptyrun

A command-line tool that runs a child process inside a pseudo-terminal (PTY), normalizes its output line endings to
`\n`, and optionally captures the output to a file.

Many programs switch to block-buffered stdio when they detect they are not attached to a terminal, so in CI logs their
output arrives late, out of order, or only after the process exits. Running them under `ptyrun` gives them a real TTY,
keeping their stdio line-buffered and their output readable in real time.

> [!NOTE] `ptyrun` is Linux-only. It relies on PTY allocation and is intended for CI runners and Linux hosts.

## Installation

### Download a Release Binary

Grab the latest binary from the [Releases](https://github.com/goeselt/ptyrun/releases) page and put it on your `PATH`.

### Install With Go

```bash
go install github.com/goeselt/ptyrun@latest
```

## Usage

```text
ptyrun [-o <file>] [-umask MASK] <command> [args...]
```

| Flag          | Description                                             |
| ------------- | ------------------------------------------------------- |
| `-o <file>`   | Write normalized output to file (in addition to stdout) |
| `-umask MASK` | Set umask before exec (octal, e.g. `0022`)              |

The child process runs inside a PTY so its C runtime keeps stdio line-buffered. The normalizer replaces `\r\n` sequences
and isolated `\r` bytes with `\n`, and suppresses empty lines. Output goes to stdout and, with `-o`, also to a capture
file.

```mermaid
flowchart LR
    A["Child Process"] -- raw bytes --> B["PTY"]
    B -- "\r\n or \r" --> C["Normalizer"]
    C -- "\n only" --> D["stdout"]
    C -- "\n only" --> E["output file (-o)"]
```

## Signal Handling

Signals (`SIGINT`, `SIGTERM`, `SIGHUP`, `SIGQUIT`) are forwarded to the child process. If the child does not exit within
5 seconds after a forwarded signal, `SIGKILL` is sent.

## Exit Codes

| Code   | Meaning                          |
| ------ | -------------------------------- |
| 0      | Child exited successfully        |
| 1--125 | Child exit code (passed through) |
| 2      | Usage error                      |
| 126    | Child could not be started       |

## Examples

```bash
# Run a command with normalized, line-buffered output
ptyrun my-command --flag value

# Capture output to a file (also printed to stdout)
ptyrun -o output.log my-command --flag value

# Set a umask before the child starts
ptyrun -umask 0022 my-build-tool
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [LICENSE](LICENSE).
