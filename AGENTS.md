# AGENTS.md

This is the canonical instruction file for AI coding agents working in this
repository. Tools that understand `AGENTS.md` (Cursor, Codex, Windsurf, Claude
Code, Cline, Continue, Aider, Amazon Q, ...) read this file directly. Per-tool
files like `CLAUDE.md` or `.cursorrules` are stubs that point here so the
guidance lives in one place.

## How work lands here

Finished work goes into `dev`, through clud-bug. When a piece is finished and committed, `clud-bug review <commit>` prints the briefs. Send each one whole to its own `reviewer` agent, fix what blocks, push, open a pull request into `dev`, and run `clud-bug land <pull request>` once every check has finished. [clud-bug's review record](https://github.com/thrillmade/clud-bug/blob/main/docs/review-record.md) has the rest. Only the owner merges into `main`.

**Until 2.0 is installed on your machine, pass `--no-commit`**: `logmind log "<what was decided>" -r "<why>" --no-commit`, then commit that file by name, with your own files, using git. Without it, logmind 1.2.0 commits every changed file in the folder.

<!-- logmind-start -->
<!-- logmind-block-version: v11 -->
## Why it is this way

Before you change how something works, read why it is that way: `logmind timeline`

When you choose one way over another, write down why, before you commit:
`logmind log "<what was decided>" -r "<why this way and not another>"`

It only adds to this branch's file in `docs/decisions-branches/`. Commit that file with the change.
When to write one, and how to write it by hand: https://github.com/thrillmade/logmind/blob/main/docs/decision-format.md
<!-- logmind-end -->

## Release infrastructure

Cross-repo writes from this project's workflows (Homebrew cask bumps today;
skill-catalog PRs later) are signed by the
`skdd-steward[bot]` GitHub App (renamed from `thrillmade-orchestrator[bot]`;
same App ID, key, and installation), NOT a personal PAT. See
[`docs/orchestrator-app.md`](docs/orchestrator-app.md) for the App spec,
permissions, ruleset bypass details, and rotation procedure.

## Project Overview

**logmind** is a small CLI (Go) that keeps the reasons behind a project's
changes. `log` writes one, `timeline` prints them, and `init` puts a block in
`AGENTS.md`. It never commits, pushes, blocks, or uses the network.
[docs/design.md](docs/design.md) says exactly what it does, and
[docs/decision-format.md](docs/decision-format.md) gives the entry form. Entry
point `cmd/logmind/main.go`; code under `internal/`. It works with clud-bug
(review) and the skill catalog (`thrillmade/agent-skills`).

## Development Commands

```bash
go build ./cmd/logmind      # build the binary
make test                   # run the full suite
go vet ./...                # static checks
gofmt -l .                  # list any unformatted files
```
