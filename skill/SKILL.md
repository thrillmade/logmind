---
name: logmind
description: >-
  Use in any project that keeps its reasons with logmind: there is a
  docs/decisions-branches/ folder or a .logmind/config.yml file, or AGENTS.md or
  CLAUDE.md mentions logmind. Load it before you change how something already
  works, and whenever you choose one way over another, add or drop a dependency,
  trade away safety, speed, or money, or decide not to do something. Also load
  it when someone asks why the project does something a certain way, or asks you
  to log, record, or write down a decision. Not for application logs, changelogs,
  or commit messages.
---

# logmind: read why, and write down why

This project keeps the reasons behind its choices in files under `docs/`. Read them before you change something, and add one when you decide something. Run every command here from the top folder of the repository.

## Read before you change something

```bash
logmind timeline
grep -rni "session" docs/decisions*
```

The first prints only some of the reasons, and in old versions only their titles. So always run the second too, with a word for the thing you're about to change, and try another word if it finds nothing. Then open the file and read the whole entry.

If a reason speaks against what you're about to do, check whether it still holds. If it does, keep to it, or ask the person you're working for. If it doesn't, make the change, and write a new entry that says what's different now.

## When to write one

Write one when you chose between 2 or more ways to do it, changed how something works on purpose, added or dropped a dependency, traded away safety, speed, or money, or decided not to do something.

Don't write one for typos, formatting, version bumps, or a fix with only 1 sensible way to do it. Write 1 for each decision, not 1 for each commit.

## Write a good title

Say what was decided, on 1 line, so that someone who reads only the title knows the choice. Name what you turned down when that makes it clearer.

- Bad: "Update session handling". It says where you worked, not what you chose.
- Good: "Keep sessions in the database, not in memory".

## Write a good reason

Write for someone who wasn't there and may want to undo it. In 2 to 4 sentences, say:

- What was wrong, or what was needed. Give the fact: what broke, what you measured, or what someone asked for.
- Why this way and not the other one.
- What would change the answer, if you know.

"Improves the session code" is a bad reason: it would fit any change to that code. The example below is a good one.

Never make up a reason. If someone else decided, write the reason they gave. If they gave none, ask, or write that none was given. Leave out passwords, keys, and private details, because the file is committed. Don't write "as discussed" or give only a ticket number: the reader may have neither.

## Add it

Do this on the branch the change is on, before you commit:

```bash
logmind log "Keep sessions in the database, not in memory" --no-commit \
  -r "Every deploy restarts the server, and a restart signed everyone out. The database is already there and survives a restart." \
  -a "Redis: 1 more server to run" \
  -i "Each request reads the database once more"
```

- **Always pass `--no-commit`.** Without it, versions before 2.0 commit every changed file. 2.0 never commits, and ignores it.
- `-r` is the reason. `-a` is a way you turned down, and why. `-i` is something the next person has to know because of the choice. `-a` and `-i` are optional, and can repeat.
- Inside double quotes, the shell runs anything in backticks and replaces `$NAME`. Leave backticks out, and write `\$` for a dollar sign.
- On the repository's default branch, whatever its name, check `logmind --version` first. Before 2.0, write the entry by hand in `docs/decisions-branches/<branch>.md` instead: there `log` adds it to `docs/decisions.md`, and a later 1.x `logmind init` can erase it.
- It prints the file it wrote to. Commit that file by name, together with the change.
- If it fails and you can't fix what it says, write the entry by hand. Don't run `logmind init` to mend it: versions before 2.0 commit many files and can erase old entries.

Never change or delete an old entry. When a decision changes, add a new one that says so.

## Without logmind

Writing it by hand is just as good. Add this to the end of `docs/decisions-branches/<branch>.md`, with each `/` in the branch name written as `__`. Make the folder and the file if they aren't there.

```markdown
## YYYY-MM-DD HH:MM - <what was decided>

**Reasoning:** <why this way and not another>

**Alternatives considered:** <a way you turned down>, <another>

**Implications:**
- <something the next person has to know>

---
```

Use your local date and time, and leave a blank line before the heading. Keep the heading in exactly that form, or `logmind timeline` can't read its date. Leave out the 2 optional parts when there's nothing to say. The full form is in [Writing a decision](https://github.com/thrillmade/logmind/blob/main/docs/decision-format.md).
