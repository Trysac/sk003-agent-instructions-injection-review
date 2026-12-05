# Architecture

## Overview

`agent-instructions-injection-review` (`sk003`) is a zero-dependency Go command-line tool. Static review of the files a coding agent reads (AGENTS.md, CLAUDE.md, `.cursor/rules`, skills, README, docs) for indirect prompt injection surfaces and dangerous instructions written by the team. Deterministic, offline, stdlib-only Go. It never runs a model and never modifies a file.

## Components

| Path | Role |
|---|---|
| `cmd/agent-injection-review/` | Thin `main` package for the `agent-injection-review` binary: passes `os.Args` to the CLI and exits with its code. |
| `internal/review/` | Package review statically reviews agent instruction files (AGENTS.md, |
| `e2e/` | End-to-end tests that drive the CLI over `testdata/` fixtures. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK003-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.
