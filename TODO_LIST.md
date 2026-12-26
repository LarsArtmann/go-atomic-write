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

## High Impact

| Task | Status | Impact | Effort | Evidence |
| --- | --- | --- | --- | --- |
| CI-red and deploy-freeze alarm: a scheduled workflow that opens or updates an issue when master's CI is red or the deployed changelog page's newest version lags the latest tag — the site sat on v0.7.0 for 32 days (2026-11-23 to 2026-12-25) with the Website workflow red on every push and nobody saw it | 🔴 TODO | High | M | `AGENTS.md` emnapi gotcha; `docs/status/2026-12-26_01-44…` §f.2 |
| Triage the 14 Dependabot vulnerabilities on the default branch (3 high, 11 moderate): list the packages, fix the reachable ones, record each accepted one with a reason | 🔴 TODO | High | M | Dependabot banner on the 2026-12-25 push; `docs/status/2026-12-26_01-44…` §f.3 |
| Bump the 16 consumer repos to v0.8.0 with `scripts/fleet-bump.sh v0.8.0`, vendor sync directly after `go mod tidy`; it pushes to every consumer, so it waits for the owner order | 🔵 BLOCKED | High | M | v0.8.0 tag on `96306ef`; `docs/status/2026-12-26_01-44…` §f.1, §g.3 |

## Medium Impact

| Task                                                                                                                                                                                                                                                                                                                                                                                                                                          | Status  | Impact | Effort | Evidence                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- | ------ | ------ | -------------------------------------------------------------------------------------------------------------------- |
| Run the docs-health ANNOTATE and archive pass over the 16 overdue `docs/status/` files dated 2026-11-03 to 2026-11-24 so the cadence check of the CI docs-gates job is green again, and repeat it every 21 days: 17 unarchived files (threshold 15), oldest 52 days (threshold 21); only the 2026-11-24 file clears the pre-move row checks today, the other 15 carry 474 bare rows and 2 partial rows under `check-rows --strict` and `bare-rows`, so every row needs an evidence-based verdict before the `git mv`; the 2026-12-25 file crosses the age line on 2027-01-15 | 🔴 TODO | Medium | L      | v0.8.0 release session 2026-12-25; count corrected 2026-12-26 (`docs/status/2026-12-26_01-44…` §d.2); narrows `docs/status/2026-12-25_20-08…` §f.26 (its audit-all half is green since) |
| Brand pixel-QA: scripted glyph-ink assertion + footer-logo screenshot QA (the rest of the brand batch shipped — `brand:png` rasters, `brand-tokens.json`, SVG well-formedness gate, measured wordmark air)                                                                                                                                                                                                                                    | 🔴 TODO | Medium | M      | `scripts/generate-brand-assets.mjs`; `docs/status/2026-11-03_23-29…` §5.2–5.7                                        |
| CRM journal export still lands 0644 — migrate the call site to `WriteFuncWithPerm` (the issue #20 operator goal: export lands 0600); library half shipped in the 19:55 session, consumer half open                                                                                                                                                                                                                                            | 🔴 TODO | Medium | S      | `docs/status/2026-11-04_19-55…` §b; crm repo `journal` export call site                                              |
| Umask-semantics decision + documentation for the `*Perm` variants (`os.OpenFile` masks the requested mode; document what 0600 means under umask 022 vs 077 or decide to normalize)                                                                                                                                                                                                                                                            | 🔴 TODO | Low    | S      | `docs/status/2026-11-04_19-55…` §e item 2                                                                            |
| Run the full canonical `buildflow` gate once on master: the v0.8.0 release session ran only the `golangci-lint` step uncached plus direct go commands, so the JS steps never saw the changed lockfile | 🔴 TODO | Medium | M | `AGENTS.md` Commands table; `docs/status/2026-12-26_01-44…` §f.6 |
| Lockfile guard for the emnapi pairing: a `node --test` case in `website/scripts/tests/` that fails when `@astrojs/astro2tsx` is paired with `@emnapi/runtime@2` in `pnpm-lock.yaml` | 🔴 TODO | Medium | S | `website/pnpm-workspace.yaml` `overrides`; `docs/status/2026-12-26_01-44…` §f.7 |
| repo: gogenfilter — move the skipped `WriteIfChanged` call sites to `WriteIfChangedWithPerm` with 0600 (the motivating consumer of issue #25) | 🔴 TODO | Medium | S | issue #25; `docs/status/2026-12-25_20-08…` §f.9 |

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
| Release comment on issue #25: its closing comment says "Fixed on master" and "Lands with the next release" without naming it; v0.8.0 carries the fix | 🔴 TODO | Low | S | issue #25 (closed 2026-12-25); GitHub Release `v0.8.0` |
| Verify the alt domain's changelog page: `go-atomic-write.lars.software/changelog/` must render the 0.8.0 entry — only its landing page was fetched | 🔴 TODO | Low | S | `docs/status/2026-12-26_01-44…` §f.18 |
| Annotate the moot release-lane items of the 2026-12-25 20-08 report (f.1 to f.7, e.1): every one completed on 2026-12-25 but still reads as open | 🔴 TODO | Low | S | `docs/status/2026-12-25_20-08…` §e, §f |
| Remove the stale row "Wire the docs-gates battery into CI" (done since `0d48d61`, PR #23) and re-point the route arrow in the 2026-11-04 19-35 report f.33 that cites its title | 🔴 TODO | Low | S | TODO_LIST Low Impact table; `docs/status/2026-11-04_19-35…` §f.33 |
| go-release skill: add two checks — the `[Unreleased]` compare-link footer after a cut, and the live changelog page's newest version against the latest tag | 🔴 TODO | Low | S | SKILLS checkout; `docs/status/2026-12-26_01-44…` §f.12 |
| Record the lesson for other projects in the crush-config checkout (`references/lessons.md`, by commit): the scoped peer override for the emnapi breakage, and that a stale local `node_modules` hides a lockfile breakage | 🔴 TODO | Low | S | crush-config `references/lessons.md`; `docs/status/2026-12-26_01-44…` §f.11 |
| Deterministic test for the `MkdirAll` failure path (unwritable parent, wrapped error) | 🔴 TODO | Low | S | `stage.go` `tempPathFor`; `docs/status/2026-12-25_20-08…` §f.17 |
| Upstream issue at withastro/compiler-rs: the astro2tsx wasm blob is built against emnapi 1.x while its `@napi-rs/wasm-runtime` peer range admits the 2.0.0-beta runtime; verify against current upstream source first and fold in the pnpm peer-resolution question | 🔴 TODO | Low | S | lockfile diff `c7f9269..dc50b8d`; `docs/status/2026-12-26_01-44…` §f.8 |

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
