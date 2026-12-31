## 2026-12-31 02:09 - Build 2.0 with the standard library only: no command framework, and no lock

**Reasoning:** 3 commands and a few flags take less code to parse than to bend a framework to the words the design prints and to the old flags it ignores. Each entry is 1 append, so 2 at once both land without a lock file.

**Alternatives considered:** Keep cobra and override its errors and help, Keep the 1.x repository lock around each write

**Implications:**
- go.mod has no dependencies, so there is no go.sum
- A new flag is added to the table in internal/cli/cli.go

---

