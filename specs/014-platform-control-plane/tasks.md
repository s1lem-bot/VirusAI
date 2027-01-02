# Tasks - phase 014: platform control plane

---

owner: chief

created: 2026-11-19

status: implemented (see QA.md — G-ship packaged-desktop gate owned by 023)

---

One line per task. Fields: owner | input files | exact output path | done-criteria | out-of-bounds.

Order is execution order. T-01 is blocked until 015 T-02 is green. S3 is blocked until 002 closes the certificate bug.

- [x] T-01 builder | in: `agent/toolcatalog.go`, `server/assembly.go`, `server/orchestration.go:68`, `server/workspace_tools.go` | out: `server/tools_fs/` package, registration in assembly, `server/tools_fs_test.go` | done: list/read/grep/glob/write/edit resolve through `workspaceRootFor`; 8 escape payloads refused; Bash cwd equals the resolved root; sentinel visible from tool and shell | OOB: no new file root logic, no path handling outside `safeJoin` |

- [x] T-02 builder | in: `server/pty_api.go`, `web/src/components/ide/terminal-pane.tsx` message shapes | out: `server/ptysession/` manager, `term_*` tools, `server/term_tools_test.go`, pane compatibility test | done: open/run/read/resize/close work; cwd is the resolved root; a session is task-scoped; existing pane protocol unchanged | OOB: no terminal UI change, no shell allow-list logic |

- [x] T-03 builder | in: `intercept/target_gate.go`, `server/asset_intercept.go`, `server/traffic*.go`, existing replay path in the UI | out: `proxy_*` tools, `proxy_replay`, `proxy_send`, `server/proxy_tools_test.go` | done: pending/inspect/decide/rules map to existing handlers; replay with one override produces a new exchange with a one-field diff; out-of-scope host refused with zero rows written | OOB: no second gate implementation, no intercept schema change |

- [x] T-04 builder (security-sensitive) | in: engine startup in `cmd/virusai/main.go`, `server/router.go`, desktop `src/main/index.ts` | out: `/api/desktop-bridge` handler, `desktop/src/main/bridge.ts`, `server/bridge_test.go` | done: token file 0600 and deleted on shutdown; rejects missing token, wrong token, non-loopback peer, second socket; in-flight calls fail fast on disconnect | OOB: no token in logs or activity, no remote bind, no renderer access to the token |

- [x] T-05 builder | in: `desktop/src/main/browser.ts`, bridge from T-04 | out: `desktop/src/main/browser-bridge.ts`, CDP op layer, `browser_*` tools, contract test against a local page | done: navigate/click/type/key/scroll/wait/dom/text/console/network/screenshot/tabs; screenshot downscaled and capped; every navigation passes the gate | OOB: no new browser UI, no web-mode emulation |

- [x] T-06 builder | in: `agent/toolcatalog.go`, `db` tool binding table | out: binding seeds, `agent/toolcatalog_binding_test.go` | done: resolved tool manifest per agent matches the plan table; a denied family is absent from the runtime list, proven by the manifest | OOB: no prompt edits to compensate for a binding |

- [x] T-07 builder | in: all tool families | out: activity wrapper, `server/tool_audit_test.go` | done: every call writes one row; a failing write logs loudly and does not fail the tool; coverage test reports 100 percent over the scripted run | OOB: no change to the activity schema beyond additive fields |

- [x] T-08 builder | in: T-01..T-07 | out: `ide_open_file`, `ide_show_diff`, renderer event, test | done: path outside root refused; diff opens for an edited file | OOB: no editor behaviour change |

- [x] T-09 builder | in: everything above | out: `specs/014-platform-control-plane/verify/*.md` | done: one note per gate with the command and observed output; G-scope includes the zero-row capture proof | OOB: no claim without captured output |

- [ ] T-10 chief + qa | in: verify notes, `spec.md`, `plan.md` | out: `specs/014-platform-control-plane/QA.md` | done: every FR and SC has evidence or an explicit gap; P1 scenarios pass on a clean data dir and a packaged desktop | OOB: no ship claim while a gate is red |
  **Blocked 2027-01-02:** its second done-criterion is P1 scenarios on a packaged desktop, and no packaged Electron build exists here. Every gate it can be checked against was re-run green on `9c1a377` (build, targeted suites, both PG assertions, desktop `tsc --noEmit`), so the only open half is the packaged run.
