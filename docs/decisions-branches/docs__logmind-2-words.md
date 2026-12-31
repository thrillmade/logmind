## 2026-12-31 03:03 - The skill always passes --no-commit, and pairs timeline with a search

**Reasoning:** The skill reaches machines that still have 1.2.0. There, log without --no-commit commits every changed file, and timeline prints only some titles, so an agent could miss the reason it needs. 2.0 ignores --no-commit, and its timeline prints the newest 10 unless asked for more. So 1 set of instructions is right on both. Once no machine has 1.x, --no-commit can go. The search still finds reasons older than the newest 10.

**Alternatives considered:** Tell the agent to check the version first: 1 more step, and easy to skip, Write only for 2.0: on 1.2.0 it would commit files nobody meant to commit, Use timeline --all: 1.2.0 doesn't have that flag

**Implications:**
- The block init puts in AGENTS.md doesn't pass --no-commit, so the 2 differ until 1.x is gone

---

