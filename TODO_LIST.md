# Todo List

> Short-term, actionable, bounded work items, verified against the actual code.
> For long-term vision and unrefined ideas, use ROADMAP.md.
> Items are ranked by impact. Status is verified, not assumed.

## Status legend

| Status           | Meaning                                                     |
| ---------------- | ----------------------------------------------------------- |
| 🔴 `TODO`        | Not started. Needs doing.                                   |
| 🟡 `IN_PROGRESS` | Actively being worked on.                                   |
| 🔵 `BLOCKED`     | Cannot proceed, external dependency or decision needed.     |
| 🟢 `DONE`        | Completed. Remove from this list and log in `CHANGELOG.md`. |

> Rebuilt 2026-11-03 from a full docs-health sweep; re-harvested 2026-11-04
> twice: after the release/quality session (v0.6.1, fleet bump, CSP unblock)
> and after the Lane 4–5 execution (T20–T33: gitleaks, build-script regression
> tests, CopyButton, brand pipeline + 2× rasters, brand tokens, SEO batch,
> link checker, CONTRIBUTING/deploy docs, npm-sweep tracker, when-not-to-use +
> FAQ pages, platforms matrix, Playwright smoke suite + PR preview channels).
> Third harvest 2026-11-04 evening after the v0.6.2 release + fleet bump:
> consumer-fix rows and the fleet-bump row closed (v0.6.2 shipped, 17/17
> consumers bumped), lighthouse:deployed re-verified WITH report files
> (row removed, then re-opened once when a wrong-cwd invocation showed no
> fresh reports — root cause: outputDir is cwd-relative; green from
> website/, 25 files), sitemap gate added (check-sitemap.mjs), docs-gates
> CI row added (PR #23, merged). Evidence in `CHANGELOG.md` [0.6.2],
> `docs/status/2026-11-04_20-45_fleet-bump-v062-summary.md`, and
> `docs/status/2026-11-04_19-35_v062-release-fleet-bump-inflight-status.md`.

## Medium Impact

| Task                                                                                                                                                                                                                                                                                                                                                                                                                                          | Status  | Impact | Effort | Evidence                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- | ------ | ------ | -------------------------------------------------------------------------------------------------------------------- |
| Run the docs-health ANNOTATE and archive sweep over the 15 overdue `docs/status/` reports dated 2026-11-03 to 2026-11-05 so the cadence check of the CI docs-gates job passes again: 17 unarchived reports (threshold 15), oldest 52 days (threshold 21); the pre-move row checks fail today (474 bare rows and 2 partial rows under `check-rows --strict` and `bare-rows`), so every row needs an evidence-based verdict before the `git mv` | 🔴 TODO | Medium | L      | v0.8.0 release session 2026-12-25; narrows `docs/status/2026-12-25_20-08…` §f.26 (its audit-all half is green since) |
| Brand pixel-QA: scripted glyph-ink assertion + footer-logo screenshot QA (the rest of the brand batch shipped — `brand:png` rasters, `brand-tokens.json`, SVG well-formedness gate, measured wordmark air)                                                                                                                                                                                                                                    | 🔴 TODO | Medium | M      | `scripts/generate-brand-assets.mjs`; `docs/status/2026-11-03_23-29…` §5.2–5.7                                        |
| CRM journal export still lands 0644 — migrate the call site to `WriteFuncWithPerm` (the issue #20 operator goal: export lands 0600); library half shipped in the 19:55 session, consumer half open                                                                                                                                                                                                                                            | 🔴 TODO | Medium | S      | `docs/status/2026-11-04_19-55…` §b; crm repo `journal` export call site                                              |
| Umask-semantics decision + documentation for the `*Perm` variants (`os.OpenFile` masks the requested mode; document what 0600 means under umask 022 vs 077 or decide to normalize)                                                                                                                                                                                                                                                            | 🔴 TODO | Low    | S      | `docs/status/2026-11-04_19-55…` §e item 2                                                                            |

## Low Impact

| Task                                                                                                                                                                                                                                                            | Status     | Impact | Effort | Evidence                                                                                                    |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------ | ------ | ----------------------------------------------------------------------------------------------------------- |
| samber-linter `TestBuildDriverOptions` gocognit (complexity 30 > 25) — refactor the test into subtests or extract helpers; CI red on master since before the v0.6.2 bump (baseline-red, not bump-caused)                                                        | 🔴 TODO    | Low    | S      | CI run `41781984746`/`41875377818`; routed from `docs/status/2026-11-05_01-15…` §f.16                       |
| `minimatch@3.1.5` moderate advisory (glob@7 ← rimraf@3 ← chrome-launcher ← @lhci/cli): overriding to 11 breaks glob@7's CJS API at runtime — wait for rimraf/chrome-launcher upstream majors, then re-audit                                                     | 🔵 BLOCKED | Low    | S      | `website/pnpm-workspace.yaml` `overrides`; audit 2026-11-03 (1 advisory left)                               |
| Owner actions bundle: OG previewers, Buttondown subscribe, apple-touch-icon, social-preview upload, `firebase-adminsdk` key cleanup, Actions billing wall — checklist prepared, OWNER EXECUTION PENDING                                                         | 🟡 OWNER   | Low    | S      | `docs/owner-actions-checklist.md` (step-by-step + verification per item)                                    |
| Deploy-secret follow-through: migrate CI deploys to Workload Identity Federation (Option A of the decided posture doc); the decision doc itself shipped (`6142c78`)                                                                                             | 🔴 TODO    | Low    | M      | `docs/deploy-secret-posture.md`                                                                             |
| Real-Windows test run of the fingerprint/temp-path suite — cross-compile builds every push, but the tests have never executed on Windows hardware (`rename_windows.go` retry loop + `FlushFileBuffers` durability need a windows CI test leg or one manual run) | 🔴 TODO    | Low    | M      | routed from `docs/status/2026-11-03_20-42…` row 9 (docs-gates audit 2026-11-04)                             |
| Visual-regression screenshot harness for header/docs/OG surfaces (the smoke suite covers the landing page only)                                                                                                                                                 | 🔴 TODO    | Low    | M      | routed from `docs/status/2026-11-04_02-06…` row 45 (docs-gates audit 2026-11-04)                            |
| File the CV Go-test chronic red (10/10 jobs failing on every master commit) after confirming the concurrent storm session does not own it                                                                                                                       | 🔴 TODO    | Low    | S      | `docs/status/2026-11-04_05-36…` f.24                                                                        |
| Wire the docs-gates battery into CI (it is manual-only today — every gate has been green only when a session remembers to run it; the 2026-11-04 audit-all drift went unnoticed until the next session's sweep)                                                 | 🔴 TODO    | Low    | M      | `nix run github:Artmann-Technologies/docs-gates -- run .`; routed from `docs/status/2026-11-04_19-35…` f.33 |
| Vacuum the 1.07 GB BuildFlow state DB (preflight warning) — compact or archive+recreate the database; disk bloat from the result cache                                                                                                                          | 🔴 TODO    | Low    | S      | routed from `docs/status/2026-11-24_06-26…` §f.26                                                           |
| Add a coverage report to CI (none exists today) — `go test -cover` artifact on the release commit                                                                                                                                                               | 🔴 TODO    | Low    | S      | routed from `docs/status/2026-12-25_20-08…` §f.16                                                           |
| Document the tag-commit-vs-changelog-move exception in CONTRIBUTING's release runbook (the v0.7.0 precedent; the auto-commit daemon makes exact ancestry impossible)                                                                                            | 🔴 TODO    | Low    | S      | routed from `docs/status/2026-12-25_20-08…` §f.31                                                           |

---

<!-- Guidance for the builder filling this in:
  - Source of truth is the CODE. Verify each item before adding, many
    documented TODOs are already done.
  - One task per row. If it takes more than ~2 hours, split it into smaller
    tasks.
  - Cite evidence (file:line) so the next person can verify without re-deriving.
  - DONE items should be REMOVED, not kept. Use CHANGELOG.md for history.
  - If a task is vague ("improve X"), refine it into concrete steps or move
    it to ROADMAP.md.
  - Deduplicate by semantic intent, not by text match.
  - For 80/20 impact prioritization, use the pareto-planning skill AFTER
    building the list here.
-->
