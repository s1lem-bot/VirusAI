# Tasks: Agent Squad Runtime

**Input**: `spec.md`, `plan.md` | **Created**: 2026-11-22 | **Status**: implemented, G-ship blocked
**Status corrected 2027-01-02:** this line said "ready, not started". All 31 task lines are now ticked and `verify/` holds the six gate documents plus `G-critic.md`. `verify/G-ship.md` records `status: blocked`, and that is the accurate part of the old line: the runtime is built and gated at unit level, and nothing here claims a shipped run.

## Phase 1: Setup and data

- [x] T001 Create `db/migrations/0011_agent_graph.sql` with `agent_nodes`, `agent_messages`, `agent_graph_snapshots` and the two indexes. Numbering: `0010` is taken by `0010_agent_squad.sql` (016), so this file is 0011; the version prefix is the only deviation.
- [x] T002 Add `db/agent_graph.go` with `InsertNode`, `UpdateStatus`, `ListByTask`, `InsertMessage`, `PendingFor`, `MarkRead`, `SaveSnapshot`, `LoadSnapshot`.
- [x] T003 Add `agent/graph_test.go` test `TestGraphStoreRoundTrip` using `skipWithoutDSN(t)`. Landed as `db/agent_graph_test.go`: the store it exercises is in package `db`, and the package's own `testDSN(t)` is the local skip helper.
- [x] T004 Verify migration applies on an existing DB and a clean DB; record both in `verify/G-run.md`.

## Phase 2: Graph core (US1, US4)

- [x] T005 Define status constants and active/terminal sets in `agent/graph.go` (ported from `core/agents.py:25-38`, Apache notice in `NOTICE`).
- [x] T006 Implement `Coordinator.Spawn` with role lookup, skill cap 5, depth 3, duplicate-task check and subset scope check. Evidence: `TestSpawnHappyPath`, `TestSpawnSubsetScope`, `TestSpawnDepthLimit`, `TestDuplicateTask`, `TestSkillCap`, and the scope attack tests (`TestAttackScope*`).
- [x] T007 Implement `Coordinator.SetStatus`, `Graph`, `Reachability`, `TerminalNotice`. Evidence: `TestGraphView`, `TestCascadeStop` (Reachability), `TestTerminalNoticeWhenTaskEndsWithoutCompletion`.
- [x] T008 Implement `Coordinator.Send` and `ConsumePending` with priority ordering and terminal-target refusal. Evidence: `TestSendRefusals`, `TestConsumePendingDrainsInPriorityOrder`.
- [x] T009 Implement `WaitForMessage` with default 300 s, hard ceiling, single-wait-per-turn guard and idle timeout. Evidence: `TestSingleWait`, `TestWaitDelivered`, `TestSingleWaitHoldsUnderConcurrency`, `TestWaitTimesOutIntoWaitingWithOneStallNotice`, and the turn-scoped guard attacks (`TestAttackTwoBlockingWaitsInOneTurn`, `TestAttackWaitGuardNotTurnScoped`, `TestAttackTwoCoordinatorsSameNode`).
- [x] T010 Implement `Stop` with leaves-first descendant cascade and graceful cancel. Evidence: `TestCascadeStop`, `TestStopAgentCascadeAndSelfRefusal`.
- [x] T011 Implement `Snapshot` and `Restore` in `agent/graph_snapshot.go`; restore parked agents only. Evidence: `TestSnapshotRestore`.
- [x] T012 Unit tests: `TestSpawnSubsetScope`, `TestSpawnDepthLimit`, `TestDuplicateTask`, `TestSkillCap`, `TestSingleWait`, `TestCascadeStop`, `TestSnapshotRestore`.

## Phase 3: Tools (US1, US2, US3)

- [x] T013 Register `create_agent` in `agent/graph_tools.go` with role + scope params; return the structured child descriptor. Evidence: `TestCreateAgentReturnsChildDescriptor`, `TestRefusedSpawnIsAuditedWithReasonCode`.
- [x] T014 Register `send_message_to_agent` with the four params and `delivery_status` result codes from FR-006/FR-007. Evidence: `TestSendMessageToAgentDeliveryStatus`.
- [x] T015 Register `wait_for_agents` with a 300 s default and distinct `timed_out` / `duplicate_wait` results. Evidence: `TestWaitForAgentsResultCodes`, `TestSingleWait`.
- [x] T016 Register `view_agent_graph` with indented tree + status counts. Evidence: `TestViewAgentGraphOutput` (tree, ids, caller marker, counts).
- [x] T017 Register `agent_finish` with root refusal and the completion payload from FR-010. Evidence: `TestRootCannotAgentFinish`, `TestAgentFinishPostsCompletionToParent`.
- [x] T018 Register `stop_agent` with cascade and self-refusal. Evidence: `TestStopAgentCascadeAndSelfRefusal`, `TestCascadeStop`.
- [x] T019 Add tool seeds to `agent/toolcatalog.go`; bind manager-only tools to `manage` capability roles.
- [x] T020 Test `TestWorkerCannotSpawn`, `TestRootCannotAgentFinish`, `TestToolCallsAreAudited`.

## Phase 4: Runtime wiring (US2, US3, US4)

- [x] T021 Connect `Spawn` to the existing worker loop from `agent/worker.go`; inherit a bounded context summary. Evidence: `spawnSquadChildTask` creates the child task with the role pinned and the parent edge, `TestSquadSpawnChildTask`.
- [x] T022 Implement interrupt-on-message for a running turn using a per-agent channel; ensure the turn saves before yielding. Evidence: `BeginTurn`/`TurnInterrupt`, `TestMessageInterruptsRunningTurn`.
- [x] T023 Implement terminal notices for crash and unexpected exit. Evidence: `onSquadTerminal` + `TestTerminalNoticeWhenTaskEndsWithoutCompletion`.
- [x] T024 Extend `agent/budget.go` with `stop` / `pause` policy and `ResumeBudget`; park agents before the next LLM call. Evidence: `TestBudgetPolicyDefaultsToStop`, `TestResumeBudgetKeepsSpendAndClearsWrapup`, `TestBudgetPolicyFromEnv`, `TestPauseTaskForBudgetParksActiveNodes`.
- [x] T025 Implement idle auto-resume with a maximum of 3 attempts, then a stall notice to the parent. Evidence: bounded recheck loop in `WaitForMessage`, `TestWaitTimesOutIntoWaitingWithOneStallNotice`, `TestStallLatchResetsAfterDelivery`.
- [x] T026 Integration test with two real workers and a stub provider: spawn, query, wait, completion, stop.

## Phase 5: API, UI and gates

- [x] T027 Add `GET /api/tasks/{id}/agent-graph` in `server/graph_api.go` with auth and project-scope checks.
- [x] T028 Add `web/src/pages/AgentGraph.tsx`: read-only tree, status badges, counts, open-items count. Stop control is operator-only and audited.
- [x] T029 Add the route to the existing SPA router and a nav entry in the sidebar.
- [x] T030 Write `verify/G-build.md`, `G-run.md`, `G-auth.md`, `G-scope.md`, `G-evidence.md`, `G-ship.md`. All six exist; G-ship records BLOCKED with what is unproven (T-026, SC-005, T-031 sign-off) rather than claiming a ship.
- [x] T031 Run the critic gate on the scope-subset and single-wait claims; record the verdict before calling the phase done.
  **Recorded in `verify/G-critic.md`, and re-run on the head this ships on (2027-01-02, `main` at `9c1a377`).** Both claims PASS: the scope-subset claim against fourteen widening attempts in `TestScopeSubsetRefusesWideningAttempts` (`agent/graph_scope_critic_test.go:12`), and the one-blocking-wait-per-turn claim against five racers in `TestSingleWaitHoldsUnderConcurrency` (`agent/graph_singlewait_critic_test.go:12`). The four defects the pass raised are closed, and the eleven tests the sign-off table names as their proof pass on this head (five in `./db`, six in `./agent`). The re-run also corrected a paragraph that had gone stale: it described CIDR containment as a base-address check that refuses a host inside the parent network, which `valueInNet` (`agent/graph.go:723`) no longer does. **What the tick rests on:** the 2026-12-30 independent pass plus this re-run, not this re-run alone; the same lane re-running the reviewer's tests is evidence the packet still bites, not evidence of independence.
