# Decisions — fix/notify-into-dev

## 2026-12-25 19:55 - A release proposes its skill update into the catalog's dev, and only there

**Reasoning:** Work in the skill catalog lands on dev. This workflow read the skill from main, started its branch there, and opened its pull request into main, so it proposed changes to text that was already old and went around the staging branch.

**Alternatives considered:** Fall back to main when dev is missing: that would hide the fault and bring back the same pull request into main

**Implications:**
- Without a dev branch in the catalog the job fails and says so, and the fallback issue still marks the release
- The tag triggers this file as it is on the tagged commit, so it has to be on main before 2.0 is tagged

---
