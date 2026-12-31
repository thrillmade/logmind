← back to [docs/timeline.md](../timeline.md)

## 2026-12-30 23:37 - Turn clud-bug 2.0.0 on here now, and leave logmind's own generated pages for the 2.0 build

**Reasoning:** The hosted app that reviewed pull requests was turned off on 2026-12-25, so nothing here has kept a record of a review since. The new clud-bug keeps a record of each review and refuses to land work without one. The generated pages, logmind's 4 workflows, and the hook in .claude/settings.json stay for now. This repository's own tests check its .gitattributes, its AGENTS.md block, and its workflows against what logmind installs, and the 2.0 build replaces those tests along with the code.

**Alternatives considered:** Take the generated pages out in the same change, as in the other repositories: that means rewriting tests that the 2.0 build deletes, Wait for the 2.0 build: it is the largest change this repository has planned, and it needs the reviews, Keep the old file's review notes: they describe 1.x behavior that docs/design.md replaces, and git still has them

**Implications:**
- A second reviewer looks at the installer, the release files, the Makefile, .pre-commit-config.yaml, and everything under internal, where 10 packages write files in people's repositories
- Every branch that was open before this needs a review record before it can land on dev

---

