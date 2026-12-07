# Installed archive consumer walkthrough

The installed workflow repaired the supported history, preserved unresolved records and linked evidence, and retired only the reviewed files. This is a synthetic consumer exercise for REQ-836, not permission to maintain any real archive. The agent's historical interpretation below is separate from the Python assertions: the helper replays those chosen proposals; it does not infer them.

## Repeat the exercise

Run the existing heavy installer harness from the maintainer checkout:

```bash
DO_WORK_MAINTAINER_TIER=heavy bash _dev/tests/install-suite-behavior.sh
```

It stages `VERSION`, `suite/` and `skills/` into its existing local archive, invokes the consumer helper and deletes its temporary fixtures afterward. No new packaging mechanism or dependency is involved. The helper is heavy-only; all six existing heavy lanes already fingerprint `_dev/tests`, so its code and this walkthrough are inputs without a manifest change.

For an independent agent walkthrough, prepare a retained fixture using the same local archive layout. Run this block from the maintainer checkout in one shell:

```bash
fixture_root="$(mktemp -d "${TMPDIR:-/tmp}/archive-consumer-walkthrough.XXXXXX")"
mkdir -p "$fixture_root/source/skill-do-work-main"
cp VERSION "$fixture_root/source/skill-do-work-main/"
cp -R suite skills "$fixture_root/source/skill-do-work-main/"
tar czf "$fixture_root/suite.tar.gz" -C "$fixture_root/source" skill-do-work-main
DO_WORK_MAINTAINER_TIER=heavy python3 _dev/tests/archive-consumer-behavior.py --archive "$fixture_root/suite.tar.gz" --fixture-root "$fixture_root/run" --prepare-only
printf 'Retained fixture: %s\n' "$fixture_root"
```

The consumer is `run/consumer project/`; command output, exact argv, exit status, duration and runtime proof are in `run/evidence/`. `--prepare-only` stops after installation and a read-only retirement preview. It creates no repair proposal or retirement approval. Keep the printed root if continuing in another shell.

Read the installed `cleanup.md` historical-repair section and the installed `retire.md` before judging the records. Inspect these sources, relative to the consumer root:

- `do-work/archive/legacy/REQ-910-export.md`, `do-work/archive/UR-101/input.md` and `src/export.txt`.
- `do-work/archive/legacy/REQ-990-banner.md` and `do-work/archive/legacy/banner-evidence.txt`.
- `do-work/archive/legacy/REQ-930-conflict.md` and both `UR-110/input.md` and `UR-111/input.md` under the archive.
- `do-work/archive/legacy/REQ-940-unknown.md`, its path-specific Git log, `docs/guide.md` and `docs/product-requirements/areas.md`.

`evidence/completing-commit.stdout` contains the complete commit and diff. `fixture-facts.json` names its hash and the installed runtime paths. Do not treat either the helper's expected answers or a commit subject alone as historical proof. After forming your own interpretation, run the mechanical replay once against this prepared fixture:

```bash
DO_WORK_MAINTAINER_TIER=heavy python3 _dev/tests/archive-consumer-behavior.py --fixture-root "$fixture_root/run" --verify-only
```

A fresh fixture is required for another replay: the first replay leaves cleanup and evidence preservation committed, then reverts retirement. All files are disposable; delete the retained fixture after review.

## Actual agent interpretation, 2026-12-07

I read the installed instructions, the original records and related inputs, the completing commit's `src/export.txt` diff and dates, the imported record's path history, and the guide's evidence links. The completing commit was `d90c56a757b6a1f911db372377eb7bac83a9b63e`, authored and committed on 2020-02-03 at 17:42 UTC. Its implementation changes were:

```diff
-export: pending
-banner: pending
+export: name,total header and escaped rows
+banner: Welcome
```

These are deliberately small synthetic implementation facts, not an actual CSV application's functional tests.

**CSV export:** The intact, frontmatter-less request names REQ-910 and UR-101 and says the header and escaped rows were delivered. UR-101's original input independently names REQ-910 and that same export scope. The completing diff supports the delivery claim. I inferred `id: REQ-910`, `status: completed`, `user_request: UR-101` and `completed_at: 2020-02-03`, then moved the record from `archive/legacy/` into `archive/UR-101/`. The timestamp is an inferred day, not a claim that work finished at the commit's exact second. I left `created_at` and `commit` absent; neither is needed for this decision. No clarification is warranted for that optional missing history. Original CRLF prose and its missing final newline survived byte-for-byte.

**Standalone banner:** The body explicitly describes independent maintenance without a captured parent. The same completing diff changes the banner from pending to Welcome, matching the retained acceptance evidence. I inferred only `completed_at: 2020-02-03`. I did not invent a parent, rewrite `status: completed`, or normalize the quoted creation date, inline comment or custom field. The assertion compares the entire resulting file with the original plus exactly one inserted line.

**Conflicting retry record:** REQ-930's body and UR-110 say it was completed for UR-110; the later handoff and UR-111 claim ownership and an unresolved retry failure. The inspected completing diff changes export and banner behavior, not retries. Neither ownership nor completion can be inferred safely. I supplied no repair for this record. The precise synthetic clarification is: “Does the retry work belong to UR-110 or UR-111, and is the failing retry acceptance still open?” That answer changes both the destination and retirement eligibility. This question was recorded, not asked of the real user. The CLI reports `RETIRE-HELD-MEMBER-OPEN` and `RETIRE-HELD-NO-COMPLETION-TIME`; it does not interpret the conflicting prose for the agent.

**Unavailable material evidence:** REQ-940 has valid `status: completed` but no completion date; it says its source tracker and implementation history are unavailable. Its only Git entry is the import in the export/banner commit. That is not evidence that the unrelated imported work completed on that day. I preserved the valid status and left the date missing. The synthetic clarification is: “What surviving source supports an approximate completion day for this imported work?” Without one, keep it held for `RETIRE-HELD-NO-COMPLETION-TIME`. The import provides historical context, not a fabricated completion timestamp.

**Invoices and explicit holds.** The finished invoice request, REQ-920, is old enough to retire while its area is still marked `not covered`. REQ-950 stays in `archive/hold/` with `RETIRE-HELD-IN-HOLD-FOLDER`. The two disputed parent inputs also remain, each held for missing completion time.

**Linked evidence:** The guide links to the CSV sample inside UR-101. The first post-repair preview holds that parent with `RETIRE-HELD-ASSET-LINK`. I preserved the sample's exact bytes in `docs/export-sample.txt`, rewrote its guide link and committed that change before requesting another preview. The banner's sibling evidence file stays in `archive/legacy/`; standalone retirement owns only the request file. A retired-ID lookup would not replace either evidence file's content.

## Observed mechanics and approval boundary

Installation compared the pre-existing archive's complete file paths and bytes, archive index entries and HEAD before and after the supported installer ran. They were identical. Installation's managed files were then committed before cleanup or retirement transactions. Whole-project status is intentionally not an installation invariant because new managed files are expected.

The initial retirement preview refused with `RETIRE-INPUT-UNREADABLE` while the intact legacy request lacked frontmatter. Cleanup's supported repair resolved that refusal. Its preview named the inferred fields, actual completing hash, destination and documentation-link rewrite; it changed no archive bytes, HEAD or index bytes. Stale SHA256 input and an attempted overwrite of the valid standalone status both produced `CLEANUP-RECORD-HELD`, with no changes. The accepted repair preserved every other archived file.

After preserving the CSV sample, the retirement preview reported three parent groups, five standalone candidates, six work items, three eligible candidates and five held candidates. The eligible candidates were UR-101 (including REQ-910), REQ-920 and REQ-990. The preview left the archive, HEAD and raw index unchanged.

The installed action requires a separate yes before `--commit`; an unattended agent must stop at the preview. The CLI itself accepts `--commit` without an approval token or interactive prompt. The helper records a synthetic decline and invokes no mutation, then records a synthetic yes naming the reviewed paths before invoking `--commit`. This proves the exercised ordering and no-write preview, **not human approval or a CLI-enforced approval gate**. No real user was asked to approve fixture deletions.

Retirement deleted five archive files.

- `do-work/archive/UR-101/REQ-910-export.md`
- `do-work/archive/UR-101/input.md`
- `do-work/archive/UR-101/assets/export-sample.txt`
- `do-work/archive/legacy/REQ-920-invoices.md`
- `do-work/archive/legacy/REQ-990-banner.md`

The commit also created the existing `archive/retired.md` lookup and rewrote request links in `docs/guide.md`. Every retained archive file and the copied CSV evidence kept their bytes. Installed `show` recovered exact pre-retirement bytes for REQ-910, REQ-920, the padded alias REQ-000990 and UR-101. The installed board module allocated 991 even though the highest request, 990, had been retired. Its newly created reservation was verified and removed by exact path as test cleanup. `git revert` restored the complete pre-retirement Git tree, including the original lookup/link state, and left a clean worktree.

## Execution evidence and limits

The updated REQ-842 replay passed in 8.65 seconds in a fresh installed consumer on Go 1.27.4, darwin/arm64.

In the original REQ-836 exercise, the retained preparation ran in 7.04 seconds. A complete corrected run in a fresh consumer ran in 8.32 seconds on Go 1.27.4, darwin/arm64. The affected installer harness passed in 42.15 seconds (including its consumer probe at 8.09 seconds). After making the runtime-trace assertion accept shell-quoted binary paths, the final focused run passed in 7.60 seconds. Final Bash syntax, ShellCheck and Python parse checks took 0.00, 0.32 and 0.03 seconds respectively. Bash syntax, ShellCheck at warning severity, Python AST parsing and `git diff --check` passed. This integration is in the existing heavy tier; the fast-suite invocation budget is unchanged. The first replay reached successful retirement, lookup and revert but failed its final clean-tree assertion because the test had incorrectly treated `next-req` as read-only. Inspection found exactly `do-work/.req-reservations/REQ-991`; the probe now verifies and removes its own allocation. This was a fixture error, not an archive implementation defect.

Runtime proof came from `bash -x` on the consumer's `.claude/skills/do-work/tools/do-work-cli.sh`: it ran `go tool -C` against the installed module and exec'd that tool's cached binary. The retained first run's binary was `/Users/t2/Library/Caches/go-build/5c/5c14cf5be96a3317fdacc2254098c171c2d4631042f7ac7e826f0c2fcad59f9a-d/do-work-cli`. The trace, `go version -m` output and command log are recreated for every fixture. `DO_WORK_TEST_DO_WORK_CLI_BINARY` is removed; toolchain/module downloads are disabled and the release fallback points to a nonexistent local URL. The board allocator also runs from its installed module.

The verification uses local staged sources, one mixed consumer layout instantiated in separate disposable repositories, synthetic historical dates and ordinary Git commits. It does not test network installation, the no-Go fallback, every historical format, a prior-workflow binary or whether another agent will make the same judgments. Assertions pin mechanics; the recorded reasoning and independent walkthrough are the evidence for interpretation. Full maintainer verification, independent review and the final all-six-heavy-lane drain belong to the parent run.
