# logmind 2.0

**Not built yet.** For whoever builds it and whoever reviews it.

logmind keeps the history of why a project is the way it is. `logmind log` writes a reason into a file you commit with the change, and `logmind timeline` prints the reasons back, to a person or an agent. It never commits, pushes, blocks, or uses the network.

What an entry looks like: [decision-format.md](decision-format.md).

## The commands

All 3 work from any folder in the repository. Results go to stdout, everything else to stderr. Exit 1 means it refused, or couldn't read or write a file. Anything else is 0.

### `logmind log "<what was decided>" -r "<why>"`

Adds 1 entry to the end of this branch's file. `-a "<alternative>"` and `-i "<implication>"` are optional and can repeat.

```
Wrote the reason to docs/decisions-branches/feat__x.md. Commit that file with the change.
```

Every refusal starts with `logmind: ` and ends with ` Nothing was written.` Between them:

| When | It prints |
|---|---|
| no reason | `there is no reason. Add -r "<why this way and not another>".` |
| no title, or 2 | `give 1 title, in quotes: logmind log "<what was decided>" -r "<why>".` |
| no branch | `this isn't on a branch, so the reason has no file. Make a branch with git switch -c <name>, or finish the rebase, then run it again.` |
| no repository | `git can't tell which repository this is (<what git said>).` |
| link to outside | `<path> leads out of this repository.` |
| can't write | `<what the system said>.` |

A line in the reason that starts with `## ` gets a `\` in front, so it can't pass for a heading.

### `logmind timeline [-n <count>] [--all]`

Prints the newest 10 entries, whole, newest first, with the file's path under each heading. An entry without a time comes last in its day. With equal times in 1 file, the lower entry is newer. On stderr:

| When | It prints |
|---|---|
| more to show | `10 of 378. For the rest: logmind timeline --all` |
| none yet | `No reasons here yet. Write one with: logmind log "<what was decided>" -r "<why>"` |
| unreadable heading | `logmind: <path>:<line> looks like an entry, but its heading can't be read. Make it: ## YYYY-MM-DD HH:MM - <title>` |
| can't read | `logmind: <what the system said>.` It prints the rest, and exits 1. |

### `logmind init`

Puts this block in `AGENTS.md` and writes nothing else:

```markdown
<!-- logmind-start -->
<!-- logmind-block-version: v11 -->
## Why it is this way

Before you change how something works, read why it is that way: `logmind timeline`

When you choose one way over another, write down why, before you commit:
`logmind log "<what was decided>" -r "<why this way and not another>"`

It only adds to this branch's file in `docs/decisions-branches/`. Commit that file with the change.
When to write one, and how to write it by hand: https://github.com/thrillmade/logmind/blob/main/docs/decision-format.md
<!-- logmind-end -->
```

| `AGENTS.md` | It prints |
|---|---|
| missing | `Made AGENTS.md with the logmind block in it.` |
| no block | `Added the logmind block to the end of AGENTS.md.` |
| other block | `Replaced the logmind block in AGENTS.md. The old one is in git.` |
| this block | `AGENTS.md already has this block. Nothing to do.` |
| newer block | `AGENTS.md has a newer logmind's block. It was left alone.` |
| other block, not committed | Refuses: `AGENTS.md isn't committed, and its logmind block would be replaced. Commit AGENTS.md, then run this again.` |
| broken markers | Refuses: `AGENTS.md doesn't have exactly 1 logmind-start line with 1 logmind-end line after it. Mend that by hand, then run this again.` |

Then, if `CLAUDE.md` exists without that line, and if old files are found:

```
Claude Code reads CLAUDE.md and not AGENTS.md here. Add this line to CLAUDE.md: @AGENTS.md
An older logmind left these. While logmind 2 is installed, they can't block a commit or a merge:
  .git/hooks/pre-commit
How to take them out: https://github.com/thrillmade/logmind/blob/main/docs/design.md#moving-an-old-project-over
```

### The old names

`logmind --version` prints `logmind 2.0.0`. Old hooks, merge drivers, and workflows still call the 21 removed commands, so each does nothing, exits 0, and prints:

```
logmind: guard-commit was removed in 2.0. Nothing was done, and nothing is blocked. To find what still calls it, run logmind init.
```

For `show`, `search`, and `context` the last sentence is `To read the reasons, run logmind timeline.` `timeline --write` and `timeline --check` count as removed commands too. Other old flags of the 3 commands, `--no-commit` included, are accepted and ignored. Any other word or flag is refused.

## The rules, and how you know each holds

- **Old setups never block.** After 1.2.0's `init` and `install-hook`, a commit, an amend, and a merge where both sides changed `docs/timeline.md` work. If the old names exit 1, all 3 fail.
- **Nothing is hidden.** `--all` prints all 895 headings of the 4 projects checked, 8 of them without a time. Today's code prints 562 lines.
- **A refusal writes nothing** (#319, #328, #334). After each one, `git status` is as before.
- **The right file, or none** (#326). Without git, `log` exits 1. Today it writes to `docs/decisions.md`.
- **Nothing is written outside the repository** (#310, #316). With `docs` linked to an outside folder, that folder stays empty.
- **What a person wrote stays** (#267, #297, #325, #336). `init` changes no byte outside the markers, and never writes `CLAUDE.md`.
- **2 at once both land.** 60 `log`s at once leave 60 whole entries. Each is 1 append.
- **The docs promise only what it does** (#349, #374). A test runs every command in the block, the README, and the skill.
- **It stays small.** Under 700 lines of Go without tests. A working trial took 501.

## Branches

Kept from today: git names the branch, also in a worktree and before the first commit; `/` becomes `__`; and `timeline` reads every file. Gone: guessing the default branch, and writing to `docs/decisions.md` when there is no branch. 2 branches write 2 files, so they merge or squash cleanly. After a rename, new entries go in a new file. The same branch on 2 machines can conflict; `timeline` still prints both sides.

## What stays, and what goes

| Go package | Lines now | In 2.0 |
|---|---|---|
| `cli` | 10,461 | the 3 commands and the old names |
| `decisions`, `gitcli`, `atomicio`, `version`, and `cmd/logmind` | 2,242 | stay, cut to what those 3 need |
| the other 19 | 16,526 | gone, with `yaml.v3` |
| **All, without tests** | **29,229** | **under 700** |

The 43,008 lines of tests shrink with them. Also gone: the templates, what step 4 below deletes, the docs about both, and `docs/spec.md`, which `docs/decision-format.md` replaces. The installer stays. The README, the site, and `skill/SKILL.md` change in the same release.

## Moving an old project over

1. **Install 2.0 on every machine** (#217, #257). A 1.x `init` puts its old block back. Don't uninstall logmind before step 3: without it, `install-hook`'s hook stops every commit.
2. **On GitHub, stop requiring** `check-decisions`, `check-derived-docs`, and `check-links`. A required check whose workflow is gone never finishes.
3. **In each clone, take out the hooks** that `logmind init` lists, or only their logmind lines. One of them would undo step 4.
4. **In 1 pull request,** run `logmind init`, and delete the workflows `check-decisions`, `check-doc-links`, `logmind-self-update`, and `regen-timeline`; the pages `docs/timeline.md`, `docs/timeline-archive.md`, and `docs/file-structure.md`; `.logmind/`; and the logmind lines in `.gitattributes`, `.claude/settings.json`, and `.pre-commit-config.yaml`. An open branch that changed one of the pages conflicts once: take the deletion.
5. **Leave every decision file as it is.** Many start with a link to `docs/timeline.md`, which stops working.

## Refused

- **Committing or pushing from `log`:** it swept up unrelated changes.
- **A commit hook or a required check:** they failed for unrelated reasons. clud-bug asks instead.
- **A history page:** it went stale, and keeping it fresh meant pushing commits.
- **A search command:** `grep -r` over `docs/` does it.
- **Settings:** nothing is left to set.
- **Deleting the old setup for people:** some of those files hold their lines too.
