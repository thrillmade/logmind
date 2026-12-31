## 2026-12-31 03:41 - A release updates Homebrew by pull request

**Reasoning:** The tap's main has required the ci check since 30 September 2026, and only an organization admin gets past that rule. The release app pushed straight to main, so the next release would have failed at its last step, after publishing on GitHub, and Homebrew would have kept the old version.

**Alternatives considered:** Let the app past the rule: another way onto main with no check, when the plan is to take the ones it has away, Update the cask by hand at each release: easy to forget, and a wrong checksum stops the install

**Implications:**
- A release isn't on Homebrew until someone merges the pull request in thrillmade/homebrew-tap

---

