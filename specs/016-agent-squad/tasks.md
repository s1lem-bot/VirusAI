# Tasks - phase 016: agent squad

---

owner: chief

created: 2026-11-19

status: implemented
status_note: "2027-01-02: this field said pending while all 7 task lines were ticked. verify/G-ship.md reads: GREEN at tool/DB layer; live engine run out of this gate."
---

One line per task. Fields: owner | input files | exact output path | done-criteria | out-of-bounds.

Order is execution order. T-01 starts after 014 T-06 and 015 T-01 land.

- [x] T-01 builder | in: `db/migrations/0007_*`, `agent/toolcatalog.go`, `agent/promptcatalog.go`, `db/schema.sql` | out: `db/migrations/0009_agent_squad.sql`, `db/roles.go`, `db/roles_test.go` | done: roles table with capabilities and tool families; ten seeds; run manifest built from the role; legacy task without a role is marked `role_missing` and behaves as today | OOB: no prompt text moved into Go, no deletion of existing agent keys |

- [x] T-02 builder (security-sensitive) | in: `server/orchestration.go`, `server/spawn` path, T-01 output | out: `delegate` tool, `server/delegate_test.go` | done: role validation, scope-subset validation, depth and width caps; structured result built from rows; widening delegation refused | OOB: no scope widening path, no free-text result parsing |

- [x] T-03 builder (security-sensitive) | in: `db/schema.sql` findings, `server/findings*.go`, `agent/tools_insert.go:664` | out: migration for `finding_events` and `finding_reviews`, `db/finding_state.go`, `db/finding_state_test.go` | done: 6x6 transition matrix enumerated; every transition goes through one function; direct column writes removed; legacy migration assigns states with logged counts | OOB: no SQL back door outside the function, no finding deletion |

- [x] T-04 builder | in: T-03 output, role capabilities | out: `critique_finding`, `validate_finding`, `attach_evidence`, report guard, tests | done: critique needs a kill condition; validation needs a replay artifact and two gates; a role without `validate` is refused; `update_finding_report` refuses a non-validated finding | OOB: no bypass flag, no admin override tool |

- [x] T-05 builder | in: T-01 seeds, planner output | out: `coverage` table use, `record_coverage`, planner seeding, manager view query, `server/coverage_test.go` | done: every in-scope asset has a row per planned class; blocked rows carry a reason; sums equal assets times classes | OOB: no automatic pass for untested rows |

- [x] T-06 builder | in: T-02..T-05 | out: `specs/016-agent-squad/verify/*.md` | done: one note per gate with command and output; includes the self-validation refusal and the manifest absence proof | OOB: no claim without captured output |

- [x] T-07 chief + qa | in: verify notes, spec, plan | out: `specs/016-agent-squad/QA.md` | done: every FR and SC evidenced or gap-listed; the end-to-end local run passes on a clean data dir | OOB: no ship claim while a gate is red |
