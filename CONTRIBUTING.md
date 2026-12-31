# Contributing to logmind

Thanks for considering a contribution! logmind is small and the bar to land
useful improvements is low. This file covers the dev loop, the conventions
we keep, and how to ship a release.

logmind is a Go binary. The Python v0.6.x source tree was removed
post-cutover ([#132](https://github.com/thrillmade/logmind/pull/132)); see
[`docs/changelog-python.md`](docs/changelog-python.md) for the v0.6.x
history.

## Quick start

```bash
git clone https://github.com/thrillmade/logmind
cd logmind
make build                 # → ./bin/logmind
make test                  # full Go test suite
```

Requires Go 1.22+ (matches `go.mod`'s floor).

## Repo layout

- `cmd/logmind/` — binary entry point, and the tests that run the built binary
- `internal/cli/` — the 3 commands
- `internal/` — reading and writing entries (`decisions/`), asking git
  (`gitcli/`), replacing a file in one step (`atomicio/`), and `version/`
- `installer/` — `install.sh`, the installer that `curl` pipes to `bash`
- `scripts/sign-macos.sh` — release-time codesign + notarize helper
- `.goreleaser.yaml` — release pipeline (cross-compile, sign, brew bump)
- `docs/` — project documentation, and the reasons behind past changes
- `skill/` — source for the `logmind` skill published in the
  thrillmade/thrill-skills catalog (skills.sh); not shipped in the binary
- `site/` — marketing site (Next.js, deploys via Vercel)

## Conventions

### Decision logging

We use logmind here. When you choose one way over another, write down why:

```bash
logmind log "Short title" -r "why" -a "alternative" -i "implication" --no-commit
```

Until 2.0 is installed on your machine, keep `--no-commit`: without it, logmind
1.2.0 commits every changed and untracked file.

The command adds to `docs/decisions-branches/<branch>.md`. Commit that file with
the change. [docs/decision-format.md](docs/decision-format.md) says when to
write one.

### Tests

- Prefer table-driven tests over many one-shot functions.
- A test that needs git makes its own repository in a temporary folder, with
  its own identity, and reads none of the machine's git settings (see
  `TestMain` in `internal/cli/cli_test.go`).
- A command shown in a doc has to run. `cmd/logmind/main_test.go` checks it.

### Style

`gofmt` is canonical. CI runs `gofmt -l .` and `go vet ./...` in its lint job,
and `make build` and `make test` in the others. Run all 4 before you push.

The `make` targets:

- `make build` builds `./bin/logmind`.
- `make test` runs `go test ./cmd/... ./internal/...`. It doesn't run `gofmt`
  or `go vet`.
- `make tidy` runs `go mod tidy`.
- `make clean` deletes `bin/`.

The `.pre-commit-config.yaml` wires up universal hooks (trailing
whitespace, YAML lint, merge-conflict markers). Install with:

```bash
pip install pre-commit && pre-commit install
```

(pre-commit itself is a Python tool; that's the only Python dep left in
the dev loop.)

## Pull request checklist

- [ ] Tests added or updated (`make test` is green locally)
- [ ] A reason written with `logmind log` for any choice between 2 ways
- [ ] No committed `bin/`, `*.test`, `*.out`, or other generated artefacts

## Release process

logmind releases are tag-driven. To cut `vX.Y.Z`:

1. Set `Version` in `internal/version/version.go`. The release build takes its
   version from the tag, but a copy from `go install` prints what this file
   says.
2. Commit and merge to `main`.
3. Tag and push:
   ```bash
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```
4. The `release.yml` workflow runs GoReleaser to cross-compile binaries,
   sign + notarize the macOS build, create the GitHub Release with the
   artefacts, and open a pull request in `thrillmade/homebrew-tap`.
5. Merge that pull request. Until then, Homebrew still installs the old
   version. A test version, such as `v2.1.0-rc1`, never gets one.

   If it isn't there, look at the release on GitHub:
   - **It's published, with all its files, `SHA256SUMS` too:** don't run the
     job again, because it stops at files that are there already. Update
     `Casks/logmind.rb` by hand from `SHA256SUMS`.
   - **There's no release, it's still a draft, or files are missing:** fix what
     the job's log says, delete the unfinished release but not its tag, and run
     the job again. It builds the same commit, so a fix in the repository needs
     a new version.
6. Look at [logmind.dev](https://logmind.dev) and try its install commands.
7. If `skill/SKILL.md` changed, copy it into `skills/logmind/` in
   `thrillmade/thrill-skills`, and keep the 3 lines that catalog adds:
   `version`, `digest`, and `origin`. Its `AGENTS.md` says how to stamp the new
   version and note the sentences that went away. Agents get it once that
   catalog's `dev` reaches its `main`.

## Reporting issues / proposing features

Use the issue templates in `.github/ISSUE_TEMPLATE/`. For security
vulnerabilities please follow `SECURITY.md` (private disclosure first).

## Branch protection

`main` requires:
- The `test` workflow to pass (Go matrix aggregator — see
  `.github/workflows/test.yml`)
- At least one approving review
