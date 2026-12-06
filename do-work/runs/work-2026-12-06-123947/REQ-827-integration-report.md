REQ-827 finalized on main as 0.335.60. No push.

- Implementation merge `f48ee3011ec5cb9277e951b7797c600f0de7e59a`
- Finalization commit `2184784a9de22b3b6970215627639466867fa68c`
- Archive `do-work/archive/REQ-827-replace-entire-multiline-summary.md`

The real CLI returned `new`. Ruby YAML readback confirmed the exact value and neighboring fields for LF literal, CRLF literal with BOM, and LF folded fixtures. Exact-byte checks covered adjacent comments and the body. The Go regression uses exact-byte assertions and passed on 1.24.0 and 1.27.4, including a CLI test run without interpreters on PATH.

The maintainer gate passed in 149s. CLI integrations (87s), staged skills (37s), updater (71s), and installer (30s) all executed and passed. Post-finalization contract regressions passed.

Independent review approved at 98%. One report-only finding records that replacing the entire block removes an inline comment on the edited field's own header. Five timing events were archived. The cleanup helper could not resolve the operative name, so the clean merged worktree and branch were removed with Git. The REQ-828 handback and progress log and this report remain untracked.
