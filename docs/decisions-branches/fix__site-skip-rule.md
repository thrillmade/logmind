## 2026-12-31 14:04 - Name the site's folder from the top of the repository in Vercel's skip rule

**Reasoning:** Vercel runs the rule inside site/, so `site/` there meant site/site, which doesn't exist. Whenever the last deployed commit was in Vercel's clone, the rule saw no change and canceled the build. The 2.0.0 page and the correction of 1 August never went live because of it.

**Alternatives considered:** Take the rule out, and pay for a build on every commit, Use `.`, which is right only as long as the rule runs inside site/

**Implications:**
- The page goes live on a push to main that changes site/ since the last deployed commit

---

