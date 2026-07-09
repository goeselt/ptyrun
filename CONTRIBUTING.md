# Contributing to ptyrun

## Design

| File           | Responsibility                                                                                         |
| -------------- | ------------------------------------------------------------------------------------------------------ |
| `main.go`      | CLI entry point: flag parsing, umask, PTY start, signal forwarding, output capture, exit-code mapping. |
| `normalize.go` | `Normalizer` `io.Reader`: replaces `\r\n` and isolated `\r` with `\n` and suppresses empty lines.      |

The child process is started inside a PTY (via `github.com/creack/pty`) so its stdio stays line-buffered. Its stdin is
`/dev/null` (stdin forwarding is out of scope), and its lifecycle is managed by forwarding signals to the child, not by
context cancellation. `Normalizer` is a self-contained stream wrapper -- its only state is the carry-over between reads
-- with no dependency on the process-management code. PTY allocation makes the tool and its tests Linux-only.

## Development Setup

Go 1.24 or later. One external dependency (`github.com/creack/pty`).

```bash
git clone https://github.com/goeselt/ptyrun.git
cd ptyrun
make build
```

## Local Verification

Run the same checks used by CI:

```bash
make check
```

Lint:

```bash
docker pull ghcr.io/goeselt/pedant:latest
docker run --rm -v "$(pwd):/work" ghcr.io/goeselt/pedant:latest
```

## Submitting Changes

Commit messages and PR titles must follow [Conventional Commits](https://www.conventionalcommits.org/). The release
pipeline uses the PR title to determine the next version.
