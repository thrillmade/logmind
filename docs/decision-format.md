# Writing a decision

A commit says what changed. A decision says why it was done this way and not another, so nobody has to argue it again.

## The form

```markdown
## 2026-03-14 09:30 - Keep sessions in the database, not in memory

**Reasoning:** Every deploy restarts the server, and a restart signed everyone out. The database is already there and survives a restart.

**Alternatives considered:** Redis, signed cookies

**Implications:**
- Each request reads the database once more
- Old sessions need a nightly cleanup

---
```

- **Heading:** the date, the local time, and what was decided, on 1 line.
- **Reasoning** is required. Leave out the other 2 when there is nothing to say.
- **File:** `docs/decisions-branches/<branch>.md`, with each `/` in the branch name written as `__`. New entries go at the end.

`logmind log "<what was decided>" -r "<why>"` does all of this. Writing it by hand is just as good.

Don't change or delete an old entry. When a decision changes, add a new one that says so.

## A bad one

```markdown
## 2026-03-14 09:30 - Update session handling

**Reasoning:** Improves the session code.
```

It repeats the commit. It doesn't say what was wrong, what else was possible, or when to change it back.

## When to write one

Write one when you chose between 2 or more ways to do it, changed how something works on purpose, added or dropped a dependency, traded away safety, speed, or money, or decided not to do something.

Don't write one for typos, formatting, version bumps, or a fix with only 1 sensible way to do it. Write 1 for each decision, not for each commit, and commit it with the change. Where [clud-bug](https://github.com/thrillmade/clud-bug) reviews the work, it asks why when a change has 20 or more changed lines outside docs and touches no file in `docs/decisions-branches/`, but only once that folder is on the landing branch. The first entry makes the folder; `logmind init` doesn't.

## What a reader can count on

- Entries are in `docs/decisions-branches/*.md`, `docs/decisions.md`, and `docs/decisions-archive.md`. Nothing new goes in the last 2.
- An entry starts at a line that reads `## YYYY-MM-DD HH:MM - <title>` or `## YYYY-MM-DD - <title>`, and ends at the next such line or the end of the file. Don't add a third form.
- In a file in `docs/decisions-branches/`, the text above the first such line, or the whole file if it has none, is read as 1 entry with no date, headed by its first line. It is left out if every line that isn't blank starts with `# `, `← back to [`, `<!-- logmind-`, or `- **YYYY-MM-DD** — `.
- A file keeps its name when its branch is renamed, merged, squashed, or deleted.
- After a merge conflict in one of these files, keep both sides.

Don't count on the closing `---` or a reason (a few old entries have none), the time zone (times are local), the text above the first entry of the 2 old files, or getting the branch back from the file name.
