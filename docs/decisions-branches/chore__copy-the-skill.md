## 2026-12-31 03:54 - A release no longer asks a model to rewrite the skill

**Reasoning:** On every tag, a workflow sent the commit titles to a model and opened a pull request in thrill-skills with its edit of the old copy. The skill has been written here, in skill/SKILL.md, since 2.0, so that edit could only drift from it. Commit titles also say little about what the skill has to tell an agent.

**Alternatives considered:** Have the workflow copy the file: the catalog wants a new version number and digest and a note for each removed sentence, so its checks would fail on a plain copy, Leave it and close its pull request each time: work at every release for nothing

**Implications:**
- Copying the skill is step 6 of a release in CONTRIBUTING.md, and nothing checks that the 2 copies match
- Nothing here uses the secrets AGENT_SKILLS_NOTIFY_PAT and ANTHROPIC_API_KEY anymore

---

