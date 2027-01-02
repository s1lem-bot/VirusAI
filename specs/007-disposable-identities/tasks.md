# Tasks: Phase 007 — Disposable Identities Engine

**Feature Branch**: `007-disposable-identities`
**Status**: implemented
**Status corrected 2027-01-02:** this line said "Ready for Implementation". All 13 lines below are ticked, and this spec has no `verify/` directory, so the ticks are the list's own record and no gate document stands behind them. What 007 lacks to be called done is a gate record, not ticked lines.
**Target Engine**: Native Go (`virusai.exe`)
**Specs**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)
**Constraint**: Keep slices small and atomic for high-speed / flash models. Each task MUST pass its own tests before moving to the next.

---

## Task Breakdown

### Slice 1: Data Model & Storage Layer (db/)
- [x] **T001**: Create migration `db/migrations/0006_identities.sql`.
  - Tables: `identities`, `identity_messages`, `identity_providers`, `identity_evidence_bindings`.
  - Triggers & unique indices as defined in `plan.md`.
- [x] **T002**: Register sealed secret columns in `db/secrets.go`:
  - `colIdentitySession`, `colIdentityKey`, `colIdentitySubject`, `colIdentityText`, `colIdentityHTML`, `colIdentityOTP`, `colIdentityRawHead`.
- [x] **T003**: Implement `db/identities.go` & `db/identities_test.go`:
  - CRUD for identities (`CreateIdentity`, `GetIdentity`, `ListTaskIdentities`, `ReleaseIdentity`).
  - Message ingestion, deduplication via `provider_msg_id` & `body_sha256`, and delivery cursor updating.
  - Evidence binding CRUD (`BindFindingMessage`, `ListFindingEvidence`).
  - **Verification**: `go test -v ./db -run TestIdentities` exits 0.

---

### Slice 2: Direct Egress & Host-Guarded Transport (identities/)
- [x] **T004**: Create `identities/provider.go`:
  - Define `Provider` interface (`Name`, `Privacy`, `Create`, `Check`, `Fetch`).
  - Define `Privacy` enum (`PrivacyPrivate`, `PrivacyPublic`).
  - Define canonical errors (`ErrProviderDown`, `ErrRateLimited`, `ErrIdentityExpired`).
  - Define strict host allowlist: `api.guerrillamail.com`, `api.maildrop.cc`.
- [x] **T005**: Create `identities/client.go` & `identities/client_test.go`:
  - Implement `directTransport()` with `Proxy: nil` (explicitly bypassing `8791` and environment proxy variables).
  - Implement `DialContext` guard that checks destination host against allowlist before dialling.
  - Implement redirect checker: refuse redirects to out-of-allowlist hosts.
  - **Verification**: `go test -v ./identities -run TestDirectTransport` exits 0.

---

### Slice 3: Provider Implementations (identities/)
- [x] **T006**: Implement `identities/guerrilla.go`:
  - Adapter for `api.guerrillamail.com/ajax.php`.
  - Handle session initialization (`get_email_address`), custom alias setting (`set_email_user`), inbox check (`check_email`), and full fetch (`fetch_email`).
- [x] **T007**: Implement `identities/maildrop.go`:
  - Adapter for `api.maildrop.cc/graphql`.
  - Query inbox list and fetch message content (HTML + text).
- [x] **T008**: Implement HTML-to-text renderer in `identities/html.go` using existing `golang.org/x/net/html`.
  - **Verification**: `go test -v ./identities -run TestProviders` exits 0.

---

### Slice 4: Extraction & Candidate Scoring Engine (identities/)
- [x] **T009**: Implement `identities/extract.go` & `identities/extract_test.go`:
  - Candidate OTP extractor: regex `(?<!\d)(\d{4,8})(?!\d)`.
  - Candidate scoring algorithm: +30 points for proximity to verification keywords (`code`, `verification`, `one-time`, `pin`), +20 points for single token per sentence, -40 points for year-like numbers (19xx, 20xx).
  - Link extraction and ranking: prioritize URLs matching `verify`, `confirm`, `token`, `reset`, `activate`.
  - Confidence assignment: `high` (>60 score), `medium` (30-60), `low` (<30), `none`.
  - **Verification**: `go test -v ./identities -run TestExtraction` exits 0 with full test matrix.

---

### Slice 5: Bounded Poller & Delivery Cursor (identities/)
- [x] **T010**: Implement `identities/poller.go` & `identities/poller_test.go`:
  - Bounded wait loop over `egress.Governor` with configurable timeout and attempt limit.
  - Atomic cursor claim: `delivered_at = now()`, `delivered_to = <caller>` ensuring each message/code is consumed once per wait.
  - **Verification**: `go test -v ./identities -run TestPoller` exits 0.

---

### Slice 6: Server REST API (server/)
- [x] **T011**: Implement `server/identities.go` & `server/identities_test.go`:
  - `POST /api/tasks/{id}/identities`: mint new identity.
  - `GET /api/tasks/{id}/identities`: list identities for active task.
  - `GET /api/identities/{id}/messages`: list messages with extracted OTPs/links.
  - `POST /api/identities/{id}/wait`: long-poll wait endpoint.
  - `DELETE /api/identities/{id}`: release/expire identity.
  - `POST /api/findings/{id}/evidence/identity`: bind message to finding.
  - Register endpoints in `server/server.go`.
  - **Verification**: `go test -v ./server -run TestIdentitiesAPI` exits 0.

---

### Slice 7: Agent Tools Integration (agent/)
- [x] **T012**: Implement `agent/tools_identity.go` & `agent/tools_identity_test.go`:
  - Implement 7 Core Tools: `identity_create`, `identity_wait`, `identity_messages`, `identity_detail`, `identity_release`, `identity_bind_finding`, `identity_providers`.
  - Register tools in `agent/tools.go` and add to `noTargetTools` in `intercept/target_extract.go` so parameters are never dialed as attack targets.
  - **Verification**: `go test -v ./agent -run TestIdentityTools` exits 0.
- [x] **T013**: Full engine compilation & regression test:
  - Run `go build -tags embedui ./cmd/virusai` and verify binary compiles clean without warnings.
