## 2026-12-31 03:34 - logmind.dev is 1 short page about the 3 commands

**Reasoning:** The page sold 1.x: checks on every pull request, generated pages, a commit gate, and token counts, none of which 2.0 has. Its skill link was a 404, and its install command piped a bash script to sh. The new page takes its words from the README, so a claim has 1 place to be checked.

**Alternatives considered:** Keep the sections and correct each one: most describe parts that are gone, Show the current version on the page: nothing made anyone update it at a release, so it went stale

**Implications:**
- The page and the social image don't say which version is current or when it came out, so a release needs no change here
- When the README's example changes, change it in site/app/page.tsx too

---

