# ptyrun

Run any command inside a pseudo-terminal so its output streams to CI logs live, line by line, with clean line endings.

Many programs switch to block-buffered stdio the moment they detect their output is a pipe rather than a terminal. In CI
that means logs arrive in one late burst -- or only after the process exits -- and often carry `\r\n` or stray `\r`
bytes that surface as `^M` and broken lines. `ptyrun` puts the child behind a real TTY and normalizes what comes out:

- **Live, line-buffered output.** The child sees a terminal, so it keeps flushing per line; progress shows up as it
  happens instead of all at once at the end.
- **Clean log lines.** `\r\n` and isolated `\r` become `\n`, and empty lines are dropped, so terminal-oriented output
  reads cleanly in a plain log.
- **Capture without losing the live view.** `-o <file>` writes the normalized stream to a file while still printing to
  stdout.
- **Transparent wrapper.** Signals are forwarded to the child and its exit code is passed through, so `ptyrun cmd`
  behaves like `cmd` in scripts and pipelines.

Use `ptyrun` when a command looks fine in your terminal but arrives late, garbled, or `^M`-laden in CI logs.

> [!NOTE]
>
> `ptyrun` is Linux-only. It relies on PTY allocation and is intended for CI runners and Linux hosts.

## Getting Started

### Install

Grab the latest binary from the [Releases](https://github.com/goeselt/ptyrun/releases) page and put it on your `PATH`,
or install with Go:

```bash
go install github.com/goeselt/ptyrun@latest
```

### Wrap a Command

Prefix any command with `ptyrun`. A tool that redraws a progress line with `\r` leaves `^M`-mangled output in a captured
log:

```text
$ my-tool | tee run.log
Working...^MWorking... done^M
```

Under `ptyrun` each carriage return becomes a clean line break, and the log streams as it happens:

```text
$ ptyrun my-tool | tee run.log
Working...
Working... done
```

## Usage

```text
ptyrun [-o <file>] [-umask MASK] <command> [args...]
```

| Flag          | Description                                              |
| ------------- | ------------------------------------------------------- |
| `-o <file>`   | Write normalized output to file (in addition to stdout) |
| `-umask MASK` | Set umask before exec (octal, e.g. `0022`)              |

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
# Stream a build with clean, line-buffered logs
ptyrun make build

# Capture output to a file while still printing it
ptyrun -o output.log my-command --flag value

# Set a umask before the child starts
ptyrun -umask 0022 my-build-tool
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [LICENSE](LICENSE).
