# logmind

logmind is a small command-line tool that keeps the reasons behind a project's changes. When you choose one way over another, you write down why. The reason goes into a file in your git repository, next to the work. Later, a person or an AI agent can read why something is the way it is before they change it.

## Start

On a Mac, with [Homebrew](https://brew.sh):

```bash
brew install thrillmade/tap/logmind
```

If you already have 1.x, upgrade before you go on: `brew upgrade thrillmade/tap/logmind`, or a command under [Other ways to install](#other-ways-to-install). Check that `logmind --version` prints 2 or higher, because the 1.x `logmind init` adds hooks and workflows to your project and can commit files.

Then, in your project's git repository:

```bash
logmind init
```

That tells the AI agents that work on your project to read the reasons and add to them. You can also write one yourself. For example:

```bash
logmind log "Sign people in with an email link, not a password" \
  -r "Most of our support mail was about lost passwords. A link leaves nothing to lose." \
  -a "Keep passwords, and make the reset page easier" \
  -i "When our email is down, nobody can sign in"
```

`logmind timeline` prints it back:

```
## 2026-12-31 02:57 - Sign people in with an email link, not a password
docs/decisions-branches/feat__sign-in.md

**Reasoning:** Most of our support mail was about lost passwords. A link leaves nothing to lose.

**Alternatives considered:** Keep passwords, and make the reset page easier

**Implications:**
- When our email is down, nobody can sign in

---
```

The second line is the file the reason is in. The rest is the entry, just as it is in that file.

## Other ways to install

On a Mac or Linux, without Homebrew:

```bash
curl -fsSL https://logmind.dev/install.sh | bash
```

With Go 1.22 or newer:

```bash
go install github.com/thrillmade/logmind/v2/cmd/logmind@latest
```

For Windows, download it from the [releases page](https://github.com/thrillmade/logmind/releases). [Installing logmind](docs/install.md) has the details for each. The `logmind` package for Python is an old version and gets no updates.

## The 3 commands

- **`logmind log "<what was decided>" -r "<why>"`** adds a reason to the file for the branch you're on, in `docs/decisions-branches/`. Commit that file with the change. `-a` adds another way you considered, and `-i` adds something that follows from the choice. Both are optional, and you can repeat them.
- **`logmind timeline`** prints the project's newest 10 reasons, newest first. `-n 25` prints 25, and `--all` prints them all.
- **`logmind init`** puts a short block of instructions in `AGENTS.md`.

`logmind --help` shows them all.

## How agents pick it up

Many AI agents read `AGENTS.md` when they start work in a project. The block `logmind init` puts there tells them to read the reasons before they change how something works, and to write one when they choose. Commit `AGENTS.md` so that everyone's agents get it. If your project has a `CLAUDE.md` without the line `@AGENTS.md`, `init` tells you to add it.

An entry is plain Markdown, so a person or an agent without logmind can [write one by hand](docs/decision-format.md).

## What it never does

- It never commits or pushes. You do that.
- It never stops a commit or a merge.
- It never uses the network.
- It never changes what you wrote in `AGENTS.md` outside its own block.

## Moving over from 1.x

First [upgrade](#start) on every machine that works on the project. 2.0 reads the entries you already have. 1.x may also have left hooks, workflows, and pages in your project. The 2.0 `logmind init` lists the ones it finds, and [Moving an old project over](docs/design.md#moving-an-old-project-over) has the steps to take them out safely.

## More

- [Writing a decision](docs/decision-format.md): when to write one, and what a good one says
- [The design](docs/design.md): exactly what each command does, and what was left out
- [The skill](skill/SKILL.md): instructions an agent can load, with how to write a good reason
- [Contributing](CONTRIBUTING.md), [security](SECURITY.md), and the [MIT license](LICENSE)
