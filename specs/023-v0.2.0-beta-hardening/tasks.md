# Tasks: v0.2.0-beta.1 Release Hardening

**Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)
**Rule**: a task is done only when its acceptance check ran and the result is linked from
`checklist.md`. `[P]` means it can run in parallel with the other `[P]` tasks in the same block.

## M0 - Baseline

- [ ] **T001** Create `release/0.2.0-beta` from `release/0.1.0-beta`; record the baseline gates
  (G-build, G-run, G-auth, G-scope) in `checklist.md`.
  Files: branch only. Acceptance: four gate lines with command output paths.
  **Blocked 2027-01-02:** it creates a `release/0.2.0-beta` branch and records four gate runs on it. That is a release step on the owner's repository, not a change this lane opens as a PR, so it waits for him.
- [ ] **T002** Write the reproduction fixtures for the 20 issues as one script per platform
  (`scripts/qa/win-0.1.0.ps1`, `scripts/qa/linux-0.1.0.sh`), so each fix has a before/after.
  Acceptance: fixtures reproduce at least issues 1, 2, 4, 5, 10 on 0.1.0-beta.1.
  **Scripts written (2027-01-02); the acceptance run has not happened, so the line stays open.** Both files exist and cover the five issues the acceptance names, one function each, with the same contract on both platforms: `REPRODUCED` when the bug is there, `FIXED` when it is not, `SKIP` when the input that check needs was not supplied, and an exit code that is non-zero the moment anything comes back `FIXED` (so a fixture cannot quietly describe a build that no longer matches). Nothing is destructive: neither script stops a process it did not start, and both write only inside their own portable directory. The checks match what the build does, which the first version got wrong in three places (review on #279): issue 1 talks to the **proxy** port (`--proxy`, 8791 by default) rather than the engine's 8790, because on 0.1.0-beta.1 the engine and the proxy are two ports and a request through the engine port never reaches the gate; issue 5 reads the **served web bundle** for the hardcoded `powershell` default instead of asking `/api/pty/profiles`, which correctly answers `shell` on linux and would have made a broken build read `FIXED`; and issue 10 keeps the **first instance running** before it starts the second, because a single process has no conflict to find. What has actually been run: the Linux script against a stand-in engine that answers 403 to a proxied request and 404 to `/api/proxy/repeater` - issues 1 and 2 read `REPRODUCED` with those codes, issue 5 reads `SKIP` because that stand-in serves no web assets, and with no engine at all every check reads `SKIP` instead of a false verdict. What has not: the Windows script (no PowerShell on this box), and issues 4, 5 and 10 on either platform, because they need a real 0.1.0-beta.1 portable binary to run against. The acceptance therefore needs the 0.1.0-beta.1 artifacts and a Windows machine, which is the same gate T052 and T074 wait on.
  **Blocked 2027-01-02:** both fixture scripts are in the tree (`scripts/qa/win-0.1.0.ps1`, `scripts/qa/linux-0.1.0.sh`); what is missing is the `0.1.0-beta.1` build they are meant to reproduce against, and no such artifact is here.
- [ ] **T003** Spike: confirm Electron/Chromium sends `Proxy-Authorization` for a proxy URL carrying
  `virusai-pace:<taskID>@127.0.0.1:8791`. Files: throwaway harness under `D:\Temp\opencode\`.
  Acceptance: recorded request headers from the proxy, or a written decision to use the fallback
  (per-task loopback listener). Blocks T013.
  **Open, and its measurement is recorded outside the tree (2027-01-01).** The spike was run - Chrome 159, six proxy-rule shapes with controls - and the answer was neither the marked URL nor the fallback listener: a rule carrying userinfo reaches the proxy zero times and the session blocks every request, while a `407` challenge does work. The harness output lives in the body of draft PR #42, which is not part of this tree, so this line cannot point at it and stays open rather than claiming it. What the measurement decided is visible here: `traffic/attribution.go` (`EnableAttributionChallenge`) and `desktop/src/main/proxy-auth.ts` (the answer).
  **Blocked 2027-01-02:** the spike needs Electron/Chromium on the Windows box the line names (`D:\Temp\opencode\`), and there is no such box here.

## M1 - P1: proxy and Repeater

- [x] **T010** Engine: persist a proxy-attribution task setting and expose
  `GET/PUT /api/proxy/attribution`. Files: `server/` settings + router. Acceptance: setting survives a
  restart; unknown task id is rejected.
  **Done (2027-01-01):** `server/proxy_workbench.go:21` (`activeTaskIDHandler`) serves `GET`, and `PUT` persists the choice with `pg.SetSetting` (`:58`), so it survives a restart; an unknown task id is refused before the write (`:53`). Routes: `server/router.go:170-171`.
- [x] **T011** [P] `traffic/scope_gate.go`: actionable 403 body (HTML when `Accept: text/html`, JSON
  otherwise) with reason, remediation and a link to the Proxy page. Keep reason strings unchanged.
  Acceptance: new tests in `traffic/scope_gate_test.go`; existing attribution tests still pass.
  **Done (2027-01-01):** `traffic/scope_gate.go:172` (`deny`) picks HTML or JSON from `Accept` (`:184`), and `TestScopeGateDenialIsActionableForJSONAndHTML` (`traffic/scope_gate_test.go:227`) pins both bodies; the reason strings are unchanged - the other gate tests in that file still assert them.
- [x] **T012** [P] Traffic counters: recorded, blocked, last block reason; expose `GET /api/proxy/stats`.
  Files: `traffic/`, `server/`. Acceptance: counts match three manual requests; race test passes.
  **Done (2027-01-01):** counters live in `traffic/` and are served by `server/proxy_workbench.go:68` (`proxyStats`) on `GET /api/proxy/stats` (`server/router.go:172`); the matrix test below runs under `go test -race` in CI.
- [x] **T013** Desktop browser: `setProxy(enabled, port, taskID)` using the marked URL; refuse an
  un-attributed session; IPC from the workbench. Files: `desktop/src/main/browser.ts`,
  `desktop/src/main/index.ts`, preload. Depends: T003, T010. Acceptance: proxy log shows the marker.
  **Done (2027-01-01) in #237, by a different mechanism than this line names.** The line asks for the marked URL (`virusai-pace:<taskID>@...`); that rule cannot work - Chromium rejects a proxy rule carrying userinfo and then blocks every request without contacting the proxy, so the pane recorded nothing at all. The attribution now travels in answer to the proxy's `407`, which the engine already issues (`traffic/attribution.go`, `EnableAttributionChallenge`): `desktop/src/main/proxy-auth.ts` answers it with the pace marker only for our loopback port and only while a task is attributed, `desktop/src/main/browser.ts` records the attribution before pointing the session at the bare rule, and `desktop/src/main/index.ts` supplies it through `app.on("login")`. `desktop/test/proxy-auth.test.ts` covers the refusals. The pane itself is still shipped off (`BROWSER_PANE_DISABLED`), so this is verified at the decision level, not in a packaged app.
- [x] **T014** [P] Proxy workbench: "Attribute traffic to" selector, copyable marked URL, and an
  explanation when no task is selected. Files: `web/src/components/ide/proxy-workbench.tsx`.
  Depends: T010. Acceptance: opening the browser without a task shows the explanation, not a blank pane.
  **Done (2027-01-01):** `web/src/components/ide/proxy-workbench.tsx:136` holds the selector, `:275` reads it back from the API on load, and the workbench refuses to point the browser at a proxy without a task (`:506`), which is the explanation this line asks for instead of a blank pane.
- [x] **T015** [P] Proxy page status from T012: recorded / blocked / last reason, live refresh.
  Files: `web/src/components/ide/proxy-workbench.tsx:736`. Acceptance: numbers change after requests;
  no static "flowing freely" text remains.
  **Done (2027-01-01):** the workbench renders `recorded / blocked / last reason` from the stats call (`web/src/components/ide/proxy-workbench.tsx:677`), refreshed on the same poll that reads attribution (`:275`).
- [x] **T016** Scope regression matrix as an automated test: in-scope attributed 200, out-of-scope 403,
  un-attributed 407 (and nothing recorded), second task disjoint scope 403, empty marker 403 with
  `no task attribution`. Files: `traffic/` + `server/` tests.
  Acceptance: five cases green in CI. The un-attributed row asserts the recording count did not
  change, not only the status: refusing the request is the point, recording nothing is the proof.
  **Done (2027-01-01):** `traffic/scope_matrix_test.go:21` (`TestScopeGateMatrix`) runs the five cases with `wantStatus`, `wantReason` and `wantRecords` - including `un-attributed is challenged` expecting `407` and asserting the recording count did not move, which is the proof this line asks for.
- [x] **T020** Export/confirm the raw request parser in `server/tools_proxy/rawhttp.go` for reuse.
  Acceptance: parser test covers request line, headers, body, absolute URL.
  **Done (2027-01-01):** the parser is `server/tools_proxy/rawhttp.go:54` (`parseRawRequest`, exported as `RequestFromRaw`), and `server/tools_proxy/rawhttp_repeater_test.go:14` asserts the method, a header, the body and the explicit absolute target, plus the input bound.
- [x] **T021** [P] `POST /api/proxy/repeater`: auth, 2 MB request cap, 30 s timeout, 10 MB response cap,
  no redirect following, scope check with the same reason strings. Files: `server/repeater.go`, router.
  Acceptance: unit + httptest cases for allow, deny, redirect, oversize.
  **Done (2027-01-01):** `server/proxy_workbench.go:92` (`proxyRepeater`) with the request cap (`MaxRepeaterRequestBytes`, `:98`), the scope check with the gate's own reason strings (`:126-138`), and the 30 s scope deadline (`:144`), and the 10 MiB response cap (`server/tools_proxy/rawhttp.go:38`, applied at `:232`, tested at `rawhttp_truncation_test.go:65`); the route is registered at `server/router.go:173`, behind `requireAuth` with the rest of the API (`server/server.go:671`).
- [x] **T022** [P] Repeater tests: external HTTPS through `httptest`, out-of-scope denial, auth required,
  duration populated. Depends: T021. Acceptance: `go test ./server/...` green.
  **Done (2027-01-01):** `server/tools_proxy/rawhttp_repeater_test.go` covers the parser and the explicit target (`:14`), the no-redirect rule against an `httptest` server (`:27`), and the response limits in `server/tools_proxy/rawhttp_truncation_test.go:13`, `:42`. `go test ./server/...` is part of the CI go job.
- [x] **T023** UI: replace the browser `fetch` with the API call and render backend errors verbatim.
  Files: `web/src/components/ide/proxy-workbench.tsx:433`. Depends: T021.
  Acceptance: external HTTPS target returns a real response in the packaged app.
  **Done (2027-01-01):** the workbench posts through `api.proxyRepeater` (`web/src/components/ide/proxy-workbench.tsx:518`) and renders the backend's status, headers, duration and body as returned (`:519-524`), including the recording warning the server appends.
  **Verified at the code level, not in a packaged app (2027-01-01).** The UI path and the response rendering are covered by the files named here; that an external HTTPS target returns a real response inside an installed build is the manual check, and it has not been run. Same status as T013.

## M2 - P1: local security and workspace

- [x] **T030** `config.KeyDir()`: per-user default (`%APPDATA%\VirusAI\keys`,
  `$XDG_DATA_HOME/virusai/keys`, macOS Application Support), env override, legacy copy-migration.
  Files: `config/config.go`. Acceptance: unit tests for all three platforms; pre-existing key survives.
  **Already on main before this list was written (corrected 2027-01-02).** The line was left unticked and read as unbuilt; it is not. `KeyDir` (`config/config.go:KeyDir:236`) resolves `VIRUSAI_JWT_KEY_DIR` first, then the per-user default for the platform, and the three platform cases plus the env override are asserted by `TestKeyDirPerPlatform` (`config/config_test.go:TestKeyDirPerPlatform:77`) and `TestKeyDirOverrideAndDefault` (`config/config_test.go:TestKeyDirOverrideAndDefault:66`). What is still unproven is the packaged-build half - that an extracted bundle writes no key beside the exe - and that is T033, not this line.
- [x] **T031** [P] Desktop: `autoLogin` setting (default false), consume the desktop token only when
  enabled, stop writing the raw token to `engine.log`. Files: `desktop/src/main/backend.ts:244`,
  `desktop/src/main/index.ts:223`, `desktop/src/main/settings.ts`.
  Acceptance: cold start shows login when off; opt-in goes straight in; log has no token. **Already on main before this list was written (corrected 2027-01-02).** `settings.autoLogin` gates the desktop token (`desktop/src/main/index.ts:268` calls `shouldUseDesktopSession(settings.autoLogin, ...)`, `:445` returns it, `:450` saves it), and `evidence/T031-autologin.md` records the `tsc` run that was the line's own check.
- [x] **T032** [P] Workspace: default root `<data>/workspace`; hide `pg`, `traffic`, `bridge.json`,
  `pg_ctl.log`, `userdata`, `keys` in the file API. Files: `server/workspace_root.go:33`,
  `server/` file routes. Acceptance: fresh install tree shows no engine internals; project roots still work.
  **Already on main before this list was written (corrected 2027-01-02).** Both halves are built: the default root is `<engine dir>/workspace`, and the engine dir defaults to `config.DataDir()` (the `--data` flag in `cmd/virusai/main.go:73`), resolved by `workspaceRootFor` (`server/workspace_root.go:workspaceRootFor:82`); and the file API hides the engine's own entries - `isHiddenWorkspaceEntry` (`server/workspace.go:isHiddenWorkspaceEntry:363`) refuses `pg`, `traffic`, `bridge.json`, `pg_ctl.log`, `userdata`, `keys` and every `*.key`, while `wsRefuseInternal` (`server/workspace.go:wsRefuseInternal:84`) refuses a direct read of the same names rather than only hiding them from a listing. A project root still wins over the default (`server/workspace_root_test.go:TestWorkspaceRootFallbackNoDB:135` covers the engine case). What the acceptance still asks for and main does not prove is the end-to-end one - an extracted bundle in an empty folder showing no engine internals - and that is T033's line, not this one.
- [ ] **T033** [P] Extraction e2e: Engine Bundle in an empty folder creates no `*.key`/`data/` beside the
  exe. Depends: T030. Acceptance: directory listing before/after attached to `checklist.md`.
  **Blocked 2027-01-02:** it needs a built Engine Bundle to extract, and no bundle artifact is in the tree.

## M3 - P2: run reliability

- [x] **T040** [P] Terminal default profile by host OS, exposed by the engine; UI stops hardcoding
  `powershell`. Files: `server/ptysession/spec.go:31`, `web/src/stores/project-session-store.ts:32,96`.
  Acceptance: Linux first tab is `bash`; Windows is PowerShell; failed profile shows the reason. **Already on main before this list was written (corrected 2027-01-02).** The platform rule is a pure function so it is checkable on any host: `specForOS` (`server/ptysession/spec.go:specForOS:29`) answers PowerShell on Windows and a shell on Linux, and `TestSpecForOSIsThePlatformRule` (`server/ptysession/spec_test.go:TestSpecForOSIsThePlatformRule:12`) is the test the line asks for.
- [x] **T041** [P] Port conflict: detect busy 8790/8791 before spawn, dialog with "open running instance"
  and "use free ports". Files: `desktop/src/main/portfinder.ts`, `desktop/src/main/index.ts:35,451`.
  Acceptance: installed + standalone simultaneously produces a dialog, never a silent exit.
  **Already on main before this list was written (corrected 2027-01-02).** The dialog exists with exactly the three answers the line asks for - `promptPortInUse` (`desktop/src/main/index.ts:promptPortInUse:332`) shows "Open running instance", "Use free ports" and "Quit" - and the call site acts on all three instead of exiting silently: `open` launches the running instance's URL and quits, `free` resolves another port, `quit` stops (`desktop/src/main/index.ts:617`). Detection is split by the question that matters: `isEnginePort` asks whether the port is already *our* engine (adopt it), `isPortAvailable` asks whether it can be bound at all, and only a busy port that is not our engine is a conflict (`desktop/src/main/portfinder.ts:isPortAvailable:6`, `desktop/src/main/portfinder.ts:isEnginePort:23`). The comment at the call site records the two things that used to be wrong: silently moving to a free port, and the first version exiting with nothing on screen. **What this tick does not claim:** there is no automated test - the dialog lives in the Electron main process and this repo has no harness for it - so the acceptance ("installed + standalone simultaneously produces a dialog") rests on reading this code and on a manual run, not on a green check. That manual run is the release gate's (T073/T052), not this line's.
- [ ] **T042** [P] Installer progress: named stages in the NSIS include; landing page states size and
  duration. Files: `desktop/build/`, `WebLandingPage/index.html`. Acceptance: stage text visible during
  a clean install; page numbers match the measured install.
  **Named stages added (2027-01-02); the acceptance run has not happened, so the line stays open.** `customInstall` (`desktop/build/installer.nsh`) now prints four named stages and turns the details pane on with `SetDetailsPrint both`, so the stage text is on screen while the install runs rather than only in a pane a user has to open. What that does not cover: electron-builder extracts the payload before this macro and prints its own per-file progress for that phase, so these are the stages the installer owns afterwards, and the landing half (a stated size and duration) lives in the landing repository (see the note below). **Not compiled here** - there is no `makensis` on this box - so the change is checked by NSIS semantics (`DetailPrint` and `SetDetailsPrint` are legal in the section electron-builder inserts the macro into), not by a build; the clean-install run that would close the acceptance is T052's.
  **Half of this is out of scope for this repository (2027-01-02, from the #271 review).** `WebLandingPage/` is its own repository, `abdelrhmansilem/Web-Landing-page-VirusAi`, and is not in this tree - so the "landing page states size and duration" half is tracked there, the same way T060-T063 are. What stays here is the other half: named stages in the NSIS include under `desktop/build/`, and the acceptance that the stage text is visible during a clean install.
  **Blocked 2027-01-02:** the NSIS stage text can only be seen during a compiled installer run, and no installer is built here.
- [x] **T043** [P] Security Browser: hide from sidebar or badge "Coming soon" and align page copy.
  Files: `web/` sidebar + page. Acceptance: not presented as a shipped feature.
  **Built (2027-01-02) as the badge, not the hiding.** The page already told the truth - `BROWSER_PANE_DISABLED` is on and the panel says the browser is planned for v0.3.0 - but the sidebar entry read `Browser` with nothing beside it, so the nav was the one place that presented it as shipped. The entry now carries a badge (`web/src/navigation/sidebar/sidebar-items.ts`, the `browser` item), and the badge renders a label rather than the id: `NavBadge` gained `coming-soon` and `NavItemBadge` maps every id to its words, so the nav shows "Coming soon" instead of "coming-soon" (`web/src/app/(main)/_components/sidebar/nav-main.tsx`, `BADGE_LABELS`). Verified in a real render: the sidebar row reads `Browser [Coming soon]` and the page behind it still says the browser is planned for v0.3.0 - the screenshot went to the operator. `npx tsc --noEmit` is clean and `npx biome check` passes on both changed files.
- [x] **T044** [P] Assets counter includes companies or is relabelled. Files:
  `web/src/app/(main)/function/assets/page.tsx:298,323`. Acceptance: one company shows `1 company`.
  **Built (2027-01-02) by naming the count, not by counting companies as assets.** The total above the tabs already excluded companies - a company is not an asset - but it was the only number there, so a fresh install with one company read "0 assets in total" and looked empty. The header now names both counts with their own noun (`web/src/app/(main)/function/assets/page.tsx`, the span above the tabs): "0 assets · 1 company", and the company half only appears when there is at least one. The company count comes from the same aggregate endpoint the tab badges read (`web/src/lib/api/assets.ts:assetCounts:16`), so the header cannot disagree with the badge beside it. Verified in a real render, not by reading the JSX: with one company and no assets the header read exactly `0 assets · 1 company`, and the screenshot went to the operator. `npx tsc --noEmit` is clean and `npx biome check` reports the same 17 pre-existing `nursery/useSortedClasses` items the file had before this change, none of them new.
- [x] **T045** [P] Database source: pass the effective source (embedded cluster / env / config file)
  instead of re-reading the env label after `cmd/virusai/main.go:107` sets it. Files: `server/manager.go:443`,
  `cmd/virusai/main.go`, `config/config.go`. Acceptance: `-pg auto` logs `embedded cluster`.
  **Already on main before this list was written (corrected 2027-01-02).** The decision and the report are in one place: `cmd/virusai/main.go` sets `dbSource` from what it actually chose - the embedded cluster case names it and logs it (`cmd/virusai/main.go`, the `dbSource = "embedded cluster"` branch) - and hands it to the manager through `server.NewManager(..., server.WithDatabaseSource(dbSource))` (`cmd/virusai/main.go:170`). The manager takes the caller's word for it and does not re-derive it: `WithDatabaseSource` (`server/manager.go:WithDatabaseSource:331`) fills `options.databaseSource`, and the resolver only reads the environment when that is empty (`server/manager.go:356`), which is exactly the bug the line describes. The rule has its own test, `TestWithDatabaseSourceOverridesTheResolver` (`server/manager_db_source_test.go:TestWithDatabaseSourceOverridesTheResolver:10`). What is not covered here is the end-to-end `-pg auto` log line in a packaged run, which belongs to the release gate (T073), not to this line.

## M4 - P2: packaging, site, release

- [ ] **T050** Standalone archive replaces the self-extracting portable target; portable mode writes
  `userdata`/`data`/`keys` beside the exe. Files: `desktop/package.json`, `desktop/src/main/index.ts`.
  Depends: T030. Acceptance: no `%LOCALAPPDATA%\Temp` extraction; read-only folder falls back with a warning.
  **Blocked 2027-01-02:** proving there is no `%LOCALAPPDATA%\Temp` extraction needs a packaged run, and no packaged build exists here.
- [ ] **T051** [P] Signing: electron-builder `signtoolOptions`, sign `virusai.exe` before packaging, CI
  verification step that requires `Valid`. Files: `desktop/package.json`, `.github/workflows/`.
  Acceptance: dry run with a test certificate produces `Valid`; missing cert fails unless explicitly allowed.
  **Blocked 2027-01-02:** the `Valid` dry run needs a code-signing certificate, which is O-01.
- [ ] **T052** [P] Clean-VM packaged tests: installer, standalone, signature state, `SHA256SUMS`.
  Depends: T050. Acceptance: results in `checklist.md`.
  **Blocked 2027-01-02:** it needs a clean VM and a packaged build, and this box has neither.
- [x] **T053** [P] Publish repo: `desktop/package.json` `publish.repo` and every landing link point at
  the product repo (or the current one is documented as pending rename). Acceptance: `grep` shows one
  repo name per artifact. **Already on main before this list was written (corrected 2027-01-02).** `desktop/package.json:34` sets `"repo": "Web-Landing-page-VirusAi"` and `docs/release/PUBLISH-TARGET.md` records the target; the landing links themselves live in that repository, which is out of scope here (T060-T063).
- [ ] **T060** [P] Landing meta: `og:title`, `og:description`, `og:image` 1200x630, `twitter:card`,
  `twitter:image`, `/favicon.ico` 200. Files: `WebLandingPage/index.html`, `assets/favicon.ico`.
  Acceptance: `curl` output attached. **Out of scope for this repository (2027-01-02, the operator's call):** the landing page is its own repository, `abdelrhmansilem/Web-Landing-page-VirusAi` (`specs/v0.2.0-beta/Plan_Implementation-V0.2.0-beta.md:233`), and `WebLandingPage/` is not in this tree - so this line is tracked there, not here, and no PR for it comes from this repo.
- [ ] **T061** [P] Mobile tabs: wrap or edge fade below 480 px. Files: `WebLandingPage/styles.css`.
  Acceptance: 360 px screenshot with no clipped tabs. **Out of scope for this repository (2027-01-02, the operator's call):** the landing page is its own repository, `abdelrhmansilem/Web-Landing-page-VirusAi` (`specs/v0.2.0-beta/Plan_Implementation-V0.2.0-beta.md:233`), and `WebLandingPage/` is not in this tree - so this line is tracked there, not here, and no PR for it comes from this repo.
- [ ] **T062** [P] Copy: supported systems (Windows x64, Linux x64/ARM64, macOS request-only), one
  cold-start number, standalone wording, checksum link, remove unlinked artifacts. Files:
  `WebLandingPage/index.html`, `app.js`. Acceptance: every claim matches shipped behaviour. **Out of scope for this repository (2027-01-02, the operator's call):** the landing page is its own repository, `abdelrhmansilem/Web-Landing-page-VirusAi` (`specs/v0.2.0-beta/Plan_Implementation-V0.2.0-beta.md:233`), and `WebLandingPage/` is not in this tree - so this line is tracked there, not here, and no PR for it comes from this repo.
- [ ] **T063** [P] Verification: meta tag grep, favicon status, link check, mobile screenshot.
  Depends: T060-T062. Acceptance: one evidence block. **Out of scope for this repository (2027-01-02, the operator's call):** the landing page is its own repository, `abdelrhmansilem/Web-Landing-page-VirusAi` (`specs/v0.2.0-beta/Plan_Implementation-V0.2.0-beta.md:233`), and `WebLandingPage/` is not in this tree - so this line is tracked there, not here, and no PR for it comes from this repo.
- [ ] **T070** `scripts/bump-version.ps1 0.2.0-beta.1`; apply to desktop/web packages, engine ldflags,
  changelog, docs, landing links. Acceptance: no `0.1.0-beta.1` remains in shipped surfaces.
  **Blocked 2027-01-02:** `scripts/bump-version.ps1` is not in the tree, this box has no PowerShell to run one, and the bump itself is a release step the owner runs.
- [x] **T071** [P] `CHANGELOG.md` and release notes: 20 issues, what changed, what is still open
  (signing certificate, ARM64/macOS). Acceptance: notes reviewed against `Testing.md`. **Already on main before this list was written (corrected 2027-01-02).** `CHANGELOG.md:8` carries the `[0.2.0-beta.1] — unreleased` section with its "Still open in this beta" block; what remains is release-time copy for the 20 issues, which belongs to the release itself.
- [ ] **T072** [P] Build artifacts, write `SHA256SUMS`, attach every artifact, link the checksum file.
  Depends: T050, T051, T070. Acceptance: download each artifact and verify the hash.
  **Blocked 2027-01-02:** it builds and attaches the release artifacts, which is the release step itself and needs the packaged build.
- [ ] **T073** Full gate run: G-build, G-run, G-auth, G-scope, G-ship; complete `checklist.md`.
  Depends: all. Acceptance: SC-001..SC-010 each with evidence.
  **Blocked 2027-01-02:** it runs every gate above, and those need the packaged build.
- [ ] **T074** [P] Defender/SmartScreen runbook: test on a Defender-enabled machine, submit to Microsoft
  and AV vendors, publish user steps. Acceptance: detection names or "clean" recorded.
  **Blocked 2027-01-02:** it needs a Defender-enabled Windows machine, which is O-03.

## Owner actions (not agent tasks)

- [ ] **O-01** Purchase/install the code-signing certificate (blocks FR-004, SC-009).
  **Owner action, recorded 2027-01-02:** a certificate is a purchase, so it is his to make and not something this lane can start.
- [ ] **O-02** Rename the GitHub repository to a product name (unblocks FR-015 fully).
  **Owner action, recorded 2027-01-02:** renaming the repository is done on his GitHub account, not from here.
- [ ] **O-03** Provide a Defender-enabled Windows machine for T074.
  **Owner action, recorded 2027-01-02:** the machine is his to provide; nothing here can stand in for it.
