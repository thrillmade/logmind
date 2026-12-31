# `skdd-steward[bot]` GitHub App

**Renamed from `thrillmade-orchestrator[bot]`.** This file documents
**thrillmade's own installed instance** of the App (App ID 3951953) — the
instance wired into `thrillmade/logmind`'s release pipeline and, since the
weekly skill census shipped, into `thrillmade/agent-skills` too. It is not
the registration guide for other organizations — see "Registering your own
instance" under Purpose below.

Reference manifest and click-by-click registration guide for the
`skdd-steward[bot]` GitHub App. Committed to logmind for reproducibility —
if the App is ever rotated, deleted, or migrated to a different org, the
steps below produce an identical replacement.

Its permissions and event subscriptions differ from those of thrillmade's
first App, `clud-bug[bot]`: the steward has a narrower surface.

## Purpose

`skdd-steward[bot]` is the App identity behind all cross-repo writes that
originate from a thrillmade-owned workflow.

**Duties today:**

- **Release cask updates.** After every `logmind` release except a test
  version, opens a pull request in `thrillmade/homebrew-tap` with the new
  Homebrew cask.
- **Weekly skill census.** Powers `thrillmade/agent-skills`'
  `.github/workflows/skill-census.yml`, which mints a per-run installation
  token to read skill manifests across every repo in the org and file
  census verdicts. See agent-skills'
  [`docs/integrating-with-agent-skills.md`](https://github.com/thrillmade/agent-skills/blob/main/docs/integrating-with-agent-skills.md)
  for the census's design and cadence — that doc is the operator's manual
  for this duty, this file is the App spec.

**Roadmap:**

- **Catalog fan-out** — skill-catalog PRs to `thrillmade/agent-skills`
  (G7.n in the master plan).
- **Chore loop** — org-wide maintenance PRs across consumer repos,
  replacing today's per-repo `*-self-update.yml` crons with one watcher
  under this identity.
- **Steward service** — a standing service (not just workflow-minted
  tokens) running under this App identity. Contract details are drafted in
  [`thrillmade/protocol#39`](https://github.com/thrillmade/protocol/issues/39)
  and tracked in SPEC §0.3's Planned list, "Unified install and the
  steward — [skdd#6](https://github.com/thrillmade/skdd/issues/6)".

We register an App rather than mint a PAT or spin up a machine-user
account: PATs require periodic rotation and tie the
release pipeline to one human's GitHub account, and machine-user accounts
add real-account-maintenance overhead with no narrower audit story than an
App. Tokens are 1-hour installation tokens minted at workflow time by the
official `actions/create-github-app-token@v3` action — the only App-token
action compatible with the repo's `allowed_actions: selected` workflow
allowlist.

### Registering your own instance

This file documents **thrillmade's own installed instance** only. Other
organizations adopting the SkDD toolchain register a separate instance of
the same App design under their own account — that consumer-facing,
org-agnostic registration guide lives in `thrillmade/skdd`'s
`docs/skdd-steward-app.md` (introduced in `skdd#2`). Use that guide for a
fresh registration in a new org; use this file only to reproduce or reason
about thrillmade's specific instance (App ID 3951953, secrets named
`THRILLMADE_ORCHESTRATOR_*` — see "Secrets storage" below for why those
legacy names stick around here specifically).

## App identity

- **Name:** `skdd-steward`
- **Slug:** `skdd-steward` (bot identity: `skdd-steward[bot]`)
- **Homepage URL:** `https://github.com/thrillmade` (org page — the App is internal infra, not a logmind feature)
- **Owner:** `thrillmade` organization
- **Public:** no (private to the thrillmade org)

Formerly registered as `thrillmade-orchestrator` (slug
`thrillmade-orchestrator`, bot identity `thrillmade-orchestrator[bot]`).
The rename changed name, slug, and bot identity only — App ID (3951953),
private key, and installation are all unchanged; no re-registration
occurred. Anything recorded before the rename (commits, audit-log entries,
decision-log history in this repo) still shows the old
`thrillmade-orchestrator[bot]` identity — see "Audit log expectations"
below.

## Permissions

Repository-level only. No user permissions. No organization permissions.

| Permission | Access | Why |
|---|---|---|
| Contents | Read and write | Pushes a branch with the new `Casks/logmind.rb` to `thrillmade/homebrew-tap`; future skill-catalog file writes. |
| Pull requests | Read and write | Opens the pull request for that branch; reserved for skill-catalog pull requests. |
| Issues | Read and write | Census verdict filing (`gap:` / `placement:` / `promotion-candidate:` / `demotion-candidate:` / `revise:` issues, plus the weekly digest) opened by the skill census under the steward identity. **Pending installation approval at the time of writing** — requested on the App's permissions page but not yet accepted by an org owner. |
| Metadata | Read | Mandatory baseline for every App; grants read on repo name, default branch, topics. |

## Events

None.

The steward is workflow-driven — it never subscribes to webhook events.
Tokens are minted on demand inside `release.yml` (and, for the census,
inside `thrillmade/agent-skills`' `skill-census.yml`); there is no Vercel
function and no event listener.

## Installation scope

`repository_selection: all` — the App is installed across every repository
in the `thrillmade` org.

This is a **CDO-blessed** decision, not the original design. Earlier
revisions of this file documented "Selected repositories,
`thrillmade/homebrew-tap` only," with expansion planned repo-by-repo as
each new duty shipped. That plan was superseded once the weekly skill
census needed org-wide manifest reads on day one — a `selected`-repos
install would have silently blinded the census to any repo left off the
list, and the planned catalog fan-out and chore loop need the same
coverage.

**What a stolen key could do:** mint a token for every repository in the org
that lasts 1 hour, and use every permission above with it. That covers
branches, tags, releases, pull requests, and issues. Only a repository's
rulesets hold it back. The "CI must pass" ruleset keeps anything without a
green `ci` check off `main` and `dev`. The review rule, in
`16898453 org-default-protection`, doesn't stop the App, which was let past it
to push straight to `main`. Nothing in a logmind release needs that now. At the
first doubt, [rotate the key](#rotation-procedure).

Expansion or contraction of the installed-repo list happens via the App's
Installation settings page on the org — never re-register the App.

## Secrets storage

Two org-level secrets on `thrillmade`, now **org-wide visibility** (every
repo in `thrillmade` can read them). v1.0 shipped with `selected`
visibility limited to `thrillmade/logmind`; visibility widened to
org-wide once `thrillmade/agent-skills` needed the same secrets for the
weekly skill census — adding repos to a `selected` list one at a time
stopped scaling once a second consumer showed up.

- `THRILLMADE_ORCHESTRATOR_APP_ID` — the App's numeric ID (not a secret in
  the cryptographic sense, but stored as a secret to keep the wiring
  uniform across workflows).
- `THRILLMADE_ORCHESTRATOR_PRIVATE_KEY` — the RSA PEM downloaded from the
  App's settings page.

**Names predate the rename, and are kept on purpose.** Both secrets keep
the legacy `THRILLMADE_ORCHESTRATOR_*` labels — renaming an org secret
means touching every consuming workflow (`release.yml` here,
`skill-census.yml` in agent-skills, and any future consumer) in lockstep,
for a purely cosmetic win. New orgs registering their own instance use
`SKDD_STEWARD_*` naming per the public guide (`thrillmade/skdd`
`docs/skdd-steward-app.md`); this repo's secret names are a
thrillmade-specific legacy exception, not the convention to copy.

Exact commands (run after the user provides `APP_ID` and the `.pem` path
via terminal — never paste private-key material into chat):

```sh
APP_ID=12345
gh secret set THRILLMADE_ORCHESTRATOR_APP_ID \
  --org thrillmade \
  --visibility all \
  --body "$APP_ID"

cat ~/Downloads/skdd-steward.YYYY-MM-DD.private-key.pem \
  | gh secret set THRILLMADE_ORCHESTRATOR_PRIVATE_KEY \
      --org thrillmade \
      --visibility all
```

The legacy `HOMEBREW_TAP_PAT` org secret is retired after G1.f passes.

## Why the cask goes in by pull request

The tap's `main` requires the `ci` check, under the org's "CI must pass"
ruleset. Only an organization admin gets past that one, so the App can't push
there. A release's last step would fail after the release itself is out.

The App is still named as a bypass actor on the tap's own ruleset (17128312),
from when it pushed straight to `main`. Nothing needs that now.

To see which rules apply to a branch, ask GitHub for them. Listing a
repository's rulesets isn't enough, because one can be active and match no
branch:

```sh
gh api repos/thrillmade/<repo>/rules/branches/main --jq '[.[].ruleset_id]|unique'
gh api repos/thrillmade/<repo>/rulesets/<id> \
  --jq '.bypass_actors[]? | "\(.actor_type) \(.actor_id) \(.bypass_mode)"'
```

## Click-by-click registration

USER ACTION. The agent cannot perform these steps — App creation requires
an authenticated browser session as a thrillmade org owner.

These steps describe registering **thrillmade's own instance** from
scratch (e.g. if the App is ever deleted and must be recreated
identically). If you're standing up a *different* organization's own
instance of this App design, use the public guide instead —
`thrillmade/skdd` `docs/skdd-steward-app.md`.

### Step 1 — Open the new-App page

Navigate to:

```
https://github.com/organizations/thrillmade/settings/apps/new
```

### Step 2 — Fill the form

Paste each value exactly as shown. Fields not listed should be left at
their defaults.

| Field | Value |
|---|---|
| GitHub App name | `skdd-steward` |
| Homepage URL | `https://github.com/thrillmade` |
| Description | `Org-level steward for thrillmade release infrastructure — updates the Homebrew cask, runs the weekly skill census, and (planned) skill-catalog updates and self-update fan-out across thrillmade repos.` |
| Identifying and authorizing users → Callback URL | LEAVE BLANK |
| Post installation → Setup URL | LEAVE BLANK |
| Post installation → Redirect on update | unchecked |
| Webhook → Active | UNCHECKED |
| Webhook URL | LEAVE BLANK |
| Webhook secret | LEAVE BLANK |

**Repository permissions** (every other permission stays at "No access"):

| Permission | Set to |
|---|---|
| Contents | Read and write |
| Pull requests | Read and write |
| Issues | Read and write |
| Metadata | Read-only (default; cannot be unset) |

**Organization permissions:** all "No access".

**User permissions:** all "No access".

**Subscribe to events:** check NOTHING.

**Where can this GitHub App be installed?** Only on this account.

### Step 3 — Create the App

Click "Create GitHub App" at the bottom of the form. GitHub redirects to
the App's settings page. Record the **App ID** displayed near the top of
that page (also visible in the URL after a brief redirect:
`https://github.com/organizations/thrillmade/settings/apps/skdd-steward`).

### Step 4 — Generate the private key

On the App's settings page, scroll to the "Private keys" section. Click
"Generate a private key". The browser downloads a `.pem` file named
`skdd-steward.YYYY-MM-DD.private-key.pem` to your default download
directory.

Move the file somewhere outside the repo working tree — do not commit it,
do not check it into any logmind clone. The `~/Downloads/` default
location is fine until Step 6.

### Step 5 — Install the App on every repository in the org

In the left sidebar of the App's settings page, click "Install App". Find
the `thrillmade` row and click "Install" next to it. On the install page:

1. Select "All repositories" (`repository_selection: all` — see
   "Installation scope" above for why this is the blessed default now,
   not `thrillmade/homebrew-tap` alone).
2. Click "Install".

GitHub records the installation and returns you to the App settings.

### Step 6 — Hand secrets to the agent

Provide `APP_ID` and the `.pem` to the agent **via the terminal only** —
never paste private-key material into chat. Run these commands yourself
(replace `12345` with the actual App ID, and the date in the `.pem`
filename with the real download date):

```sh
APP_ID=12345
gh secret set THRILLMADE_ORCHESTRATOR_APP_ID \
  --org thrillmade \
  --visibility all \
  --body "$APP_ID"

cat ~/Downloads/skdd-steward.2026-06-03.private-key.pem \
  | gh secret set THRILLMADE_ORCHESTRATOR_PRIVATE_KEY \
      --org thrillmade \
      --visibility all
```

Once both secrets are stored, securely delete the local `.pem`:

```sh
rm ~/Downloads/skdd-steward.2026-06-03.private-key.pem
```

Note: `rm` is not a secure-erase on APFS/HFS+/most filesystems — the file
remains recoverable until the blocks are reused. If your threat model
requires unrecoverable deletion, use `shred -u` (Linux) or `srm` (macOS,
if installed), or simply rotate the key (see "Rotation procedure" below)
whenever you have reason to suspect compromise; rotation invalidates the
old PEM regardless of whether physical bits survived.

## Workflow integration

Add the following block to `.github/workflows/release.yml`, immediately
before the GoReleaser steps. Pass `steps.app_token.outputs.token` as the
`HOMEBREW_TAP_PAT` env value on both the snapshot and release GoReleaser
steps — the env-var name stays unchanged for a minimal diff; the secret
behind it is now an App token.

```yaml
      # actions/create-github-app-token@v3 is the official action and the
      # only App-token action compatible with this repo's
      # `allowed_actions: selected` workflow allowlist (tibdex/github-app-token
      # is NOT permitted — verified-Marketplace and actions/* only).
      - name: Mint orchestrator App installation token
        id: app_token
        uses: actions/create-github-app-token@v3
        with:
          app-id: ${{ secrets.THRILLMADE_ORCHESTRATOR_APP_ID }}
          private-key: ${{ secrets.THRILLMADE_ORCHESTRATOR_PRIVATE_KEY }}
          owner: thrillmade
          repositories: homebrew-tap
```

Then, on the release-path GoReleaser step:

```yaml
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          # Was secrets.HOMEBREW_TAP_PAT (personal PAT, retired post-G1.f).
          # Now sourced from the steward App's installation token.
          HOMEBREW_TAP_PAT: ${{ steps.app_token.outputs.token }}
```

The snapshot step gets the same token. It runs with `--skip=homebrew`, so
nothing reaches the tap, but a missing secret shows up there and not in a real
release.

The `homebrew_casks` block in `.goreleaser.yaml` pushes the cask to a branch
named for the version and opens the pull request, with that token. Its commits
carry the App's name and
`290402642+skdd-steward[bot]@users.noreply.github.com`. The number is the bot
user's ID (`gh api 'users/skdd-steward%5Bbot%5D' --jq .id`), not the App's:
with the App's, GitHub doesn't link the commit to the App.

## Verification

Before a release, confirm the wiring with 3 checks.

Verify both org secrets exist (visibility should now be org-wide):

```sh
gh api /orgs/thrillmade/actions/secrets | jq
```

Verify the App can open the pull request (`contents` and `pull_requests` both
say `write`):

```sh
gh api /apps/skdd-steward --jq .permissions
```

Smoke-test the token mint without tagging a real release by triggering a
`workflow_dispatch` dry-run on `release.yml`. Confirm the
"Mint orchestrator App installation token" step succeeds and the snapshot
GoReleaser step completes — even though `--skip=homebrew` means no actual
cross-repo push happens in dry-run mode, a successful token mint proves
secrets + App-install + permission scope are all wired correctly.

```sh
gh workflow run release.yml -f dry_run=true
gh run watch
```

## Rotation procedure

If the App's private key needs rotation (suspected compromise, scheduled
rotation cycle, or after the lossy delete in Step 6 if you want a clean
slate), follow these steps. Generate a new key first, then revoke the old
one — never the reverse, or you'll lock out the workflow mid-rotation.
Navigate to
`https://github.com/organizations/thrillmade/settings/apps/skdd-steward`,
scroll to "Private keys", click "Generate a private key" to download a
new `.pem`, then re-run the `gh secret set THRILLMADE_ORCHESTRATOR_PRIVATE_KEY`
command from Step 6 with the new file. Confirm a `workflow_dispatch`
dry-run succeeds with the new key in place, then return to the Private
keys section and click "Delete" on the old key. The App ID never changes
during a key rotation, so `THRILLMADE_ORCHESTRATOR_APP_ID` does not need
to be updated.

## Audit log expectations

What the steward does appears in the org audit log under the App's bot
identity. In the GitHub UI at
`https://github.com/organizations/thrillmade/settings/audit-log`, filter with
`actor:skdd-steward[bot]`. Expect a pull request on `thrillmade/homebrew-tap`
for each release except a test version. Git pushes don't show there, and
neither do the issues and comments from the weekly `skill-census.yml` run.

**Events from before the rename** (the App was previously named
`thrillmade-orchestrator`) still appear in the audit log and in this
repo's own decision-log history under the old actor name,
`thrillmade-orchestrator[bot]`. Filtering `actor:skdd-steward[bot]` will
not surface those — filter `actor:thrillmade-orchestrator[bot]` instead
for anything dated before the rename.
