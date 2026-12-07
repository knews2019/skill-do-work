# REQ-851 integration report

REQ-851 released locally as **0.342.0**. Canonical finalization reached `cleanup_complete` with empty blocked paths and reason codes. Both requests and the original UR-234 input are archived together. Queue advance commits one claim per pass and retains saved-member and continuous replay. [Archived REQ-851](../../archive/UR-234/REQ-851-delete-fan-out-limits-from-do-work-cli.md) · [Archived UR-234](../../archive/UR-234/input.md)

| Revision | Commit |
| --- | --- |
| First pre-merge | `14ba9a9b5218000897194536f053f2484a8ef485` |
| Tests-only RED | `64e6706a5752c08843b2058171dd38be1b4b4264` |
| Builder GREEN and reviewed tip | `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662` |
| No-ff merge and tested implementation | `a9b3bfec77ae46b00a4a26f4451796a9b16d610e` |
| Canonical release and archive commit | `dddfcc14911ff42db3e59ec96d6b073270286ae5` |
| Archive link correction and post-finalization test tip | `0adeefffc585711ead494dbea9d55ecd53a5d747` |

Qualification and scope comparison passed after correcting the working REQ's scope heading to the format the verifier parses. The 12-path merge patch matches the reviewed builder patch byte for byte. Stable patch ID `e63a8e7198521c84dbe647c8eeedb53b2c92ac0c`. Gemini approved at 97% with five report-only findings and no follow-ups. The integrator traced archive duplicates to `DEPENDENCY-AMBIGUOUS` exclusions and corrected the durable decision and lesson. The reviewed implementation and original builder hand-back were preserved. [Independent review](REQ-851-review.md) · [Builder hand-back](REQ-851-handback.md)

The first pinned maintainer gate exited 1 in 5s because its external duration log was missing its header. The isolated duration helper initialized and verified the log. The identical full gate passed in 120s at the merge with staff-group physical TMPDIR, 447 board tests and 1,170 CLI tests. Canonical `advance` consumed the exact green revision and argv. The focused GREEN probe passed in 3s, with both named tests and three flag-rejection subtests passing. Four timing events were folded into the archive, including the failed first gate. [Focused probe](REQ-851-probe.sh) · [Verification logs](/private/tmp/do-work-coordinated-20261207/integrate-REQ-851)

| Selected lane | Result at the merge |
| --- | --- |
| `do-work-cli-integrations` | Executed, exit 0, 88s |
| `staged-skills` | Executed, exit 0, 44s |
| `updater` | Executed, exit 0, 84s |
| `installer` | Executed, exit 0, 47s |

All five release payloads matched their intended bytes. Post-finalization contracts passed after the documentation commit that repaired the archive's links to the independent review and original input. The implementation and link correction diffs pass `git diff --check`. The canonical release commit leaves one extra blank line at the end of `do-work/CHECKPOINT.md`.

Removed the clean merged builder checkout and branch without force. Both detached gate checkouts remain registered. The original hand-back remains at its run path. Raw estimate and preflight JSON are in integration scratch.

Remaining ROOT dirt:

```text
 M do-work/working/baseline.json
?? do-work/runs/work-2026-12-07-coordinated/REQ-851-handback.md
?? do-work/runs/work-2026-12-07-coordinated/REQ-851-integration-report.md
```

Coordinator continuation:

```sh
do-work-cli --format json advance --continuous --run-member REQ-842 --run-member REQ-849 --run-member REQ-850 --run-member REQ-851
```
