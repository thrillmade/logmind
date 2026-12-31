# logmind 2.0

For whoever builds it and whoever reviews it.

logmind keeps the history of why a project is the way it is. `logmind log` writes a reason into a file you commit with the change, and `logmind timeline` prints the reasons back, to a person or an agent. It never commits, pushes, blocks, or uses the network.

## The commands

All 3 work from any folder in the repository. Results go to stdout, everything else to stderr. Exit 1 means it refused, or couldn't read or write a file; anything else is 0 (#319, #328). A refusal starts with `logmind: ` and ends with ` Nothing was written.`, which the tables leave out.

`logmind`, `logmind --help`, `logmind -h`, `logmind help`, and `--help` or `-h` after any of the 3 print this, exit 0, and write nothing:

```
logmind log "<what was decided>" -r "<why>" [-a "<alternative>"]... [-i "<implication>"]...
  Write down why, in this branch's file.
logmind timeline [-n <count>] [--all]
  Print the reasons, newest first: 10 of them, or as many as you ask for.
logmind init
  Put the logmind block in AGENTS.md.
```

Any other word or flag is refused:

| Refuses | It prints |
|---|---|
| unknown word or flag | `"<it>" isn't a word or flag logmind has. Run logmind --help.` |
| bad `-n` | `-n takes a number, 1 or more. Run logmind --help.` |

### `logmind log "<what was decided>" -r "<why>"`

Adds 1 entry, in the form [decision-format.md](decision-format.md) shows, to the end of `docs/decisions-branches/<branch>.md`. Git names the branch, also in a worktree and before the first commit, and each `/` becomes `__`. `-a "<alternative>"` and `-i "<implication>"` are optional and can repeat.

```
Wrote the reason to docs/decisions-branches/feat__x.md. Commit that file with the change.
```

| Refuses | It prints |
|---|---|
| no reason | `there is no reason. Add -r "<why this way and not another>".` |
| `-a` or `-i` with nothing after it | `<the flag> takes a value after it. Run logmind --help.` |
| not 1 title | `give 1 title, in quotes: logmind log "<what was decided>" -r "<why>".` |
| no branch | `this isn't on a branch, so the reason has no file. Make a branch with git switch -c <name>, or finish the rebase, then run it again.` |
| no git | `git can't tell which repository this is (<what git said>).` |
| link out | `<path> leads out of this repository.` |
| link into `.git` | `<path> leads into .git.` |
| can't write | `<what the system said>.` |

If a write is cut short, on a full disk for example, part of an entry is in the file, so this is no refusal. It exits 1 and prints this on stderr, and leaves the file as it is, because another `log` may have added after it:

```
logmind: <what the system said>. Part of the entry is at the end of <path>. Take it out.
```

Nothing a person gives it can pass for a heading. In the title, each `-a`, and each `-i`, a line break becomes a space. In the reason, line breaks stay, and a line that starts with `## ` gets a `\` in front.

### `logmind timeline [-n <count>] [--all]`

Prints the newest 10 entries, newest first: the heading, the file's path on the next line, the rest as it is in the file, and a blank line. An entry without a time comes last in its day. With equal times in 1 file, the lower entry is newer. Without git, it reads `docs/` in the current folder.

In a file in `docs/decisions-branches/`, the text above the first entry, or all of it if there is no entry, is 1 undated entry: its first line that isn't blank is the heading, the rest is the body, and it comes after every dated entry, then by path. It is left out when every line that isn't blank is a title, which starts with `# `, or one 1.x wrote, which starts with `← back to [`, `<!-- logmind-`, or `- **YYYY-MM-DD** — `. `docs/decisions.md` and `docs/decisions-archive.md` aren't read that way: 1.x put a few lines of explanation there.

It reads nothing through a link that leads out of the repository or into `.git`, for these 2 files, the folder, and each file in it. That is a file it can't read. A bad heading is a line that starts with `## `, 4 digits, and then `-`, `/`, or `.`, and isn't a heading it can read. On stderr:

| When | It prints |
|---|---|
| more left | `10 of 378. For the rest: logmind timeline --all` |
| none yet | `No reasons here yet. Write one with: logmind log "<what was decided>" -r "<why>"` |
| bad heading | `logmind: <path>:<line> looks like an entry, but its heading can't be read. Make it: ## YYYY-MM-DD HH:MM - <title>` |
| can't read | `logmind: <what the system said>.` It prints the rest, and exits 1. |
| git fails and nothing is found | `logmind: git can't tell which repository this is (<what git said>). Nothing was written.` It exits 1. |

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
| not committed | Refuses: `The logmind block in AGENTS.md isn't committed as it is now, and would be replaced. Commit it, then run this again.` |
| broken markers | Refuses: `AGENTS.md doesn't have exactly 1 logmind-start line with 1 logmind-end line after it. Mend that by hand, then run this again.` |

"Newer" is above v11. "Not committed" is another block that the file in `HEAD`, at the path a link really leads to, doesn't hold, line endings aside. Where the disk ignores case, `HEAD` may spell that path's file name another way, such as `agents.md`. A BOM before the start marker stays where it is.

Then it prints the first line below if `CLAUDE.md` exists without `@AGENTS.md`. Next, if `docs/decisions.md` or `docs/decisions-archive.md` holds an entry, or is there but behind a link out of the repository or into `.git`, and `.logmind/config.yml` or `docs/decisions.md` is missing, it prints:

```
A 1.x logmind init would erase the old entries in docs/. To stop that, make .logmind/config.yml and docs/decisions.md, even empty, where missing.
```

Last comes each group that has a file in it:

```
Claude Code reads CLAUDE.md and not AGENTS.md here. Add this line to CLAUDE.md: @AGENTS.md
While logmind 2 is installed, the logmind lines in these block nothing:
  .git/hooks/pre-commit
These still run on GitHub, whatever is installed here:
  .github/workflows/check-decisions.yml
Nothing updates these pages now:
  docs/timeline.md
How to take them out: https://github.com/thrillmade/logmind/blob/main/docs/design.md#moving-an-old-project-over
```

Group 1: files in git's hooks folder with `logmind-hook-version` or a line that starts with `logmind check-decisions`, `.gitattributes` with `merge=logmind-`, and `.claude/settings.json` with a command that starts with `logmind guard-commit`. Groups 2 and 3: the workflows and pages step 4 below names, if they mention logmind. A hooks path that isn't a folder, such as `/dev/null`, holds no hooks.

### The old names

`logmind --version` prints `logmind 2.0.0`. Old hooks, merge drivers, and workflows still call the 21 removed commands, so each does nothing, exits 0, and prints:

```
logmind: guard-commit was removed in 2.0. Nothing was done, and nothing is blocked. To find what still calls it, run logmind init.
```

For `show`, `search`, and `context` it ends `To read the reasons, run logmind timeline.` `timeline --write` and `timeline --check` count as removed. Other old flags, `--no-commit` included, are ignored.

## The rules, and how you know each holds

- **Old setups never block.** After 1.2.0's `init` and `install-hook`, a commit, an amend, and a merge where both sides changed `docs/timeline.md` work. If the old names exit 1, all 3 fail.
- **Moving over loses no entry.** In a project with `.logmind/config.yml` and `docs/decisions.md`, take the steps below in any order, with a 1.x `init` between them: every entry is still there. Without either file, the ones in `docs/decisions.md` and `docs/decisions-archive.md` are gone.
- **Nothing is hidden.** On 31 December 2026, `--all` printed every line of the 1,808 dated and 55 undated entries on the `dev` of the 9 projects checked. Of 895 entries in 4 of them earlier, the 1.x code showed 562.
- **A refusal writes nothing** (#334). After each one, `git status` is as before.
- **The right file, or none** (#326). Without git, `log` exits 1. 1.x wrote to `docs/decisions.md`.
- **It writes only in the repository** (#310, #316). With `docs` linked outside, the folder there stays empty.
- **What a person wrote stays** (#267, #297, #325, #336). `init` changes no byte outside its markers.
- **2 at once both land.** 60 `log`s at once, each 1 append, leave 60 whole entries. 2 branches write 2 files.
- **The docs promise only what it does** (#349, #374). A test runs every command they show.

## What stays, and what goes

Without tests, 1.x had 29,229 lines of Go in 25 packages. 2.0 has about 700.

- **Stay, cut to what the 3 commands need:** `cli` (10,461 lines), `decisions` (399), `gitcli` (1,270), `atomicio` (290), `version` (249), and `cmd/logmind` (34).
- **Go:** the other 19 packages (16,526 lines), `yaml.v3`, most of the 43,008 lines of tests, the templates, what step 4 deletes, `logmind check-links` in `.pre-commit-config.yaml`, and, in `docs/`, `ai-agent-files`, `custom-integrations`, `first-decision-example`, `plan`, `roadmap`, and `spec` (now `decision-format`).
- **Change in the same release:** the README, the site, and `skill/SKILL.md`. The installer stays as it is.

## Moving an old project over

1. **Install 2.0 on every machine** (#217, #257). A 1.x `init` puts its block, hooks, and workflows back. Don't uninstall logmind before step 3: without it, `install-hook`'s hook stops every commit.
2. **On GitHub, stop requiring** `check-decisions`, `check-derived-docs`, and `check-links`, also in any file those rules are applied from. Required checks without a workflow block every merge.
3. **In each clone, take out the git hooks** `logmind init` lists, or their logmind lines. One undoes step 4.
4. **In 1 pull request,** run `logmind init`, and:
   - delete the workflows `check-decisions`, `check-doc-links`, `logmind-self-update`, and `regen-timeline`
   - delete the pages `docs/timeline.md`, `docs/timeline-archive.md`, and `docs/file-structure.md`; leave old links to them; an open branch that changed one conflicts once, so take the deletion
   - take out the `merge=logmind-` lines in `.gitattributes`, and the hook in `.claude/settings.json` whose command starts with `logmind guard-commit`, not one that only mentions `logmind log`
   - put this line first in `.logmind/config.yml`: `# Keep this file: without it, a 1.x logmind init erases docs/decisions.md.`
   - if that file or `docs/decisions.md` is missing, make it before you do any other step; an empty `docs/decisions.md` is enough
5. **Never delete `.logmind/config.yml` or a decision file.** If that file or `docs/decisions.md` is missing, a 1.x `init` writes empty templates over `docs/decisions.md` and `docs/decisions-archive.md`, and commits that.

## Refused

- **Committing or pushing from `log`:** it swept up unrelated changes.
- **A commit hook or a required check:** they failed for unrelated reasons. clud-bug asks instead.
- **A history page:** it went stale, and keeping it fresh meant pushing commits.
- **A search command:** `grep -r` over `docs/` does it.
- **Settings:** nothing is left to set.
- **Deleting the old setup for people:** some of those files hold their lines too.
