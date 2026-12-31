## 2026-12-31 14:32 - Refuse a trailing -a or -i, and find a block committed as agents.md

**Reasoning:** log dropped a trailing -a or -i without a word, so a person could think the alternative was saved. On a disk that ignores case, init told people to commit a file that was committed already.

**Alternatives considered:** Compare names without case everywhere: on Linux, agents.md and AGENTS.md are 2 files

**Implications:**
- init also warns when docs/decisions.md or the archive is a link it won't follow, because what is there may be old entries

---

## 2026-12-31 14:32 - Keep ESLint 9 and TypeScript 5 for the site until Next.js allows newer ones

**Reasoning:** eslint-config-next 16.5.3 allows TypeScript below 6.1.0, and 3 of the plugins it brings stop at ESLint 9. Vercel's install fails on the first clash.

**Alternatives considered:** Drop eslint-config-next: the site would have no lint, and CI now runs it

**Implications:**
- Dependabot skips both until someone takes the 2 entries out of .github/dependabot.yml

---

