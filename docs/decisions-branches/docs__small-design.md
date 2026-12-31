# Decisions — docs/small-design

## 2026-12-24 18:36 - logmind 2.0 is 3 commands, and never commits, pushes, or blocks

**Reasoning:** It grew to 24 commands, hooks, workflows, and derived pages that push commits by themselves. Its checks failed for reasons that had nothing to do with a change, so people worked around them, and the history it is for was kept unevenly. Writing a reason and reading it back is the part that was used and worth keeping.

**Alternatives considered:** Keep it all and fix the open issues; drop it and keep reasons only in commit messages

**Implications:**
- Whether a change has a reason is asked by clud-bug's reviewer, not by a gate here
- The 21 removed names exit 0 and do nothing, so an old hook can't block a commit
- docs/timeline.md goes, and old links to it stop working

---
