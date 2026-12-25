# Upstream suggestion for `knews2019/skill-do-work` — recover must stop committing edits it only guesses about

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
present in v0.359.0.

---

## Request

`recover` finishes a finalization that stopped halfway. When a journal exists it knows exactly what to commit,
and that works. When no journal exists it guesses: it looks for a finished request without a commit hash, takes
changed files which that request names, and commits them under it. In the git history of all consumer repos on
one computer the guess fired five times and was wrong all five times. It committed someone's fresh edit under a
request that had been finished one to seven months earlier.

Please delete the guess and keep the journal:

1. **C1, discovery** (`tools/do-work-cli/internal/finalization/finalization_discovery.go`): delete
   `discoverFinalizationJournals` (line 87) and everything only it uses, about 1,700 lines.
2. **C2, options** (`tools/do-work-cli/internal/finalization/finalization_commands.go:192-216`): remove
   `--discover` and `--assume-sole-releaser`, and stop passing them in
   `tools/do-work-cli/internal/lifecycleadvance/recovery_commands.go:42-44`.
3. **C3, printed commands**: `doctor`, `advance` and the finalizer print `recover-finalization --discover` as
   the next command. Print it without the option (places below).
4. **C4, doctor** (`tools/do-work-cli/internal/doctor/doctor_scan.go:110-113`): report an archived finished
   request that has no `commit:` key at all, not only one with an empty key. A person then decides.

Nothing here changes the journal format, `finalize`, claim recovery or `--assume-sole-authority`.

## What happened, in three consumer repos (timeline)

Each row is one commit with the subject `[<request>] finalize recovered legacy tail`. None contains work of the
request it names.

| When (UTC) | Repo | What was committed under an old finished request |
| --- | --- | --- |
| Sep 13, 13:01 | A | Four new lines in the notes for browser tests |
| Oct 6, 12:57 | B | Eight new lines in a documentation file |
| Nov 12, 21:56 | B | The user's two-line edit of `CLAUDE.md`. Reverted 32 seconds later |
| Nov 23, 18:26 | C | Eleven new lines in a web component |
| Nov 25, 17:55 | C | Four new lines in a knowledge-base inbox list |

The guess also stops work it cannot attribute. In 30 days of session logs, 61 of 195 recovery runs were refused
with a `FINALIZATION-DISCOVERY-*` code. Most of the blocked paths were files of the suite itself.

Reproduced with v0.359.0 in an empty repo. It holds one archived request with `status: completed`, no `commit:`
key, and an Implementation Summary that names `README.md`. Then one private line was added to `README.md`:

```
$ do-work-cli recover
finding FINALIZATION-COMPLETE [info]: resumable finalization reached verified cleanup-complete state
  discovered: true
  commit paths: README.md
$ git log --format=%s -2
[<request>] record commit hash 87a2a190d0003be5689d6a5552ae5e7b630d9a58
[<request>] finalize recovered legacy tail
```

The private line is now in the history, under a request that finished months before.

## Where the behaviour lives today

- `tools/do-work-cli/internal/finalization/finalization_discovery.go:1530`: builds the message
  "finalize recovered legacy tail" for a journal that never existed.
- `tools/do-work-cli/internal/lifecycleadvance/recovery_commands.go:42`: `finalizationArguments := []string{"--discover"}`.
  Every `recover` guesses. There is no way to ask for journals only.
- Printed as the next command: `internal/doctor/doctor_scan.go:253`,
  `internal/lifecycleadvance/advance_commands.go:286` and `:292`, `finalization_commands.go:121`,
  `finalization_apply.go:735`, `finalization_discovery.go:1689`. These are strings, so the compiler does not find
  them. In a trial build that removed only the option, the command that `advance` printed failed with
  `unknown recover-finalization option "--discover"`.
- Prose that explains the refusals: `next-steps.md:41` and `actions/commit.md:51`.

## Proposed direction

Delete the guess, and keep these parts of the same file, because `finalization_apply.go` and
`finalization_release_guard.go` use them: `headReleaseImage`, `preparedCommitIdentity`, `gitLines`,
`enumerateTrackedReleasePaths`, `sharedFinalizationPath` and the small reader of files at HEAD.

Keep the refusal of foreign staged files (lines 94-121). It is not a guess. `actions/commit.md` runs `git add`
and then a commit without paths, so files staged by another session would travel along.

A trial deletion took the file from 1,696 lines to about 165. The rest of the package built and its remaining
tests passed. Around 40 tests exist only for the guess and go with it.

**`actions/commit.md:51`, replace the example:**

> When `recover` refuses, read the finding and judge the paths it names. `recover` only finishes a finalization
> that has a journal. It never decides by itself which request an uncommitted file belongs to.

## Acceptance check

- In the empty repo above, `do-work-cli recover` makes no commit and `git status --short` still shows ` M README.md`.
- `do-work-cli doctor` names the archived request that has no commit hash, with a manual next step.
- `grep -rn -e '--discover' -e 'legacy tail' skills/` finds nothing outside the changelog.
- Unchanged: a `finalize` that is killed after it wrote its journal is still completed by the next `recover`.

## Out of scope

- The journal itself and its phases.
- Repairing the five old commits. That is for each consumer.
