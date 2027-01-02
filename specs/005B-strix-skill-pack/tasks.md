# Tasks: Strix Skill Pack

**Input**: `spec.md`, `plan.md` | **Created**: 2026-11-22 | **Status**: implemented
**Status corrected 2027-01-02:** this line said "ready, not started". All 18 lines below are ticked and `verify/` holds the gate documents.

## Phase 1: Inventory and rules

- [x] T001 Inventory the source tree and write `docs/strix-skill-inventory.md` with category, name, frontmatter validity and size.
- [x] T002 Record the actual skill count and reconcile it with the earlier estimate of 78.
- [x] T003 Write `docs/strix-skill-conversion.md` with one rule per sandbox-only token (Caido, agent-browser, nmap, sqlmap, nuclei, ffuf, katana, subfinder, naabu, httpx, opengrep, python), plus the tokens the same files use that the list missed: `exec_command`, `trivy`, `interactsh-client`, `hurl`, `ripgrep`.
- [x] T004 Mark categories scan_modes, coordination and analysis as reference-only.

## Phase 2: Importer

- [x] T005 Add `scripts/import-strix-skills.go` with `--pack strix` and `--source <path>`. The file is a thin wrapper: the importer lives in `cmd/skillimport/strixpack.go`, next to 005A's manifest writer, secret scanner and validators.
- [x] T006 Convert frontmatter to 005A fields: pack, source, source_ref, license, sha256, imported_at, tags, roles, requires.
- [x] T007 Apply conversion rules to bodies; keep technical content unchanged.
- [x] T008 Validate size caps and frontmatter; refuse bad skills with named reasons.
- [x] T009 Run secret-pattern scan; store path and count only.
- [x] T010 Write manifest entries idempotently; assert zero writes on second run by mtime. Measured on mtime, not on bytes: the first version compared content and passed while the file was rewritten on every import (a bumping `imported_at`), and two runs inside the same second share an mtime, so the test waits past that granularity.
- [x] T011 Add Apache-2.0 notice and change statement to `skills/strix/NOTICE` and the root NOTICE.
- [x] T012 Tests `TestImportIdempotent`, `TestFrontmatterConversion`, `TestToolRewrite`, `TestSecretScan`, `TestSizeCap`.

## Phase 3: Runtime and UI

- [x] T013 Add `agent/load_skill.go` with role binding and degraded-state checks. The degraded-state gate is `agent/load_skill.go`; role binding landed in T014, because the manifest's `roles` field is a mixed domain/agent vocabulary and enforcing it against that data would have hidden 26 web skills from a worker.
- [x] T014 Enforce 1-3 preferred and 5 maximum skills at spawn through 018 FR-003. The 5 cap already existed (`agent.MaxAgentSkills`); the role fit is `server/skill_roles.go` at the `create_agent` call site. "1-3 preferred" stays a preference in the tool description, not a refusal.
- [x] T015 Add a prompt-size test for every role with the full pack installed.
- [x] T016 Extend the Skills page with a pack filter and requirement status. The file is `web/src/app/(main)/system/skills/page.tsx`, not `web/src/pages/Skills.tsx`, and the backend needed the change first: the listing only walked top-level directories, so the pack was invisible and a filter over it would have been decoration.
- [x] T017 Write `verify/G-build.md`, `G-run.md`, `G-auth.md`, `G-evidence.md`, `G-ship.md`.
- [x] T018 Run the critic gate on the provenance and prompt-budget claims.
