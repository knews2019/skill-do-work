# Core CLI: Product Rules

The rules in force for what every `do-work-cli` command shares: how a command runs and reports its result, how REQ and UR files are read and edited, how files and Git commits are written safely, how REQ numbers are reserved, and the `doctor` diagnosis with its timestamp helpers. Area map row: `core-cli` in [areas.md](areas.md). Code and traps: [`prime-do-work-cli.md`](../../skills/do-work/tools/do-work-cli/prime-do-work-cli.md).

The owner set the scope on 2026-12-05: the shared core only. The run loop commands (`advance`, `recover`, `finalize`, gates, heavy lanes, `next`, `capture-files` as a whole, `release`, `cleanup`, `qualify`, `preflight` and the rest) belong to the `work-pipeline` area. The memory, BKB, dream and interview commands belong to `knowledge-base`. The report and audit commands belong to `ai-reports` and `maintainability-audit`. The install and update commands belong to [suite-update](suite-update.md).

Go test names below live in `skills/do-work/tools/do-work-cli/internal/<package>/`, and the package is named before each test. A launcher shell case is named by the comment line that opens it in `_dev/tests/do-work-cli-launcher-behavior.sh`. Other shell cases are named by the label of their `fail_case` line in the named script under `_dev/tests/`. Checks for the section replacer are the text of a `FAIL:` line in `_dev/tests/contracts/replace-text-section.sh`.

A **Known gap** line marks a rule the code does not meet yet, with the REQ that fixes it.

---

**Part 1. Running a command and reading its result**

## Starting a command

### Global options come before the command
- **Rule:** The only global options are `--repo-root <path>` and `--format text|json`, each also accepted as `--option=value`. They must come before the command name. The first argument that does not start with `-` (or a lone `-`) is the command, and every argument after it goes to that command unchanged. A global option given twice keeps its last value.
- **Reason:** One fixed place for global options means a command's own flags can never be mistaken for them.
- **Proof:** `commandruntime` `TestReadOnlyHandlerRunsOutsideGitWithGlobalOptions`.

### The repository root is the given path or the current folder
- **Rule:** The repository root is the `--repo-root` value, or the current working folder when the option is absent. A relative path is made absolute against the current folder. The program does not search upward for a project root, does not check that the root exists, and does not need a Git repository before the command runs. Every result reports this absolute root as `repository_root`, whatever the command returned.
- **Reason:** Callers say exactly which tree a command acts on. A guessed root could make a command read or write the wrong project.
- **Proof:** `commandruntime` `TestReadOnlyHandlerRunsOutsideGitWithGlobalOptions`. The current-folder default has no test yet.

### Output is text or JSON
- **Rule:** `--format text` is the default. `--format json` returns the typed result. Any other value is a usage failure with the finding `INVALID-OUTPUT-FORMAT`, rendered as text.
- **Reason:** People read text. Actions and automation read the stable JSON form.
- **Proof:** `commandruntime` `TestRuntimeRejectsInvalidGlobalOptions` and `TestUsageFindingsNameARunnableCommand`, `resultmodel` `TestRenderRejectsUnknownFormat`.

### A bad command line is a usage failure
- **Rule:** An unknown global option (`UNKNOWN-GLOBAL-OPTION`; `--help` and `-h` are known), a global option with no value (`MISSING-OPTION-VALUE`), a bad format (`INVALID-OUTPUT-FORMAT`), no command (`MISSING-COMMAND`) and an unknown command (`UNKNOWN-COMMAND`) each end with outcome `failure` and exit code 2. The command runs nothing. The error is rendered in JSON only when `--format json` was read before the error, and in text otherwise.
- **Reason:** A command line the program cannot read must never be guessed at. The caller gets one actionable error.
- **Proof:** `commandruntime` `TestRuntimeReportsUsageThroughSelectedRenderer`, `TestRuntimeRejectsInvalidGlobalOptions` and `TestUsageFindingsNameARunnableCommand`.

### Usage findings name a command that runs
- **Rule:** Every usage finding the runtime raises has severity `error`, fixability `manual`, the stop reason `the command line is not valid`, a `next_argv` of `do-work-cli --format text <command>` and a `verification_argv` of `do-work-cli --format json <command>`. `<command>` is the registered command the argv was reaching for. For a missing or unknown command, and when no registered command was named, it is `help`. A usage finding never holds a placeholder such as `<command>`.
- **Reason:** A caller follows `next_argv` literally, so it must be a command that runs as pasted.
- **Proof:** `commandruntime` `TestUsageFindingsNameARunnableCommand`, `TestRuntimeFindingsCarryCompleteRemediation` and `TestStatusStaysUnknownAndNeverNamesItselfAsRemedy`.

### An unknown command lists what exists
- **Rule:** The evidence of `UNKNOWN-COMMAND` and `MISSING-COMMAND` lists every available command in sorted order. `status` is not a command: it is reported as unknown and its remedy is `help`, never `status`.
- **Reason:** Without the list, the only next step is guessing. Status reports belong to the status action and the board.
- **Proof:** `commandruntime` `TestUnknownAndMissingCommandFindingsListTheRegisteredCommands` and `TestStatusStaysUnknownAndNeverNamesItselfAsRemedy`.

### `help` lists every command
- **Rule:** `help` is always available. It succeeds with exit code 0 and lists every registered command plus `help`, sorted, in text (`available commands:` line) and in JSON (`available_commands`). One more line says that `do-work-cli help <command>` explains one command. `--help` and `-h` without a command give the same list.
- **Reason:** A caller can always find out what this installed version can run.
- **Proof:** `commandruntime` `TestHelpSucceedsAndListsAvailableCommands` and `TestAskingForHelpNeverRunsTheCommand`.

### Every command explains its own syntax
- **Rule:** `help <command>`, `--help <command>` and `<command> --help` (or `-h`, at any place before the first `--`) succeed with exit code 0 and show the usage text of that command. The JSON field is `usage`. The command itself does not run. After `--` the option belongs to the wrapped command and is passed to it. `help` for a command that does not exist fails with `UNKNOWN-COMMAND`. A usage text has one line per form. It lists the allowed words of an option, shows the format of a value, and names only options that a parser reads.
- **Reason:** An agent that cannot ask how a command works guesses options or reads the source code.
- **Proof:** `commandruntime` `TestAskingForHelpNeverRunsTheCommand`, `cmd/do-work-cli` `TestEveryCommandExplainsItself` and `TestUsageListsTheClosedWords`.

### A refused command line shows the whole syntax
- **Rule:** When a command returns a finding whose code ends in `-USAGE`, or `INVALID-COMMAND-OPTIONS`, the runtime adds the usage text of that command to the evidence, once. When the `next_argv` of that finding is empty, only repeats the bare command, holds a placeholder or is not a `do-work-cli` command, it becomes `do-work-cli help <command>`. A command keeps no usage text of its own.
- **Reason:** A refusal that names one missing option at a time costs one failed call per option.
- **Proof:** `commandruntime` `TestUsageRefusalShowsTheWholeSyntaxOnce`.

## The result

### One result, two renderings
- **Rule:** Every command returns one typed result. The text and the JSON output are both rendered from that same result, so they name the same outcome, finding codes, next steps and evidence.
- **Reason:** A reader of either form must reach the same decision. Two separate builders would drift apart.
- **Proof:** `resultmodel` `TestRenderersUseOneNormalizedResult`, `TestSelectionTextAndJSONCarryTheSameTypedCommands` and `TestGateDeferralEvidenceHasTypedJSONAndTextParity`, `commandruntime` `TestExitCodeContractThroughRealGitTransactions`.

### The JSON result has a fixed shape
- **Rule:** The JSON result is one object, indented by two spaces and ended by a newline. It always carries `schema_version` (now `1`), `command`, `outcome`, `repository_root`, `findings`, `changes`, `skipped_work`, `selected`, `excluded`, `selection_summary`, `rollback` and `finalizations`. A list is always an array, never `null`, and this holds inside nested records too. A typed section that a command did not produce (for example `advance` or `gate_evidence`) is left out. `rollback.status` is the empty string when the command ran no Git transaction.
- **Reason:** Automation decodes fields without checking for `null` or guessing which keys exist. The schema version tells a caller when the shape changes.
- **Proof:** `resultmodel` `TestRenderersUseOneNormalizedResult` and `TestAResultThatRanNoTransactionRendersNoRollbackLine`, `commandruntime` `TestExitCodeContractThroughRealGitTransactions`.

### Every finding has the same fields
- **Rule:** A finding carries `code`, `severity` (`info`, `warning` or `error`), `affected_ids`, `affected_paths`, `observed_evidence`, `fixability` (`automatic`, `manual` or `safely_refused`), `automation_stop_reason`, `next_argv`, `next_just_recipe` and `verification_argv`. Commands are given as argv arrays, never as one display string. A finding carries `next_argv` and `verification_argv` only when another step is available, so either may be empty (for example `FRONTMATTER-SCHEMA-WARNING` has neither). The runtime's own usage findings always carry both.
- **Reason:** A stable code lets machines branch, and an argv array keeps the exact command through every renderer.
- **Proof:** `resultmodel` `TestRenderersUseOneNormalizedResult`, `commandruntime` `TestRuntimeFindingsCarryCompleteRemediation`.

### Outcomes map to exit codes 0 to 4
- **Rule:** The outcome decides the exit code: `success` is 0, `findings` and `refused` are 1, `failure` is 2, `rolled_back` is 3 and `committed_state_risk` is 4. An empty or unknown outcome is 2. Exit code 2 covers usage, precondition and runtime failures. Exit code 3 means the operation failed and its rollback succeeded. Exit code 4 means the rollback was incomplete or committed state is at risk.
- **Reason:** Callers act on the exit code alone. One table keeps every command consistent.
- **Proof:** `resultmodel` `TestOutcomeExitCodes`, `commandruntime` `TestExitCodeContractThroughRealGitTransactions`.

### A compatibility command can keep its own exit code
- **Rule:** A command can declare a compatibility exit code from 1 to 255, for example the status of a process it wrapped. That code replaces the outcome's code. A declared code of 0 or outside 1 to 255 is ignored. The result is still printed.
- **Reason:** Some retained commands promise the exact status of the process they ran, including an interruption such as 130.
- **Proof:** `commandruntime` `TestRuntimePreservesDeclaredCompatibilityStatus`.

### A refusal never points back at itself
- **Rule:** When a finding is a refusal (the outcome is `refused` or the finding is `safely_refused`) and its `next_argv` runs the same command that was just invoked, the program clears that `next_argv` and its `next_just_recipe`. If the finding had no stop reason, it gets `no distinct resolving command is available`. `verification_argv` stays. When such a cleared refusal names affected ids and every `safely_refused` finding names affected ids, the outcome changes from `refused` to `findings`, so the run can set those REQs aside and continue. A refusal with no affected ids stays `refused`.
- **Reason:** A caller follows `next_argv` literally, so a self-referencing refusal would loop forever. A refusal owned by named REQs must not stop unrelated work.
- **Proof:** `resultmodel` `TestRefusalRemediesNeverNameTheInvokingCommand`, `commandruntime` `TestRuntimeSetsAsideOwnedSelfReferentialRefusal`.

### The text form has a fixed layout
- **Rule:** Standard text output starts with `<command>: <outcome>` and `repository: <root>`. Each finding is one `finding <CODE> [<severity>]: <evidence joined by "; ">` line, followed when present by indented `ids:`, `paths:`, `fixability:`, `stopped:`, `next:`, `just: just <recipe>` and `verify:` lines. Changes print as `change <path> [<kind>]: <detail>`, skipped work as `skipped <CODE>: <reason>`, and a rollback as `rollback: <status>` with `rollback action:` and `rollback error:` lines. A result that ran no Git transaction prints no rollback line. In `next:` and `verify:` lines, an argument made only of letters, digits and `- _ / . :` prints bare, and any other argument prints in double quotes.
- **Reason:** A person reading only the text form must see the same blockers, next steps and rollback state as the JSON form.
- **Proof:** `resultmodel` `TestRenderersUseOneNormalizedResult`, `TestTextRenderingNamesChangesSkippedWorkAndRollbackErrors` and `TestAResultThatRanNoTransactionRendersNoRollbackLine`. The quoting has no test yet.

### Exact-text results keep their bytes
- **Rule:** A command can declare exact text output (a compatibility format) or protocol output (hook bytes). In text mode, stdout is exactly those bytes and nothing else. In JSON mode the standard result is printed instead: protocol output appears as `protocol_output` next to the typed findings and changes, and exact text output is not repeated. In text mode, an exact-text result also prints each `warning` and `error` finding to stderr as `finding <CODE> [<severity>]: <evidence>`, plus a `paths:` line when it has paths. `info` findings are not printed there.
- **Reason:** Retained callers parse the exact bytes, while JSON callers need the typed evidence. Warnings must stay visible even when stdout must stay exact.
- **Proof:** `resultmodel` `TestProtocolOutputIsExactInTextAndTypedInJSON` and `TestExactTextAndAuditJSONShareOneResult`, `commandruntime` `TestExactTextWarningsAndErrorsRemainVisibleOnStderr`.

### Stdout carries only the result
- **Rule:** The program writes the rendered result to stdout and nothing else. Narration, the single install confirmation prompt, the output of a command a timing wrapper runs, and the exact-text diagnostics above go to stderr.
- **Reason:** A caller pipes stdout straight into a JSON decoder or an exact-text reader.
- **Proof:** `commandruntime` `TestExactTextWarningsAndErrorsRemainVisibleOnStderr`. The other stderr writers have no test in this slice.

## Reading the do-work folder

### The do-work folder must be a real folder
- **Rule:** A command that reads the repository snapshot needs `<root>/do-work` to be a real folder. A missing `do-work`, a file, or a symbolic link in its place makes the snapshot read fail, and no partial snapshot is returned.
- **Reason:** A linked queue folder could make reads and writes land outside the project.
- **Proof:** none yet.

### Which files count as REQs
- **Rule:** A file whose name starts with `REQ-` and ends with `.md` (any letter case) is a REQ when it sits anywhere under `do-work/queue/`, `do-work/working/` or `do-work/archive/`, including nested UR folders. A REQ-named file elsewhere in `do-work/` is reported as a stray path and is not a REQ. The walk skips `do-work/runs/` for REQs, `do-work/deliverables/`, every folder named `assets`, and hidden folders except `do-work/.req-reservations/`. There it ignores direct files and reports REQ-named files in visible subfolders as stray paths.
- **Reason:** Only the three lifecycle folders hold live or archived REQs. Copies in run folders or deliverables must never count as a second REQ with the same id.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts`.

### Which files count as URs
- **Rule:** A file named `input.md` anywhere under `do-work/user-requests/` or `do-work/archive/` is a UR input. A `UR-*.md` file under `queue/`, `working/` or `archive/` is checked only for damage and is not listed as a UR input.
- **Reason:** UR inputs live in their own folders, active or archived. Stand-alone UR records still need a damage check.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` and `TestDiscoverRepositoryRetainsBlankAndMalformedRecordEvidence`.

### A bad record is skipped and reported, never fatal
- **Rule:** A record the program cannot read (no permission, not a regular file, changed during the read) is kept with no content and a warning that names its path. A REQ or a stand-alone `UR-*.md` record whose frontmatter cannot be parsed, including an empty file, is listed as a damaged record with its bytes and the parse error, plus a warning. A UR `input.md` that cannot be parsed warns only under `user-requests/`. An archived `input.md` without frontmatter is valid legacy input and is neither damaged nor warned about. A folder that cannot be read is warned about and skipped. One bad record never stops the snapshot.
- **Reason:** One broken file must not hide every other REQ, and the damage must stay visible with exact evidence so someone can repair it.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryRetainsBlankAndMalformedRecordEvidence`, `TestDiscoverRepositoryDoesNotClassifyLegacyInputAsBlankedRecord` and `TestDiscoverRepositoryAcceptsProductionLegacyArchiveInputClass`.

### Linked files are never read
- **Rule:** A REQ or UR file that is a symbolic link is not read. It stays in the snapshot by its path with no content, and a warning names the path and says it is a symlink. The walk does not enter a linked folder.
- **Reason:** A link could pull content from outside the project into the queue.
- **Proof:** `repositorymodel` `TestDiscoveryRejectsSymlinkedRequestAndUserRequestFiles`. The linked-folder case has no test yet.

### One id in two files is a collision
- **Rule:** A REQ claims the id in its frontmatter and the id in its filename. Ids compare by number, so `REQ-452` and `REQ-0452` are the same id. When two or more files claim one id, the snapshot records a collision with every claiming path in sorted order. A file whose filename id differs from its frontmatter id gets a warning. A file with no usable id gets a warning and is not indexed.
- **Reason:** Duplicate ids corrupt dependencies and history, so later commands must see every claimant, not only the first.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryRetainsCollisionEvidence`, `TestCollisionEvidenceIncludesFilenameAndFrontmatterClaims` and `TestCollisionEvidenceNormalizesNumericFrontmatterIdentity`.

### The snapshot order is stable
- **Rule:** REQ files are ordered by id number, then by path. UR inputs, stray paths and damaged records are ordered by path. Run manifests are ordered by run folder and collisions by id.
- **Reason:** The same tree must give the same output on every run and every machine.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryRetainsRootRunManifestEvidence` (run order) and `TestCollisionEvidenceNormalizesNumericFrontmatterIdentity` (collision paths). REQ order has no test yet.

### Checkpoint claims are read from one section
- **Rule:** The snapshot reads claims from `do-work/CHECKPOINT.md`. When the file has the exact heading `## In Progress (interrupted)`, only lines between it and the next `## ` heading count. Without that heading, the whole file counts. A claim is a line `- REQ-N: …`. Its `— claimed <time>` and `— writer: <label>` parts are kept when present. Every claim line is kept in file order with its line number, including duplicates for one REQ. Other lines that mention a REQ are ignored.
- **Reason:** Callers decide whether a claim blocks work. They need every structural claim with exact evidence, and prose must never read as a claim.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryProjectsCheckpointClaimsInSourceOrder` and `TestCheckpointDiscoveryUsesCanonicalOrLegacyClaimRange`.

### Run manifests are read one level deep
- **Rule:** The snapshot reads `do-work/runs/<run>/manifest.md` only, not deeper manifests. A run's status is the value of its first `status:` line, in lower case.
- **Reason:** Cleanup decides on a run by its own root manifest, and a nested file must not speak for the run.
- **Proof:** `repositorymodel` `TestDiscoverRepositoryRetainsRootRunManifestEvidence`.

### Retired REQ lookup lines carry the final status
- **Rule:** Each REQ lookup line in `do-work/archive/retired.md` records the archived item’s status after its original path and before its optional What sentence. The CLI lookup returns that status for the REQ. A UR line ends at its folder path.
- **Reason:** A reader can distinguish cancelled work from shipped work directly in the retired list.
- **Proof:** `cleanup` `TestRetireCommitPreservesMemberOutcomes` and `repositorymodel` `TestRetiredRecordLinesRoundTripThroughTheSharedParser`.

### An unreadable retired list retires nothing
- **Rule:** When `do-work/archive/retired.md` exists but cannot be read, the snapshot records the read error and a warning, and no id counts as retired.
- **Reason:** A reader that cannot see the retired list must not treat a missing REQ as safely retired.
- **Proof:** `repositorymodel` `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable`.

## The launcher

### The launcher passes everything through
- **Rule:** `skills/do-work/tools/do-work-cli.sh` passes every argument to the program byte for byte and runs it from the caller's own folder. The program's exit code is the launcher's exit code, and the launcher adds nothing to stdout. The launcher writes nothing into the module folder.
- **Reason:** Callers read the exact status and output. Relative paths and the default repository root must resolve against the caller's folder.
- **Proof:** shell cases "Argv reaches the tool byte-for-byte, and the module directory is the one beside the launcher.", "The tool's exact exit status is the launcher's exit status, with nothing added to its output." and "The launcher writes nothing into the module tree" (its working-folder check only compares argv).

### Go 1.24.0 or newer builds the program on demand
- **Rule:** When `go` on PATH reports version 1.24.0 or newer, the launcher builds the program with `go tool` from the `tool` directive in `go.mod`, lets the Go build cache decide when to rebuild, and runs the cached executable. When Go 1.24 first prints a build path that does not exist yet, the launcher asks once more for the cached path.
- **Reason:** The toolchain knows exactly when sources changed. A timestamp check would rebuild too often or run stale code.
- **Proof:** shell case "Go 1.24 prints a temporary build path from the first uncached `go tool -n`" and the `go.mod` tool directive check at the top of the script.

### A failed build stops
- **Rule:** When a usable Go toolchain cannot build the program, the launcher prints `do-work-cli: the Go toolchain could not build the command; nothing was run` to stderr, exits 2, and runs nothing. It does not fall back to a prebuilt binary.
- **Reason:** A compile error in the shipped sources must surface, not hide behind an older binary.
- **Proof:** shell case "A toolchain that cannot build the command refuses actionably and runs nothing."

### Without usable Go, a checked prebuilt binary runs
- **Rule:** When Go is missing, its version cannot be read, or it is older than 1.24.0, the launcher uses the prebuilt binary for the installed suite version (read from `actions/version.md` beside the launcher) and the host platform (Linux or macOS, amd64 or arm64). A cached copy under `$XDG_CACHE_HOME/do-work-cli/<version>/`, or `$HOME/.cache/do-work-cli/<version>/`, runs with no network and nothing on stderr. Otherwise the launcher downloads the binary and `SHA256SUMS` from `DO_WORK_CLI_RELEASE_BASE` (default: the GitHub releases of the suite) with bounded timeouts, checks the digest, moves the binary into the cache in one step, prints one line to stderr naming the reason and the cached path, and runs it.
- **Reason:** A host without a recent Go must still run the commands, and only bytes that match the published digest may run.
- **Proof:** shell cases "Prebuilt route: with a release staged for the installed version", "The cached copy serves later runs with no release reachable and nothing on stderr" and "A too-old toolchain takes the same prebuilt route."

### The prebuilt route refuses with both reasons
- **Rule:** When the prebuilt route cannot be used, the launcher prints the Go reason and the prebuilt reason to stderr and exits 2. This happens when the version is unreadable, the platform has no published binary, no per-user cache folder exists (no `XDG_CACHE_HOME` and no `HOME`), `curl` is missing, the download fails, `SHA256SUMS` does not list the binary, no checksum tool exists, or the digest does not match. A failed or mismatched download is never cached and never run, and it leaves no staging files.
- **Reason:** The caller must know both what to install and why the fallback failed. A shared or unchecked binary path could run code another account planted.
- **Proof:** shell cases "The Go floor refusal is actionable and never reaches the tool", "A missing toolchain is refused the same way.", "Without a per-user cache directory the prebuilt route refuses" and "A binary whose bytes do not match SHA256SUMS is refused, never cached, never run."

### Actions stop when the launcher fails
- **Rule:** Natural-language actions call the installed launcher for every mechanical step. When the launcher is missing, fails, or returns malformed typed output, the action stops with the program's finding and does not do the step by hand.
- **Reason:** A free-form fallback would skip the guards the program enforces.
- **Proof:** none yet.

## The `now` command

### `now` prints the current UTC instant
- **Rule:** `now` prints the current UTC time, cut to whole seconds, as `YYYY-MM-DDTHH:MM:SSZ` followed by one newline, and nothing else, with exit code 0. `--format json now` carries the instant in the top-level `utc_instant` string. Any argument makes it a usage failure (`HELPER-USAGE`, exit code 2).
- **Reason:** Every `*_at` stamp needs one exact, platform-independent source of the current instant, and it must match the stamps `frontmatter set --at now` writes. A JSON caller must not get a success with no answer.
- **Proof:** `corehelpers` `TestNowRendersSameUTCInstantInTextAndJSON` and `TestNowRejectsArguments`.

---

**Part 2. REQ and UR files**

## Reading a request file

### A request file starts with a frontmatter block
- **Rule:** A REQ or UR file must start with a line that is exactly `---`, ended by LF or CRLF. One UTF-8 byte-order mark before it is allowed. The block ends at the first later line that is exactly `---` (a CR before the LF is ignored). With no opening line the read fails as "frontmatter is missing". With no closing line it fails as "frontmatter is not closed". The body is every byte after the closing line.
- **Reason:** Every command must agree on where the fields stop and the body starts, and a file with no block is not a request.
- **Proof:** `requestmodel` `TestParseDocumentRejectsMissingAndUnclosedFences` and `TestParseDocumentRetainsBytesAndRecoversLiveShapes`.

### Reading never changes a byte
- **Rule:** Reading a file keeps all of its bytes: the byte-order mark, CRLF line endings, comments, blank lines, unknown fields and body bytes that are not valid UTF-8. Writing the read document back without an edit gives the same bytes.
- **Reason:** A request file is durable history. A reader that rewrites it can corrupt fields that no command owns.
- **Proof:** `requestmodel` `TestParseDocumentRetainsBytesAndRecoversLiveShapes` and `TestReplaceBodySpanPreservesEveryOutsideByte`.

### Top-level fields are found line by line, and one bad line costs only itself
- **Rule:** A frontmatter line is a top-level field when it does not start with a space, a tab, `-` or `#`, is not blank, and has a colon after at least one character. The text before the first colon is the field name. A line that breaks these rules is kept as it is and only adds a parse warning. When a field name appears twice, the last copy wins, a warning is recorded, and the reader reports how many copies exist and the line number of the copy it used.
- **Reason:** Strict YAML rejects the whole block for one bad line. Request files are written by hand and by models, so one mistake must not hide the status, the UR link or the dependencies.
- **Proof:** `requestmodel` `TestParseDocumentRetainsBytesAndRecoversLiveShapes` and `TestEffectiveFieldEvidenceCarriesExactSourceLine`.

### Scalar values decode the way a writer quotes them
- **Rule:** A plain value is trimmed. A single-quoted value has its quotes removed and `''` read as `'`. A double-quoted value is decoded with its escapes. A `#` that starts a comment (outside quotes, at the start of the value or after a space) ends the value, so `status: completed # confirmed` reads `completed`, and `'Keep # literal'` keeps its `#`.
- **Reason:** Readers must get back exactly the text the Frontmatter Quoting contract (`skills/do-work/actions/work-reference.md`) told writers to store.
- **Proof:** `corehelpers` `TestFrontmatterUsesSchemaNormalizationAndDecodedValues` (cases "escaped quote", "inline comment" and "quoted hash"), `requestmodel` `TestParseDocumentRetainsBytesAndRecoversLiveShapes`.

### Lists, nested maps and literal blocks are read
- **Rule:** A value `[a, 'b']` is a list of its items. `[]` is an empty list, never one item named `[]`. A field with no value on its line takes the indented lines below it: `- item` lines make a list, and `key: value` lines make a nested map (such as `estimate:`). A value that starts with `|`, `|-` or `|+` is a literal block, and its trailing newlines follow the chomping sign. A plain scalar in a list field (`depends_on: REQ-101`) reads as a one-item list. The reader returns the folded block header (`>`, `>-` or `>+`) as a scalar.
- **Reason:** In September 2026 `depends_on: []` was read as one dependency named `[]`, and the run skipped 21 of 30 pending REQs. Every list shape a REQ can carry must read the same way.
- **Proof:** `requestmodel` `TestTypedRecordPreservesEmptyInlineListEvidence`, `TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits`, `TestSetScalarRoundTripsMultilineChomping`, `TestParseDocumentRetainsBytesAndRecoversLiveShapes` and `TestParseDocumentAcceptsFoldedBlockScalar`.

### Unknown fields are kept and readable
- **Rule:** A field the schema does not name is kept byte for byte on every edit, and any command can still read its value.
- **Reason:** New fields arrive before every reader knows them, and a reader must not drop data it does not understand.
- **Proof:** `requestmodel` `TestTypedRecordCarriesEveryNormalizedSchemaFieldAndGenericEvidence` and `TestSetScalarChangesOnlyAuthorizedBytes`.

## Field names and values

### Old field names are read, and the current name wins
- **Rule:** Five fields have old names that are still read: `depends_on` (old `dependencies`), `addendum_to` (old `amends`, `parent`, `amendment_to`), `batch` (old `batch_name`), `related` (old `related_reqs`) and `suggested_spec` (old `spec_hint`, `suggested-spec`). When the current name is present, it wins, even when its value is empty. Otherwise the first old name present in that order is used, and the reader records which name it used.
- **Reason:** Old REQs stay valid without a rewrite, and a REQ that carries both names has one clear answer.
- **Proof:** `requestmodel` `TestTypedRecordProjectsAliasBackedCaptureFieldsWithCanonicalPrecedence` and `TestTypedRecordSelectsEachReadAliasAndEmptyCanonicalKey`, `schemanormalization` `TestSchemaAliasesAreCentralizedAndDefensivelyCopied` and `TestPreferredFieldGivesCanonicalKeyPrecedence`. Writers never store an old name: see [set writes one scalar and prints it](#set-writes-one-scalar-and-prints-it).

### The Schema Read Contract lists the allowed values
- **Rule:** These fields have a fixed set of values. Read aliases are in brackets. The default is used for an empty or missing value.
  - `status`: `pending`, `claimed`, `completed`, `completed-with-issues`, `failed`, `cancelled`, `pending-answers`, `blocked`, `blocked-archive-collision`, `blocked-dependency-cycle` (`complete`, `done`, `finished`, `closed` read as `completed`, and `canceled`, `abandoned`, `wont-do`, `wontfix` read as `cancelled`). No default.
  - `domain`: `frontend`, `backend`, `ui-design`, `general`, `security`, `testing`, `cms` (`back-end`, `back_end`, `front-end`, `front_end`, `ui_design`, `sec`, `test`, `content-management`, `content_management`). Default `general`.
  - `route`: `A`, `B`, `C`, read in upper case. No default.
  - `caveman`: `false`, `true`, `lite`, `full`, `ultra` (`yes`, `on`, `light`). Default `false`.
  - `maintenance`, `gate_deferred`, `repository_gate_repair`: `true`, `false` (`yes`, `on`, `t`, `no`, `off`, `f`). Default `false`. `tdd` is the same and also reads `test_first` as `true`.
  - `builder_decided`: only `true`, read in any letter case (`TRUE` reads as `true`). Default `false`.
  - `error_type`: `intent`, `spec`, `code`, `environment`. Default `code`.
  - `kb_status`: `promoted`, `pending`, `declined`, `skipped` (`skip`, `rejected`). Default `pending`.
  - `impact`: `impact-critical`, `impact-user-visible`, `impact-rule-change`, `impact-negligible`. Default `impact-user-visible`.
  - `priority`: `now`, `next`, `later`. Default `next`.
  - `effort_estimate`: `effort-mechanical`, `effort-substantive` (`trivial`, `normal`). Default `effort-substantive`.
  - `testing_status`: `in-testing`, `tested`, `returned` (`in_testing`, `in testing`, `testing`, `selected-for-testing`, `selected for testing`, `returned-with-feedback`, `returned_with_feedback`, `returned with feedback`). No default.
  - `deferred_implementation_base` and `deferred_implementation_merge`: any text, trimmed only.
- **Reason:** One table in one package stops every caller from writing its own alias map, and an old spelling keeps working.
- **Proof:** `schemanormalization` `TestNormalizeFieldAppliesAliasesDefaultsAndExactWarnings` and `TestEverySchemaContractPreservesReadAliasesAndExactWriteEvidence`.

### Normalizing a value: aliases are silent, unknown values warn
- **Rule:** The reader trims the value and folds it to lower case (`route` to upper case), then applies the field's alias map. A canonical result is used with no warning. An empty value takes the default with no warning. Any other value raises the warning `⚠ <field>: '<value>' not recognized — expected one of [<values>]. Treating as '<default>'.` and uses the default. When the field has no default (`status`, `route`, `testing_status`), the warning ends `No default is defined; reporting it unchanged.` and the case-folded value is used. The reader also records whether the stored text was already exactly canonical.
- **Reason:** A silent remap hid the `dependencies:` mistake before 0.76.2. A typo must leave a visible warning, while a known old spelling must not.
- **Proof:** `schemanormalization` `TestNormalizeFieldAppliesAliasesDefaultsAndExactWarnings` and `TestNormalizeFieldDistinguishesExactCanonicalAuthoringValues`.

### Fields outside the contract are read as written
- **Rule:** A field with no row in the contract (for example `assigned_to`, `prime_files`, `write_set`, `required_lessons`, `stakeholder`, any path) is only trimmed. It gets no case folding, no alias map and no warning.
- **Reason:** A session name, a person's name or a path has no canonical form. Folding case would make two different sessions or files look like one.
- **Proof:** `schemanormalization` `TestNormalizeFieldAppliesAliasesDefaultsAndExactWarnings` (case "verbatim field"), `corehelpers` `TestFrontmatterUsesSchemaNormalizationAndDecodedValues` (cases "assignment case" and "path case").

### Every reader gets every contract field normalized
- **Rule:** The typed request record that every core command reads carries, for each field in the contract, the normalized value and the evidence behind it (the stored text, whether it was recognized, defaulted or warned). It also carries the raw value of every other field. `assigned_to`, `commit` and `heavy_verified_revision` are trimmed.
- **Reason:** A field added to the contract but missing from the record would be read raw by some commands and normalized by others.
- **Proof:** `requestmodel` `TestTypedRecordCarriesEveryNormalizedSchemaFieldAndGenericEvidence`, which fails when the contract gains a field the record does not carry.

## Status sets

### Terminal success, terminal resolved and stopped
- **Rule:** After the status aliases are applied, a REQ is terminally successful when its status is `completed` or `completed-with-issues`. It is terminally resolved when it is terminally successful or `cancelled`. It is stopped when it is terminally resolved or `failed`. `blocked` is none of these. A dependency is satisfied only by terminal success, so `cancelled` and `failed` never satisfy one.
- **Reason:** Filters that matched only the literal `completed` dropped `completed-with-issues` work. `cancelled` must close a UR, while `failed` must keep it open.
- **Proof:** `schemanormalization` `TestTerminalPredicatesKeepFailureAndCancellationDistinct`.

### A claimed REQ with a landed commit is source-ready
- **Rule:** A dependency is source-ready when it is terminally successful, or when its status is `claimed` and its `commit` field holds non-blank text. A commit that is empty or only whitespace grants nothing. Every other status is not source-ready, even with a commit.
- **Reason:** A REQ held for heavy lanes has landed and passed the fast gate, so dependents may build on its exact source. Withdrawing the commit must remove that permission again.
- **Proof:** `schemanormalization` `TestDependencySourceReadyAcceptsClaimedWithCommitOnly`. The board follows the same rule: [A dependency is met when its target is source-ready](kanban-board.md#a-dependency-is-met-when-its-target-is-source-ready).

## Timestamps

### Old timestamp shapes are read, and one shape is written
- **Rule:** A timestamp reads when it is RFC 3339 (any offset), `YYYY-MM-DDTHH:MM:SS`, `YYYY-MM-DD HH:MM:SS` or `YYYY-MM-DD`, after trimming. Every timestamp the core writes is UTC, cut to whole seconds, in the form `YYYY-MM-DDTHH:MM:SSZ`.
- **Reason:** Archived REQs carry older shapes that must still count, while new stamps must all compare the same way. A local time labelled `Z` would create future stamps east of UTC.
- **Proof:** `requestmodel` `TestTimestampCompatibilityAndCanonicalWriting`.

## Editing a request file

### An edit changes only the bytes of the field it owns
- **Rule:** Setting a field replaces only that field's value bytes, so an inline comment after the value, other fields, comments, unknown fields, the body, the byte-order mark and the line endings stay as they were. Removing a field removes every copy of it and all of its block lines, and leaves unrelated comments. A body edit replaces one span of the body. A span outside the body is refused and changes nothing.
- **Reason:** A command that owns one field must not rewrite fields it does not own.
- **Proof:** `requestmodel` `TestSetScalarChangesOnlyAuthorizedBytes`, `TestRequiredLessonsSurviveNormalizedWriterRoundTrip`, `TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits` and `TestReplaceBodySpanPreservesEveryOutsideByte`.

### A new field goes at the end of the block, in the file's line ending
- **Rule:** A field that does not exist yet is added as the last line before the closing `---`. New lines use the line ending of the file's opening `---` line.
- **Reason:** One fixed place keeps edits predictable, and a CRLF file must not get mixed line endings from a field edit.
- **Proof:** `requestmodel` `TestSetScalarChangesOnlyAuthorizedBytes`, `corehelpers` `TestFrontmatterSetWritesQuotedScalars`.

### How a scalar is written
- **Rule:** A value made only of letters, digits and `- _ . : /`, and not one of `null`, `true`, `false`, `yes`, `no`, `on`, `off` or `~` (any case), is written bare, unless a YAML reader would read it back as something else. A lone `-`, a value that starts with `-` or `:`, and a value that ends with `:` are single-quoted. `*_at` instants, plain integers, kebab-case values and repository paths stay bare. Any other one-line value is single-quoted with each `'` doubled. An empty value is written `''`. A value with a newline is written as a literal block indented two spaces, with `|-`, `|` or `|+` chosen by how many newlines end it, so it reads back exactly. A value with a NUL or a CR byte is refused. A field name may hold only letters, digits, `_` and `-`.
- **Reason:** This is the Frontmatter Quoting contract: no character of the text may be read as YAML syntax, and a fixed `|-` would strip a final newline.
- **Proof:** `requestmodel` `TestSetScalarChangesOnlyAuthorizedBytes` and `TestSetScalarRoundTripsMultilineChomping`, `corehelpers` `TestFrontmatterSetWritesQuotedScalars` and `TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax`.

### Lists are written inline
- **Rule:** Setting a list writes it in the inline form `[a, b]`, quoting items by the scalar rule. A block list is replaced by the inline form. An empty list is written `[]` and reads back as an empty list.
- **Reason:** One written form keeps every list readable by every reader.
- **Proof:** `requestmodel` `TestSetListCanonicalizesOwnedFieldAndPreservesOutsideBytes`.

## Body sections

### What counts as a section
- **Rule:** A section starts at a `## Name` heading line with zero to three spaces before it. A tab or a fourth space makes the line code, not a heading. A heading inside a fence or an HTML comment is not a section. A fence opens on a line that starts with three or more of one ASCII punctuation mark other than `-`, `_`, `*`, `=` and `#`, and closes at a line with at least as many of the same mark. On a fence-opening line the rest of the line is its info string, so a `<!--` there opens no comment. A `<!--` inside an inline code span is plain text. When a fence or comment is never closed, the last section ends where it starts, so a writer never removes the hidden text.
- **Reason:** A heading quoted in a code block or hidden in a comment must not count as workflow evidence, and an indented sample in a user's text must not be deleted as a generated section.
- **Proof:** `requestmodel` `TestVisibleSectionsRetainOffsetsAndProtectUnclosedRegions`, `TestVisibleSectionsApplyTheZeroToThreeSpaceIndentRule`, `TestVisibleSectionsReadFenceOpenersAndCodeSpansBeforeComments` and `TestVisibleSectionsKeepAnUnclosedCommentHeadingZeroLength`.

### Writers own only column-0 headings
- **Rule:** A command that finds, replaces, removes or counts a section by name uses only headings that start in column 0. A heading indented by one to three spaces still ends the section above it, but its text belongs to the user.
- **Reason:** Generated sections are always written in column 0. In October 2026 an indented `## Plan` sample under a bullet was deleted, and an indented `## Timing` sample was overwritten.
- **Proof:** `requestmodel` `TestVisibleSectionsApplyTheZeroToThreeSpaceIndentRule`, `corehelpers` `TestRequestAppendSectionLandsInCanonicalOrder` (case "a fenced heading is not an anchor").

### One order of lifecycle sections
- **Rule:** The lifecycle sections of a REQ body come in this order: What, Red-Green Proof, AI Execution State (P-A-U Loop), Triage, Plan, Exploration, Scope, Pre-Flight, Implementation Summary, Qualification, Testing, Review, Lessons Learned, Orientation. `advance` and `req append-section` read this one list. Other sections (Why, Constraints, Timing, Decisions and the rest) are free text and order nothing. `requestmodel.FreeTextSections` lists the free text sections that the work instructions tell an agent to append.
- **Reason:** When the writer and the checker each kept their own copy of the order, the writer could place a section where `advance` later refused it.
- **Proof:** `corehelpers` `TestRequestAppendSectionLandsInCanonicalOrder`, `lifecycleadvance` `TestAdvanceCommandPhaseMatrix`.

## frontmatter get

### One field, value only on stdout
- **Rule:** `do-work-cli frontmatter get FILE FIELD` prints one field's value to stdout and every diagnostic to stderr: exit 0 with the value, exit 1 with empty stdout when the field is absent or an empty scalar, and exit 2 with empty stdout on a usage error, an unreadable file or a file with no frontmatter block. A relative FILE is read from the repository root, not the current folder. In text format each warning or error is printed to stderr as a `finding <CODE> [<severity>]: <evidence>` line (an absent field is `FRONTMATTER-FIELD-MISSING`). In JSON format the command prints its typed result with outcome and findings, and the value is not in it.
- **Reason:** A caller captures stdout as one clean value, and "this REQ does not set the field" must differ from "this is not a REQ". The core is the only owner of field reads.
- **Proof:** `corehelpers` `TestFrontmatterUsesSchemaNormalizationAndDecodedValues` (cases "empty scalar" and "absent"), `TestFrontmatterMembershipUsesExitStatusAndEmptyStdout` and `TestFrontmatterRejectsInvalidMembershipArguments`. The unreadable-file and no-block exits and the JSON shape have no test yet.

### What get prints for each value shape
- **Rule:** A scalar prints decoded and trimmed, with one newline. A list prints one item per line, and an empty list prints nothing and exits 0. The core has no strict YAML pass: it always uses the line reader above, so a bad line costs only itself and a repeated field gives its last copy. A field that holds only a nested map (such as `estimate:`) reads as absent and exits 1.
- **Reason:** A caller must never receive Go's `[]` text as a value, and one bad line must not hide every other field.
- **Proof:** `corehelpers` `TestFrontmatterUsesSchemaNormalizationAndDecodedValues` (cases "block list", "flow list", "empty list"). The nested-map case has no test yet.

### --normalize and --in-set apply the Schema Read Contract
- **Rule:** With `--normalize`, a field the Schema Read Contract governs is normalized, and the contract's default is printed when the value is unknown and a default exists. A field outside the contract prints exactly what a plain `get` prints, with no warning. `--in-set terminal-success|terminal-resolved` works only on `status`: it normalizes the value first, prints nothing to stdout, and exits 0 for a member and 1 otherwise. The contract table also covers `builder_decided`, `gate_deferred`, `repository_gate_repair` and the two `deferred_implementation_*` fields. An unknown value prints its `FRONTMATTER-SCHEMA-WARNING` finding to stderr. Without `--normalize`, an alias prints as stored (`done` stays `done`). An absent or empty field still exits 1 under `--normalize` and prints no default. `--in-set` on another field, a missing set name or an unknown set name exits 2.
- **Reason:** One shared reader stops each caller from writing its own alias map, and the set check must use the same status sets as every other reader.
- **Proof:** `corehelpers` `TestFrontmatterUsesSchemaNormalizationAndDecodedValues` (cases "canonical route", "lowercase route", "status alias", "plain alias", "schema fallback", "unknown without default"), `TestFrontmatterMembershipUsesExitStatusAndEmptyStdout` and `TestFrontmatterRejectsInvalidMembershipArguments`.

## frontmatter set

### set writes one scalar and prints it
- **Rule:** The form is `frontmatter set <file|REQ-N> <field> <value>` or `frontmatter set <file|REQ-N> <field> --at now`. On a stamp field, `now` alone means `--at now`. Any other shape is a usage error: exit 2, empty stdout, the reason on stderr. On success the command prints the value it wrote and one newline, and exits 0. Every refusal exits 1, leaves the request file unchanged and names a typed finding code. For a field that is not a stamp, `set` adds the field when it is absent and replaces its value in place when it is present. When the new bytes equal the old ones, nothing is written. `set` refuses an old field name (such as `dependencies`) with `FRONTMATTER-FIELD-ALIAS`, naming the current name. For a field with a fixed set of values, it refuses any value that is not exactly one of them with `FRONTMATTER-VALUE-NOT-CANONICAL`: an alias or a different letter case (such as `back_end` or `Backend`) gets the canonical value in the finding, and any other value gets the list of allowed values. Both exit 1 and leave the file unchanged.
- **Reason:** Hand-written heredocs had overwritten stamps and broken quoting, so one writer must carry the quoting and the guards.
- **Proof:** `corehelpers` `TestFrontmatterSetWritesQuotedScalars`, `TestFrontmatterSetStampIsAppendOnly` and `TestFrontmatterSetRefusesAliasNamesAndNonCanonicalValues`. The usage-error exit and the no-change case have no test yet.

### set and append-section edit only active requests
- **Rule:** A `REQ-N` target must match `REQ-` plus digits exactly. It must resolve to exactly one request in the repository whose frontmatter `id` and file-name id both equal it, so a REQ stored as `REQ-007` is named `REQ-007`, not `REQ-7`. That request must be in `do-work/working/` or `do-work/queue/`. The refusals are `REQUEST-NOT-FOUND`, `REQUEST-AMBIGUOUS`, `REQUEST-IDENTITY-MISMATCH` and `REQUEST-NOT-ACTIVE`. A file-path target (only `frontmatter set` takes one) is cleaned and must lie under `do-work/working/` or `do-work/queue/`. A path gets no id check.
- **Reason:** Generic field and section writers do not edit archived history; supported historical repair belongs to cleanup below. An id that names two files or disagrees with its file name has no single correct target.
- **Proof:** `corehelpers` `TestRequestIDResolvesOneWorkingOrQueueFile`, `requeststate` `TestResolveTargetRequiresExactUniqueContainedIdentity`. The identity-mismatch refusal has no test yet.

### set refuses status and id
- **Rule:** `frontmatter set` refuses `status` and `id` with `FRONTMATTER-FIELD-OWNED` before it reads the file. The finding names the owner: the lifecycle commands (`advance`, `unblock`, `finalize`) or the hand write at the transition's defining site for `status`, and "never rewritten" for `id`. The match is exact and case-sensitive.
- **Reason:** `set` once wrote `status: bogus-status`, which looked validated but skipped every lifecycle guard.
- **Proof:** `corehelpers` `TestFrontmatterSetRefusesLifecycleOwnedFields`.

### set writes scalars, and write_set as a list
- **Rule:** `write_set` takes a bracketed list such as `'[src/a.js, src/b.js]'` and replaces the old list. Any other shape is refused with `FRONTMATTER-LIST-INVALID`. When any other field already holds a list or a nested map, `set` refuses with `FRONTMATTER-FIELD-STRUCTURED`. A value with a NUL or CR byte is refused with `FRONTMATTER-SET-INVALID`.
- **Reason:** Flattening `depends_on` or `estimate` into one string would destroy data other commands depend on. `advance` requires `write_set`, and until December 2026 no command could write it, so agents edited the YAML with their own scripts.
- **Proof:** `corehelpers` `TestFrontmatterSetWritesQuotedScalars` and `TestFrontmatterSetWritesWhatThePhaseFilesAskFor`. The NUL and CR refusal has no test yet.

### Stamps are append-only
- **Rule:** A field whose name ends in `_at` is a stamp. `--at now` is accepted only on a stamp field and only with the word `now`, otherwise `FRONTMATTER-AT-INVALID`. It writes the current UTC instant. An explicit stamp value must already be canonical `YYYY-MM-DDTHH:MM:SSZ`, otherwise `FRONTMATTER-STAMP-NOT-CANONICAL` (a space or an offset such as `+00:00` is refused). A stamp that already holds a value is never replaced: `FRONTMATTER-STAMP-EXISTS`. This also holds for the four current-state stamps that work-reference lists as exceptions (`status_changed_at`, `completed_at` on `failed` to `cancelled`, `blocked_at`, `heavy_verified_at`). Their owning commands or hand writes keep them.
- **Reason:** A second stamp once silently overwrote `review_at`, and the wall time of an archived REQ must stay the real one. A held instant (such as `dispatch_at`) still needs the explicit form.
- **Proof:** `corehelpers` `TestFrontmatterSetStampIsAppendOnly`.

## req append-section

### append-section arguments and output
- **Rule:** The form is `req append-section REQ-N --section <name> --from <file>`, and `--option=value` is also accepted. A missing or empty option, an unknown option, a target that is not `REQ-` plus digits, or an unreadable `--from` file is a usage error with exit 2. A relative `--from` path is read from the repository root. On success the command prints nothing and exits 0. Every refusal exits 1, names a typed finding code and leaves the request file unchanged.
- **Reason:** Agents append lifecycle sections many times per run, and the result must be one clear exit status with no text to parse.
- **Proof:** `corehelpers` `TestRequestAppendSectionLandsInCanonicalOrder` and `TestRequestAppendSectionRepeatIsNoOpAndConflictRefuses`. The usage errors have no test yet.

### The --from file holds a closed section body only
- **Rule:** The section name must be in the canonical order list or in the free text list, otherwise `SECTION-NOT-CANONICAL` names every valid section. A free text section goes at the end of the file. Blank lines at the start and end of the `--from` text are dropped. The text must not hold a visible `## ` heading (`SECTION-BODY-HAS-HEADING`). It must close every fence and comment it opens, which is checked by placing a test heading after it (`SECTION-WRITE-FAILED`). These checks run before the request is read.
- **Reason:** A heading in the body adds a second copy or a stray section that `advance` refuses. An open fence or comment hides every later section, and also the next section written after an append at the end.
- **Proof:** `corehelpers` `TestRequestAppendSectionLandsInCanonicalOrder` (cases "an unknown name refuses and names the valid ones" and "free text section"), `TestRequestAppendSectionRepeatIsNoOpAndConflictRefuses` and `TestRequestAppendSectionRefusesBodyThatHidesLaterSections`.

### A section lands in canonical order
- **Rule:** The new section goes right before the first column-0 visible section that comes later in the canonical order. When there is none, it goes at the end of the file after one blank line. It is written as `## <name>`, a blank line, the body, and a blank line before the next section. Sections outside the canonical list, and fenced, commented or indented headings, are never anchors. The new text uses LF line endings, even in a CRLF file.
- **Reason:** The writer must never place a section where `advance` would refuse it, and appending by hand in the same order stays valid.
- **Proof:** `corehelpers` `TestRequestAppendSectionLandsInCanonicalOrder`. The LF-in-CRLF behaviour has no test yet.

### A repeat is a no-op, a different body is refused
- **Rule:** When the section already exists once with the same body (blank lines at both ends ignored), the command changes nothing and exits 0. When it exists with a different body, it refuses `SECTION-CONFLICT`. When it exists twice, it refuses `SECTION-DUPLICATE`. On a CRLF file a hand-written section with the same text reads as a different body, so a repeat is refused, never duplicated. After the insert the new heading must be visible exactly once, otherwise `SECTION-WRITE-FAILED`.
- **Reason:** A retried hand write once left two Testing sections. An open fence at the end of the file would hide the new heading, and every retry would add another hidden copy.
- **Proof:** `corehelpers` `TestRequestAppendSectionRepeatIsNoOpAndConflictRefuses` and `TestRequestAppendSectionRefusesBodyThatHidesLaterSections` (case "an open fence already at the end of the file"). `SECTION-DUPLICATE` and the CRLF case have no test yet.

---

**Part 3. Safe writes and REQ numbers**

## Replacing and creating one file

### A replaced file is whole, old or new
- **Rule:** Replacing an existing file writes the new bytes to a hidden temporary file in the same folder, syncs it, and then renames it over the target. A reader sees the complete old file or the complete new file, never a mix. On Windows the swap uses `ReplaceFileW`. On a platform with no atomic replace, the replacement fails and the target is not touched.
- **Reason:** A crash or a reader in the middle of a write must never meet a half-written REQ, version file or config.
- **Proof:** `atomicfile` `TestReplaceExistingPublishesWholeContentsAndPreservesMode`.

### A crash leaves at most a hidden temporary file
- **Rule:** When the process dies during a replacement, the target still holds its old bytes or its new bytes in full. The only possible leftover is a hidden `.<name>.tmp-*` file beside the target. On every reported error the temporary file is removed.
- **Reason:** Recovery after a crash must never need to repair a target, only to delete a stray temporary file.
- **Proof:** none yet.

### A replaced file keeps its mode
- **Rule:** The new file gets the full mode of the old file, including the setuid, setgid and sticky bits. The owner and group are not copied: the new file belongs to the user who runs the command.
- **Reason:** A script must stay executable, and a private file must stay private, after the program rewrites it.
- **Proof:** `atomicfile` `TestReplaceExistingPublishesWholeContentsAndPreservesMode` (mode only). No test pins the owner.

### Only a regular file is replaced
- **Rule:** Replacement refuses a target that is a symlink, a folder or a special file, and writes nothing.
- **Reason:** Writing through a symlink can change a file outside the repository.
- **Proof:** `atomicfile` `TestReplaceExistingRefusesUnsafeAndChangedTargets`.

### A change seen before the swap stops the replacement
- **Rule:** Just before the swap, the program checks that the target is still the same file with the same bytes. If another writer replaced it or edited it in place, the replacement fails and the other writer's bytes stay. A change made after this last check and before the swap cannot be detected.
- **Reason:** The program must not overwrite work that another process wrote while it was preparing its own bytes.
- **Proof:** `atomicfile` `TestReplaceExistingRefusesUnsafeAndChangedTargets` and `TestReplaceExistingDetectsInPlaceContentMutation`.

### Exclusive creation has exactly one winner
- **Rule:** Creating a new file fails when the path already exists. When several callers race for one path, exactly one succeeds. The winner's file gets the full requested mode after its bytes are written. If writing fails, the half-created file is removed.
- **Reason:** Creation is how the program proves it owns a file, so two callers must never both believe they created it.
- **Proof:** `atomicfile` `TestCreateExclusiveAllowsExactlyOneConcurrentReservation` and `TestCreateExclusivePreservesCompleteRequestedMode`.

## Staying inside a folder

### Rooted operations never leave their root folder
- **Rule:** A rename, hard link, folder creation, read or recursive removal that the program runs inside a root folder refuses an absolute path and any path whose parts lead outside the root, for example through a symlink. A root that cannot prove which directory it holds is refused. On the Go 1.24 floor, rename and link check the path first and then call the operating system, so a symlink swapped in between those two steps can still redirect them. Using that gap needs write access inside the root.
- **Reason:** Containment must hold even when a folder in the path is a symlink planted by someone else.
- **Proof:** `rootedfs` `TestRenameStaysInsideTheRoot`, `TestNestedRootsRefuseUnresolvableNames` and `TestMkdirAllCreatesThroughTheRoot`.

### A rooted link never overwrites
- **Rule:** A hard link inside a root fails when the destination name already exists.
- **Reason:** A link is how the program publishes a file without replacing anything that stands there.
- **Proof:** `rootedfs` `TestLinkPublishesExclusively`.

### Recursive removal stays in the folder it listed
- **Rule:** Recursive removal removes symlinks and never follows them. It checks that the folder it opened is the folder it inspected, lists the children through that open folder, and removes them through it. A folder swapped for a symlink after the listing cannot send the removal into another folder.
- **Reason:** Repository containment alone still allows deleting unrelated files inside the repository.
- **Proof:** `rootedfs` `TestRemoveAllKeepsEnumeratedDirectoryBound`.

## Git transactions

### A Git transaction runs only at the worktree root
- **Rule:** A writing transaction needs a Git repository. The root it is given must be the same directory as the Git worktree root. A symlink to that directory is accepted, and a subfolder is refused. Outside Git the transaction fails with `not_git_repository` and writes nothing.
- **Reason:** Rollback restores from Git and compares paths against Git, so it needs the one real root.
- **Proof:** `gittransaction` `TestMutationRequiresGit` and `TestTransactionRootsMustMatchGitWorktreePhysicalIdentity`.

### Targets are exact repository paths
- **Rule:** The caller declares every target as a repository-relative path. An empty path, an absolute path, a path that climbs above the root, or the root itself is refused. A target that already exists must be a regular file. At least one target is required.
- **Reason:** A transaction can only promise rollback for paths it knows exactly before it starts.
- **Proof:** none yet.

### Every guard runs before the first write
- **Rule:** Before writing, the transaction checks the root, targets and dirt rules. Commit mode also requires a non-blank message and checks for staged changes at its declared paths. A dry run performs the target checks without writing. Combining dry-run and commit modes is refused. A command that claims directories before its transaction checks its commit preconditions before creating those directories.
- **Reason:** A guard that runs after the first write can refuse the transaction and still leave files behind.
- **Proof:** `gittransaction` `TestDryRunDoesNotMutateAndCannotCommit`, `TestCommitPreservesStagedDeletionAtUntrackedOptIn` and `TestPublicTargetPreflightReportsOnlyTheDirtyExactGroup`. See also `toolboxcommands` `TestArchitectureMergeLeavesNoReportDirectories`.

### A target with uncommitted work is refused, other dirt is allowed
- **Rule:** A target that has uncommitted changes, or that exists untracked, is refused as `dirty_target` and nothing runs. Uncommitted changes in other paths do not stop the transaction and are never touched. A Git warning printed on stderr does not count as dirt.
- **Reason:** The transaction must never overwrite or commit the user's own work, and it must not block on work it does not touch.
- **Proof:** `gittransaction` `TestDirtyTargetIsRefusedButUnrelatedDirtIsAllowed` and `TestGitStderrWarningIsNotReadAsTargetDirt`.

### Three narrow opt-ins accept existing bytes
- **Rule:** A caller may name targets for exactly one of three opt-ins. An existing untracked target must exist as a regular file, and its bytes and mode are saved for rollback. A private untracked target may be absent or Git-ignored, takes part in rollback, and is never staged or committed. An existing dirty target must be tracked, must not be staged, and must really be dirty. Its exact old bytes, mode, or absence are restored on rollback. Committing the new bytes of a dirty target needs a second, explicit permission. Each opt-in path must also be a declared target, and one path cannot use two opt-ins.
- **Reason:** Some durable files are untracked on purpose, and some commands own unstaged bytes they produced, but no caller may silently take in other dirty bytes.
- **Proof:** `gittransaction` `TestExecuteTransactionExistingUntrackedTargetsRequireOptInAndRestoreBytes`, `TestPrivateUntrackedTargetsAreObservedRolledBackAndNeverCommitted`, `TestExistingDirtyTargetOptInRestoresExactPreimageAndRefusesStagedInput` and `TestDirtyTargetPostimageCommitIsExplicitAndPreservesUnrelatedWork`.

### Every change must be recorded
- **Rule:** The writing code must record each target it touches and each path it creates. A changed target that was not recorded, or a new path that was not recorded as created, fails the transaction and rolls it back.
- **Reason:** The result must describe every change on disk, and rollback can only undo what it knows about.
- **Proof:** `gittransaction` `TestAnUnrecordedCreationIsRolledBackRatherThanReportedAsSuccess`.

### A commit holds exactly the changed targets
- **Rule:** Commit mode stages and commits only changed, committable targets. Private files stay out of the commit. The resulting commit must contain exactly the planned paths. Their index entries must match the commit, including edits made by a formatter hook. Another session’s staged changes at other paths stay staged.
- **Reason:** Unrelated staged work must never ride along in a do-work commit.
- **Proof:** `gittransaction` `TestTransactionLeavesFileStagedDuringMutation`, `TestFormatterHookKeepsOwnedIndexInSync`, `TestSuccessfulCommitLandsExactlyTheDeclaredTargets` and `TestExistingUntrackedMoveCommitStagesOnlyTheDestination`.

### A failure before the commit restores every target
- **Rule:** When the writing step or the commit fails, rollback restores each tracked target from `HEAD`, restores opted-in targets to their exact saved bytes and mode, unstages what the transaction staged, and removes what it created. Unrelated changes and unrelated staged work stay as they were.
- **Reason:** A failed command must leave the repository as it found it.
- **Proof:** `gittransaction` `TestPreCommitFailureRestoresTrackedAndRemovesOnlyCreatedTargets`, `TestExecuteTransactionExistingUntrackedRollbackPreservesCompleteMode`, `TestDirtyDeletedTargetCommitFailureRestoresTheExactDeletedPreimage`, `TestUnrelatedStagedWorkDoesNotBreakRollback` and `TestRefusedCommitRollsBackAndReportsCommitFailed`.

### Rollback removes only what this run created
- **Rule:** A file counts as created by this run only after its creation succeeded, and the run binds it by file identity and content digest. Rollback removes a created file only while that same object still stands there. An object another writer put there instead is kept and reported, and a path that is already empty needs nothing. A created folder is removed only when it is the same folder and empty, deepest first. Rollback never deletes recursively.
- **Reason:** Undoing a failed command must never delete another process's work that took the same name.
- **Proof:** `gittransaction` `TestCreatedTargetRollbackPreservesAnotherWritersReplacement`, `TestCreatedTargetSwapFailsTheNextRecorderCall`, `TestCreatedTargetRepublishedByRenameIsStillRolledBack`, `TestCreatedTargetRemovedByTheTransactionRollsBackCleanly`, `TestRollbackRemovesOnlyRecordedCreatedDirectoriesDeepestFirst`, `TestIncompleteRollbackReportsRiskWithoutRecursiveDeletion`, `TestPrivateRollbackPreservesReplacementPublishedByAnotherWriter` and `TestRemediationTrackedRollbackPreservesConcurrentReplacement`.

### A transaction reports one of five outcomes
- **Rule:** A transaction ends as success, refused (a guard said no and nothing changed), failure (invalid input and nothing was attempted), rolled back (the write failed and rollback finished), or risk (rollback could not finish, or a commit landed but could not be verified). The exit code for each outcome is a command-runtime rule.
- **Reason:** A caller must be able to tell "nothing happened" from "something happened and was undone" from "a person must look now".
- **Proof:** `gittransaction` `TestPreCommitFailureRestoresTrackedAndRemovesOnlyCreatedTargets` (rolled back) and `TestIncompleteRollbackReportsRiskWithoutRecursiveDeletion` (risk).

### A landed commit is never undone
- **Rule:** A failed post-commit check reports `committed_state_risk`. A known commit ID gives the recovery command `git revert <commit>`. If Git fails and HEAD changes, the transaction stops rollback. When it cannot identify its own commit, it reports uncertainty and omits the revert command.
- **Reason:** Rolling back the worktree after a real commit would call committed bytes an old state and hide the commit.
- **Proof:** `gittransaction` `TestCommitContainsOnlyChangedTargetsAndPostCommitFailureReportsRevert` and `TestCancelledCommitThatLandsReportsCommittedRisk`.

### Cancellation stops Git and its hooks, never the cleanup
- **Rule:** Cancelling a transaction stops the running Git command together with every process its hooks started, and waits until they are gone. Rollback still runs to the end after a cancellation.
- **Reason:** A hook process left running could finish a commit after the command already reported a rollback.
- **Proof:** `gittransaction` `TestCancelledCommitKillsTermDeafHookBeforeReturning` and `TestCancelledCommitThatLandsReportsCommittedRisk`.

### An exact-path commit commits only the named changed paths
- **Rule:** An exact-path commit requires a non-blank message and at least one named path with a pending change. The named paths must have no staged changes at entry so rollback can unstage them. Only changed named paths enter the commit. Unrelated staged and unstaged work stays in place.
- **Reason:** A command that wrote its own bytes earlier still needs a commit that cannot pick up anything else.
- **Proof:** `gittransaction` `TestCommitExactPathsLeavesUnrelatedWorktreeChangesUntouched`, `TestCommitExactPathsPreservesPartiallyStagedTarget` and `TestFormatterHookKeepsOwnedIndexInSync`.

### Each failure becomes one complete finding
- **Rule:** A failed transaction produces one finding. Its code is `GIT-` plus the failure kind in capitals, for example `GIT-DIRTY-TARGET`. It also carries a severity, a fixability, a stop reason, the affected paths, a next argv that names the running command and holds no placeholder, and a verification argv. When no exact next command exists (outside a Git repository the program cannot know which repository was meant), the next argv is empty and the stop reason says what to do. A kind with no template produces `GIT-UNMAPPED-FAILURE`. After a finished rollback the result lists no changes. Otherwise each change is listed as created or modified, with "left in the worktree" or "committed in <commit>".
- **Reason:** A reader or an agent must be able to act on a failure without reading Go code, and the change list must describe the disk as it is now.
- **Proof:** `gittransaction` `TestFindingCodeIsDerivedFromTheFailureKind`, `TestEveryDeclaredFailureKindProducesACompleteFinding`, `TestUnmappedFailureKindFailsLoudly`, `TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders`, `TestSuccessfulTransactionCarriesTruthfulChangeKinds` and `TestCompletedRollbackReportsNoSurvivingChanges`.

## Managed sections in project files

The install-level rules for the managed Just and `CLAUDE.md` sections live in [suite-update](suite-update.md#bytes-outside-the-markers-are-kept) and [reserved recipe names](suite-update.md#reserved-recipe-names-are-not-taken-from-the-project). The rules below are for the shared `replace-section` command (launcher `tools/replace-text-section.sh`) that both use.

### replace-section changes only the marked span
- **Rule:** `replace-section` replaces the one span between the begin marker and the end marker, end marker line included. When the target has no markers, it appends the section: no separator after an empty file or a blank line, one newline after a line end, and a blank line otherwise. Every byte and the file mode outside the span stay. When the result equals the target byte for byte, nothing is written. A write uses a temporary file beside the target and one rename, and leaves no temporary file behind. Unlike the shared file replacement, it does not check for a writer that changed the target during the command.
- **Reason:** Projects keep their own recipes and instructions around the managed section, and a second run must change nothing.
- **Proof:** `managedsection` `TestReplaceSectionPreservesSurroundingBytesAndTargetMode`, `TestAppendChoosesTheSeparatorFromTheTargetTail`, `TestSecondRunLeavesTheTargetUntouched` and `TestAtomicReplaceLeavesNoTemporaryBesideTheTarget`; shell check "replace-text-section is not byte-idempotent on repeated execution".

### A missing target is created from a complete template
- **Rule:** When the target does not exist, `--template-file` is required. The template must contain the supplied section exactly once, and the new file is the template with the template's full mode.
- **Reason:** A new Justfile needs the project's surrounding lines, not only the managed recipes.
- **Proof:** `managedsection` `TestCreateFromTemplatePreservesTheTemplateMode`; shell check "replace-text-section did not create an absent target from the complete supplied template".

### Markers must form one clean pair
- **Rule:** A file with markers must hold exactly one begin marker and one end marker, begin first. The section file must hold only the complete section and end with a newline. A marker line matches with an LF, CRLF or bare CR line end. A byte-order mark before the begin marker breaks the pair. Every refusal writes nothing.
- **Reason:** A broken or doubled pair means the program cannot know which bytes it owns.
- **Proof:** `managedsection` `TestRefusalsCarryTheirCurrentDiagnosticVerbatim`, `TestSectionFileMustBeExactlyOneNewlineTerminatedSection`, `TestMarkerBodyStripsEveryTrailingCarriageReturnAndNewline`, `TestLineSplittingMatchesPythonBytesSplitlines` and `TestInvalidInputsAreRefusedBeforeAnyWrite`.

### Section files never write through symlinks
- **Rule:** `replace-section` refuses a target, section file or template file that is a symlink, a dangling symlink included, or that is not a regular file.
- **Reason:** A link could send the write to a file outside the project.
- **Proof:** `managedsection` `TestSymlinkedTargetIsRefusedWithoutFollowingTheLink` and `TestDanglingSymlinkTargetIsRefusedRatherThanCreated`.

### Other marker pairs are allowed
- **Rule:** `--begin-marker` and `--end-marker` replace the default Just markers. Both must be given together, each must be one line, and they must differ.
- **Reason:** The same replacer owns the HTML-comment section in a project's Markdown agent instructions.
- **Proof:** `managedsection` `TestCustomMarkersRetargetTheManagedSpan` and `TestInvalidInputsAreRefusedBeforeAnyWrite`.

### Recipe collisions are a refusal, bad input is a failure
- **Rule:** With `--reject-recipe-collisions`, a Just recipe or alias outside the span that has a name the section defines stops the command as refused, and the finding names every colliding name in sorted order. Names inside the span do not collide. A section that defines no recipe at all is invalid input. Every other problem is a failure.
- **Reason:** A collision is fixed by renaming a project recipe, while a malformed input is fixed by the caller.
- **Proof:** `managedsection` `TestReservedRecipeCollisionNamesEverySortedCollidingDefinition`, `TestReservedNamesInsideTheManagedSpanAreNotCollisions` and `TestJustDefinitionScannerClassifiesEveryLiteralForm`.

## Markdown links to moved files

### One link model decides what can be rewritten
- **Rule:** A rewritable link is the text between `](` and `)`, cut at the first space or tab. It is either a path that contains `/`, read relative to the linking file's folder, or a first-party GitHub blob URL. The first-party prefix is `https://github.com/<owner>/<repo>/blob/main/`, taken from the `origin` remote, and it is empty when `origin` is not on GitHub. A bare file name, a link to another host or another repository, and a path in prose are never rewritten.
- **Reason:** The scan that finds links and the rewriter must agree, and a consumer project must never rewrite links to the upstream skill repository.
- **Proof:** `markdownlinks` `TestRewriteTargetsRepointsRelativeAndBlobLinks` and `TestBlobPrefixFromOriginRemote`; `cleanup` `TestDocumentationLinkRewritePreservesAnchorAndBareMention`.

### A rewritten link keeps its form and anchor
- **Rule:** A relative link stays relative to its own file, and a blob link stays a blob link. The link keeps its own `#anchor`, unless the move destination brings its own anchor, which then replaces it.
- **Reason:** A reader's link must still land on the same section after the record moves.
- **Proof:** `markdownlinks` `TestRewriteTargetsRepointsRelativeAndBlobLinks`.

### A move and its link updates land in one commit
- **Rule:** Every command that moves a tracked record rewrites the links that name it in every tracked Markdown file outside `do-work/`, in the same commit. Files under `do-work/` are never edited by this rewrite, and a symlinked document is skipped. When a document to rewrite has uncommitted changes that the caller does not accept, the move is refused with `LINK-REWRITE-BLOCKED` and names each such document. Outside a Git worktree nothing is rewritten.
- **Reason:** A link must never point at a file that moved, and the rewrite must never mix with the user's own edits.
- **Proof:** `requeststate` `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit` and `TestURClosureRefusesWhenALinkingDocumentIsDirty`; `publication` `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty`.

## Shared helpers

### Versions compare strictly
- **Rule:** The shared version reader accepts only a bare `major.minor.patch` version: three parts of ASCII digits only, no sign, no leading zero, no `v` prefix, no pre-release or build suffix. Comparison is by number. A version it cannot read is reported as unreadable, never as equal.
- **Reason:** A release guard must not be talked into passing by a version it could not read.
- **Proof:** `sharedprimitives` `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly`, `TestCompareSemanticVersionsUsesTheStandardOrientation` and `TestCompareSemanticVersionsReportsUnparseableInputInsteadOfScoringItEqual`.

## Retirement plans

### Standalone retirement owns one archived record

- **Rule:** Retirement discovers archived REQs outside parent groups, including legacy storage, and applies the same status, completion-date, age, dependency, identity, committed-state and reference checks as parent members. Supported cleanup repairs can satisfy these checks; retirement does not infer metadata. An explicit parent reference or physical parent-folder membership holds the record under that ownership even when the parent is missing or ambiguous. Numeric aliases compare as one identity while deletion and lookup retain the exact observed paths. Within the archive an eligible standalone candidate owns only its file, preserves sibling evidence and writes only the existing REQ lookup row. Parent and standalone candidates share the atomic transaction, fresh-plan check, rollback and Git recovery.
- **Reason:** Older parentless work can leave the working tree without inventing parents, bypassing safeguards or deleting neighboring evidence.
- **Proof:** `cleanup` `TestRetireStandaloneDryRunIgnoresCoverage`, `TestRetireStandaloneSharesMemberSafeguards`, `TestRetireStandaloneNeverEscapesParentOwnership`, `TestRetireAmbiguousParentDirectoryWithoutInput`, `TestRetireStandaloneTransactionGuards` and `TestRetireMixedAliasesPreservePhysicalPaths`.

### Retirement includes only approved, recoverable deliverables

- **Rule:** Cleanup lists old entries directly under `do-work/deliverables/` without deleting them. Each entry must name at least one request, unchanged for 14 days across the entire entry. Each ID must resolve to one archived or retired request that completed, was cancelled or failed. A checkpoint claim or open mention protects the entry.
- **Rule:** Retire previews the path and bytes for each entry whose owners retire together or have already retired, with at least one retiring now. It keeps entries with local changes, untracked files or outside references and explains why. A held deliverable does not hold its owner. The action requires approval of the preview. The CLI checks the supplied preview identity and rechecks the plan before removing exact files in the same commit as the archived requests.
- **Reason:** Old files can include finished products. A single revert must restore both the request records and their tracked deliverables.
- **Proof:** `TestCleanupListsOldDeliverablesWithoutSweepingThem`, `TestCleanupProtectsDeliverablesWithOpenOrUncertainOwners`, `TestRetireDeliverablesPreviewCommitAndRevert`, `TestRetireDeliverableHoldsDoNotBlockRequests` and `TestRetireDeliverablesRefuseChangedPlanAndRollback`.

### Retirement counts include held records

- **Rule:** Every successfully planned retirement reports parent groups, standalone candidates, distinct member work items, eligible candidates and held candidates, including runs with no eligible candidates. A standalone candidate is an archived file outside discovered parent groups; unresolved ownership can hold it. Count held-folder members before excluding their groups from evaluation.
- **Reason:** A preview must account for old records and show remaining work even when nothing can be removed.
- **Proof:** `cleanup` `TestRetireStandaloneSharesMemberSafeguards`, `TestRetireStandaloneNeverEscapesParentOwnership` and `TestRetireMixedSummaryKeepsCandidateKinds`.

### Retirement uses completion age

- **Rule:** A candidate can be eligible when all member REQs are finished, the newest completion is older than the cutoff, and the candidate clears the existing ownership, identity, dependency, committed-state, hold-folder and asset-link checks. The preview reports the candidate's age and affected work items.
- **Reason:** Git history keeps finished work readable after retirement.
- **Proof:** `cleanup` `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder`, `TestRetireDryRunIgnoresMissingOrInvalidAreaMap` and `TestRetireAgeHoldPreventsPlanningAndCommit`.

### Retire warns about archive path mentions

- **Rule:** When a tracked non-Markdown file outside `do-work/` names an eligible candidate's archive boundary, member path or member filename, the retirement plan lists that file under `RETIRE-WARN-CODE-REFERENCE` for the candidate. Show the warning before asking for approval. An embedded Markdown reference into the deletion boundary still holds the candidate.
- **Reason:** A mention may be historical text or a live input. The warning lets the user check the references, and the project's tests after the commit can catch a missing live input.
- **Proof:** `cleanup` `TestRetireDryRunWarnsAboutArchivePathMentions` and `TestRetireHoldsURForEveryUnsafeCondition` (embedded image).

---

## REQ numbers and reservation markers

The core program has no command that reserves a number ahead of time. The rules below say how `capture` chooses a number, and how the core program writes, reads and removes markers. A new number for capture comes only from the `capture-files` transaction (or `defer-gate` for a repair REQ).

### The next number is one past every number in use
- **Rule:** `capture` proposes one more than the highest REQ number found in `do-work/queue/`, `do-work/working/`, the whole `do-work/archive/` tree, `do-work/archive/retired.md` and the existing markers. Lower gaps stay empty, and an empty tree starts at 1. The scan writes nothing. The transaction then checks the number again and refuses one that is taken.
- **Reason:** A number any record still claims must never be issued twice, and a gap is safer than handing out an abandoned number again.
- **Proof:** the scan is a step in `skills/do-work/actions/capture.md` with no test. `publication` `TestCaptureRefusesNumberHeldByRequestWithoutMarker` and `TestCaptureRefusesRetiredRequestNumber` pin the refusal.

### Core writes one canonical marker inside the capture transaction
- **Rule:** A new REQ's marker is written only by the `capture-files` or `defer-gate` transaction that writes the REQ, in the same transaction. Its path is `do-work/.req-reservations/REQ-NNN` with the stored REQ id's spelling (at least three digits). Its content is the REQ id and a newline, with mode `0644`. A manifest that names any other marker path is refused.
- **Reason:** The marker and its REQ must appear together or not at all, and one spelling per number keeps the reaper and the readers simple.
- **Proof:** `publication` `TestCaptureRefusesFixedSixReservationManifestPath`.

### Exactly one of two racing captures gets the number
- **Rule:** The marker is created with exclusive create. When several captures planned the same number, one succeeds. Every other capture fails and rolls back only its own files. A marker folder that is a symlink refuses the capture, and nothing is written through it.
- **Reason:** Concurrent captures must not share a number, and no global lock is needed for that.
- **Proof:** `publication` `TestConcurrentCapturesOfOneNumberPublishExactlyOne` and `TestCaptureRefusesSymlinkedReservationDirectory`.

### Any spelling of a number blocks a new capture or repair
- **Rule:** Before it writes, the transaction looks for an existing marker of the same number. A name of `REQ-` plus only digits counts at any width, so `REQ-000482` and `REQ-482` are one number. A name with extra text, or with spaces around it, does not count. Any existing marker for the number refuses the capture or the new repair as a collision. A number that an existing REQ file holds (in any folder, by filename or frontmatter id) or that `do-work/archive/retired.md` lists is refused the same way, even after its marker is gone.
- **Reason:** Old six-digit markers still hold their numbers until they drain, and a filename must never be trimmed into a claim it does not make.
- **Proof:** `publication` `TestCaptureLegacyReservationAliasBlocksCanonicalCreate`, `TestCaptureRefusesNumberWithExistingMarker`, `TestCaptureIgnoresWhitespaceWrappedReservationLikeNames`, `TestCaptureRefusesNumberHeldByRequestWithoutMarker`, `TestCaptureRefusesRetiredRequestNumber`, `TestCaptureRefusesWhenRetiredListUnreadable`, `TestCaptureAllowsAddendumAndFoldForHeldNumber` and `TestDeferGateLegacyReservationAliasBlocksCreate`.

### Markers are read only as regular files in a real folder
- **Rule:** The core program reads a marker only when `do-work/.req-reservations` is a real folder and the marker is a regular file. A symlinked folder or marker, or a folder or marker swapped during the read, fails the read.
- **Reason:** A planted link must not decide which number a REQ owns.
- **Proof:** `publication` `TestDeferGateFoldRefusesSymlinkReservationMarker` and `TestDeferGateFoldRefusesReservationIdentitySwapBeforeOpen`.

### The reaper removes a marker only with Git proof
- **Rule:** `cleanup-req-reservations`, also run by the SessionStart hook, removes a marker when the committed `HEAD` tree holds a REQ file with that number anywhere under `do-work/queue/`, `do-work/working/` or `do-work/archive/`, or when the marker is at least 48 hours old. Every spelling of a committed number is removed. When Git cannot read `HEAD` (outside Git, an unborn repository, Git missing), every marker stays, even an old one, and the result carries the warning `RESERVATION-GIT-AUTHORITY-UNAVAILABLE`. An uncommitted REQ file is not proof.
- **Reason:** A marker protects a capture in flight, so it may only go once the REQ is safely committed or clearly abandoned.
- **Proof:** `corehelpers` `TestReservationCleanupReapsCanonicalAndLegacyAliasesForCommittedRequest`, `TestReservationCleanupRemovesOldAndPreservesFresh`, `TestReservationCleanupRequiresCommittedRequestInGitRepository`, `TestReservationCleanupDoesNotTrustUncommittedRequestInUnbornGitRepository`, `TestReservationCleanupPreservesEveryMarkerWhenGitIsUnavailable`, `TestReservationCleanupPreservesStaleMarkerOutsideGit` and `TestReservationCleanupPreservesStaleMarkerInUnbornRepository`; shell cases `cleanup-req-reservations redundant-marker case`, `cleanup-req-reservations uncommitted-capture case`, `cleanup-req-reservations committed-capture case`, `cleanup-req-reservations in-flight-marker case` and `cleanup-req-reservations timeout-marker case` in `prescribed-shell-cases/cleanup-req-reservations.sh`.

### The reaper refuses an unsafe store and rechecks before each removal
- **Rule:** When `do-work/` or `do-work/.req-reservations` is a symlink or not a folder, the reaper refuses with `RESERVATION-ROOT-UNSAFE` and removes nothing. A folder swapped while it is opened gives `RESERVATION-ROOT-RACED`. A name that is not `REQ-` plus a positive number is kept and reported as `RESERVATION-MALFORMED`. A symlink or other non-regular entry is kept. Just before each removal the reaper checks again that the marker is the same file, that Git still proves authority, and that the marker is still eligible.
- **Reason:** The hook runs unattended at every session start, so it must never delete through a link or delete a marker that changed under it.
- **Proof:** `corehelpers` `TestReservationCleanupRevalidatesFinalEligibility` and `TestReservationCleanupPreservesReservationLikeSuffixJunk`; shell cases `cleanup-req-reservations symlinked-directory case` and `cleanup-req-reservations redundant-marker case` (the symlinked marker is kept).

### The reaper is quiet and never stages
- **Rule:** The reaper only deletes marker files in the worktree. It never stages or commits, so `recover` treats a deleted marker as tidying and starts normally. A missing marker folder is success with no output. `--dry-run` reports each marker as "would remove" and deletes nothing. A failed removal is a warning, not a stop. The SessionStart hook prints one line with the count and asks the user to commit the deletions. The compatibility launcher prints one line only when it removed markers, and it exits 0 even when the store is refused.
- **Reason:** Session start must never block on marker housekeeping.
- **Proof:** `corehelpers` `TestReservationCleanupDryRunPreservesEligibleMarker`; `finalization` `TestRecoverFinalizationIgnoresNotesNoRequestRecordOwns` (case "do-work's own leftovers"); shell cases `cleanup-req-reservations missing-directory case`, `cleanup-req-reservations in-flight-marker case` and `cleanup-req-reservations symlinked-directory case`.

### archive-collision lists archived copies of one REQ id
- **Rule:** `archive-collision REQ-NNN` lists every Markdown file under `do-work/archive/`, at any depth, named exactly `REQ-NNN.md` or `REQ-NNN-…md` with the spelling given. It prints the paths sorted, one per line, and ends with findings (exit 1) when it found any. It prints nothing and succeeds when there is no match or no archive. It skips `assets/` folders and does not follow folder symlinks. An archive that exists but cannot be read, or is not a folder, is a failure. An argument that is not `REQ-` plus digits is a usage failure.
- **Reason:** A queue REQ whose id is already archived must be held, not run a second time.
- **Proof:** `corehelpers` `TestArchiveCollisionFindsNestedRequestsWithoutFollowingDirectoryLinks`, `TestArchiveCollisionDistinguishesMissingArchiveFromUnreadableArchive` and `TestArchiveCollisionSkipsAssetsFolders`.

## Exact-path Git helpers

### add-local-git-exclude writes only Git's private exclude file
- **Rule:** `add-local-git-exclude --probe-path P [--pattern X]` appends one line to the exclude file that `git rev-parse --git-path info/exclude` names, so it works in linked worktrees. It never edits `.gitignore`. The default pattern is `**/P`. It writes nothing when Git already ignores the probe path or when the exact pattern line is already there. A path or pattern with a newline is refused. Outside Git it succeeds with a warning and writes nothing. `--dry-run` checks everything and writes nothing.
- **Reason:** Transient local files must stay out of commits without changing the project's shared ignore rules.
- **Proof:** `corehelpers` `TestMutatingGitHelpersDryRunLeavesIndexAndExcludeUnchanged`; shell case `add-local-git-exclude subdirectory case` in `prescribed-shell-cases/add-local-git-exclude.sh`.

### stage-exact-deletion stages one exact deletion
- **Rule:** `stage-exact-deletion --path P` stages the deletion of one tracked path, read as a literal path and never as a pathspec pattern. When the index already holds exactly that deletion, it succeeds without changing the index. Before staging, it checks that the path is exactly one unstaged tracked deletion, and refuses with the index unchanged otherwise. It stages with `git rm --cached` on that one path, which removes only the index entry and never stages file content. After staging it checks that the index holds exactly one deletion of that path. `--dry-run` checks that the path is exactly one unstaged tracked deletion and leaves the index unchanged.
- **Reason:** The commit action stages deletions of protected paths, so no other path and no file content may enter the index with them.
- **Proof:** `corehelpers` `TestStageExactDeletionStagesOnlyNamedPath`, `TestStageExactDeletionRefusesModifiedFile`, `TestStageExactDeletionRefusesTrackedDirectory`, `TestStageExactDeletionRefusalLeavesIndexBytesUnchanged` and `TestMutatingGitHelpersDryRunLeavesIndexAndExcludeUnchanged`; shell cases `stage-exact-deletion pathological-name case` and `stage-exact-deletion literal-pathspec case` in `prescribed-shell-cases/stage-exact-deletion.sh`.

---

**Part 4. doctor and the timestamp helpers**

## Running doctor

### blanked-req-scan is another name for doctor
- **Rule:** `blanked-req-scan` (and its launcher `tools/checks/blanked-req-scan.sh`) runs exactly the `doctor` diagnosis and reports every doctor finding. It takes the same options as `doctor`, so `--restore` fails with `DOCTOR-USAGE` and exit 2. Restoring a blanked record is `cleanup --restore-blanked <path>` (the cleanup action's Pass 6).
- **Reason:** One authority detects damaged records. Restoring overwrites a file, so it lives in cleanup behind the exact path the user approved (REQ-410, the doctor build, decision D-01).
- **Proof:** `doctor` `TestDoctorOptionGrammarKeepsMutationIntentExplicit` (the shared option grammar). The other name itself: none yet.

### Diagnosis never writes
- **Rule:** A plain `doctor` run changes no file, no finalization journal, no index and no commit. Only `doctor --repair-timestamps` writes. Doctor never restores a blanked record. It only names the exact `cleanup --restore-blanked <path>` command.
- **Reason:** Forensics must be safe to run at any time, and restoring a blanked record overwrites the file, so it needs the user's exact consent.
- **Proof:** `doctor` `TestDoctorCommandIsRegisteredAndDefaultRunIsReadOnly` (runs only with `DO_WORK_HEAVY_TESTS=1`), `TestTimestampAuditUsesEffectiveTopLevelFieldAndRefusesUnsupportedRepairShapes` and `TestScanRepositoryReportsFinalizationTailsWithoutCommittedBlankCommitFalsePositive`.

### The option grammar keeps writing explicit
- **Rule:** `doctor` accepts only `--repair-timestamps`, `--dry-run` and `--commit`. `--dry-run` and `--commit` are valid only with `--repair-timestamps`, and never together. Any other option fails with `DOCTOR-USAGE` and exit 2.
- **Reason:** A flag must never suggest that a plain diagnosis repaired something.
- **Proof:** `doctor` `TestDoctorOptionGrammarKeepsMutationIntentExplicit`.

### Exit codes tell a finished diagnosis from a broken run
- **Rule:** Exit 0 means clean. Exit 1 means the diagnosis finished with findings or safe refusals. Exit 2 means a usage error, a repository discovery failure, or an uncommitted repair whose rescan failed. Exit 3 means a repair rolled back. Exit 4 means a committed repair could not be verified.
- **Reason:** The forensics action reports exit 1 as findings and stops only on 2 to 4.
- **Proof:** `doctor` `TestCommittedRepairRediscoveryFailureReturnsRiskAndExactRevert` (exit 4) and `TestScanRepositoryTreatsIncompleteInspectionAsFinding` (not clean).

### An incomplete inspection is never clean
- **Rule:** A file or folder that discovery could not read becomes a `DOCTOR-INSPECTION-WARNING` finding. A warning that a damaged-record or invalid-status finding already covers is not repeated. In a folder with no Git history, doctor runs the file checks, skips the Git checks, and lists `GIT-DIVERGENCE-NOT-APPLICABLE` as skipped work.
- **Reason:** A clean answer is only true when every part was really inspected.
- **Proof:** `doctor` `TestScanRepositoryTreatsIncompleteInspectionAsFinding` and `TestManualFindingsKeepPathsAvoidDuplicateStatusAndAdvanceInspection`. The no-Git skip: none yet.

### Every finding says what to do next
- **Rule:** Each finding carries a code, a severity (`error`, `warning` or `info`), the affected ids and paths, the evidence, a fixability (`manual`, `automatic` or `refused`), the reason automation stopped, a next command and a verification command. A manual finding with paths never points back at plain `doctor`. Its next command is `git log --full-history -- <paths>`. Findings are sorted by first path, then by code. Text and `--format json` output render the same findings.
- **Reason:** A caller acts on the typed fields and never has to rescan or parse prose.
- **Proof:** `doctor` `TestManualFindingsKeepPathsAvoidDuplicateStatusAndAdvanceInspection`, `TestForensicsActionDelegatesMechanicalChecksOnlyToDoctor` and `TestDoctorTextAndJSONRenderFromTheSameFindingResult`.

## Cleanup historical metadata

### The agent supplies supported inferences; cleanup owns the repair

- **Rule:** `cleanup --metadata-repairs <file>` takes a transient JSON array of exact archive paths, original SHA256 digests, proposed historical scalar fields and evidence. The agent may infer missing identity, ownership, stopped status, creation/completion dates or commit provenance from contents, related records and Git. A supported completion day is sufficient; the code never guesses a Git timestamp. Existing values and every original body byte are preserved. Only genuinely missing frontmatter is initialized; malformed, unclosed and blanked records remain held for inspection/restoration. Preview and apply output retain the fields and evidence. Material unresolved ownership, completion or eligibility choices remain agent-held and are explained to the user.
- **Reason:** Older records can contain sufficient history without modern frontmatter. Requiring exact timestamps strands them; replacing valid history with guesses destroys evidence.
- **Proof:** `cleanup` `TestMetadataRepairLegacyCommandPreservesBodyAndPreviewsEvidence`, `TestMetadataRepairPreservesValidFieldsAndRejectsDamage` and `TestMetadataRepairArchivedInputPreservesVerbatimRequest`. The shipped [cleanup procedure](../../skills/do-work/actions/cleanup.md#historical-metadata-repair) supplies the judgment workflow and input example.

### A repaired member moves with its guarded metadata

- **Rule:** Cleanup consolidates explicitly parented misplaced archived members, including legacy storage, into their existing UR folder. Standalone records get no invented parent. Hold paths, ambiguous canonical REQ/UR identity, missing or active parents, collisions and dirty-path protections remain effective. Repair bytes are attached to the existing move group and link-repoint operation; original preimages are verified at apply. Refused moves leave the original record unchanged, and failed transactions roll back repairs and moves together. Installation and hooks never perform archive inference. Retirement requires preview, approval and Git recovery; needed linked evidence is preserved in existing repository documentation before removal.
- **Reason:** Editing the record before moving it can leave an inferred ownership change behind when the destination refuses the move.
- **Proof:** `cleanup` `TestBuildPlanConsolidatesExplicitLegacyMember`, `TestMetadataRepairOwnershipHoldsLeaveOriginalBytes` and `TestMetadataRepairMoveStaleDestinationAndRollback`.

## Record health checks

### Id collisions name every claiming path
- **Rule:** When more than one file claims one REQ id, by file name or by frontmatter, doctor reports `REQUEST-ID-COLLISION` as an error with every claiming path.
- **Reason:** Only a person can choose which record is the real one.
- **Proof:** `doctor` `TestScanRepositoryClassifiesCombinedCleanBlankTimestampAndCollisionFixture`.

### A damaged record points at its recovery
- **Rule:** A REQ or UR file that cannot be parsed (for example 0 bytes, or frontmatter gone) is a `BLANKED-RECORD` error. When Git history holds earlier content, the finding names the source commit and byte count, its fixability is `refused`, and its next command is `do-work-cli cleanup --restore-blanked <path>`. When history has nothing, the finding says so and stays manual.
- **Reason:** The lost content lives only in Git objects, and restoring it overwrites the file.
- **Proof:** `doctor` `TestScanRepositoryClassifiesCombinedCleanBlankTimestampAndCollisionFixture` (finding present). The two next-command branches: none yet.

### Misplaced and unknown records are reported
- **Rule:** A REQ file outside `queue/`, `working/` and `archive/` is a `STRAY-REQUEST` warning. A status outside the schema words is one `INVALID-STATUS` warning. A REQ with a terminal status still in `queue/` or `working/` is a `STRANDED-TERMINAL-REQUEST` warning. An active UR with no unresolved member REQ is an `ORPHANED-USER-REQUEST` warning. The last two are `automatic`, with next command `do-work-cli cleanup` and verification `do-work-cli cleanup --dry-run`.
- **Reason:** Cleanup can move finished work safely. Stray files and unknown statuses need a person.
- **Proof:** `doctor` `TestManualFindingsKeepPathsAvoidDuplicateStatusAndAdvanceInspection` (invalid status) and `TestStuckWorkSkipsTerminalAndRecentlyModifiedClaims` (stranded in `working/`). Stray and orphaned: none yet.

### Retired ids stay silent
- **Rule:** Doctor never names an id listed as retired in an archive retired list, even when a queued REQ depends on it.
- **Reason:** A retired id is resolved work, so a warning about it would be false.
- **Proof:** `doctor` `TestDoctorStaysSilentForRetiredIDs`.

## Work state checks

### Stuck work means a claim with no recent activity
- **Rule:** A REQ in `working/` that is not terminal and whose file changed more than one hour ago is `STUCK-WORK` when `claimed_at` is missing, unparseable, or more than one hour old. It is a warning, and an error when the claim is more than 24 hours old. The evidence holds the claim age, title, route and last `##` heading. The next command is `git log --full-history -- <path>`.
- **Reason:** A recently edited file is probably still active, and a terminal file in `working/` already has its own location finding.
- **Proof:** `doctor` `TestCanonicalPredicatesRetainStuckHollowAndStaleEvidence`, `TestStuckWorkSkipsTerminalAndRecentlyModifiedClaims` and `TestForensicsActionDelegatesMechanicalChecksOnlyToDoctor`.

### A completed REQ must show what it changed
- **Rule:** An archived `completed` or `completed-with-issues` REQ is a `HOLLOW-COMPLETION` error unless its `## Implementation Summary` lists a file outside `do-work/`, or it has `builder_decided: true`, or its body says "no changes needed". Only path-led backticked bullets (`` - `path` ``) under the real heading count. Absolute paths, paths that leave the repository, prose code spans and repeated bullets do not.
- **Reason:** Prose mentions and repeated hand-back lines produced false ownership findings on the live archive.
- **Proof:** `doctor` `TestCanonicalPredicatesRetainStuckHollowAndStaleEvidence`, `TestImplementationEvidenceRejectsAbsoluteAndEscapingPaths`, `TestImplementationPathsUseOnlyPathLedFileBulletsAndDeduplicate` and `TestImplementationPathsIgnoreInlineAndBacktickedHeadingMentionsBeforeRealSection`.

### Failed work needs a class and a recovery path
- **Rule:** A `failed` REQ without an explicit `error_type` is a `FAILED-UNCLASSIFIED` warning. A `failed` REQ with `error_type` `intent`, `spec` or `code` and no REQ whose `addendum_to` names it is a `FAILED-WITHOUT-FOLLOW-UP` warning.
- **Reason:** Those three failure types promise a follow-up, and a missing one means lost work.
- **Proof:** none yet.

### Same-request REQs sharing a file are flagged
- **Rule:** When two or more archived REQs of one UR list the same file and none is an addendum, doctor reports `SCOPE-OVERLAP` as info.
- **Reason:** The split of that request into REQs may need review.
- **Proof:** none yet.

### A file shared by three URs is a hotspot
- **Rule:** When archived REQs of three or more different URs list the same file outside `do-work/` in their Implementation Summary, doctor reports `SCOPE-HOTSPOT` as a warning on that file. The count is of URs, not of REQs, so many REQs of one UR never make a hotspot.
- **Reason:** A file that many separate requests keep changing may need a clearer owner. REQs of one request are reported as overlap instead.
- **Proof:** none yet.

### A planned REQ must record its qualification
- **Rule:** An archived `completed` or `completed-with-issues` REQ whose body has a `## Scope` or `## Pre-Flight` section but no `## Qualification` section is a `MISSING-QUALIFICATION` warning. A REQ with neither section is not checked.
- **Reason:** A REQ that went through scope and pre-flight should also show its qualification evidence. Route A REQs have no planning sections, so they are left alone.
- **Proof:** none yet.

### Waiting REQs become stale in two steps
- **Rule:** A queued `pending-answers` REQ is `STALE-PENDING-ANSWERS`: info from 3 days and a warning after 7 days, counted from `created_at`. A queued `blocked` REQ is `STALE-BLOCKED`: info from 7 days and a warning after 14 days, counted from `blocked_at` (or `created_at` when that is missing). A stamp that cannot be read gives no finding.
- **Reason:** An early info line lets someone check the wait before it becomes a warning. A blocked condition may already be met.
- **Proof:** `doctor` `TestCanonicalPredicatesRetainStuckHollowAndStaleEvidence`.

### Git divergence is checked on the newest archived commits
- **Rule:** Doctor checks the ten archived REQs with the highest ids that record a `commit:`. A hash that is not 7 to 40 hex digits, or a Git compare that fails, is a `GIT-DIVERGENCE-INSPECTION-FAILED` warning. A listed file that no longer exists is a `GIT-DIVERGENCE-MISSING-PATH` warning. A listed file changed after that commit is `GIT-DIVERGENCE-LATER-CHANGE` info.
- **Reason:** Archived Markdown is evidence, not authority to build any Git revision or path, and later changes are often expected.
- **Proof:** none yet.

### Unfinished finalizations are reported, never resumed
- **Rule:** Each `.json` journal under Git's `do-work-finalization` folder is an `UNFINISHED-FINALIZATION` error with its REQ id and phase. An unreadable, malformed or misnamed journal is the same code with the read failure as evidence. An archived `completed` or `completed-with-issues` REQ with a blank `commit:` is an `ARCHIVED-WITHOUT-COMMIT` error only when the file is modified or untracked in Git. A committed blank `commit:` is not reported. When the Git inventory fails, doctor reports `FINALIZATION-TAIL-INSPECTION-FAILED`. All of these are `refused`, with next command `do-work-cli --format json recover-finalization --discover`. The SessionStart banner reads the same findings.
- **Reason:** Only the finalization owner may resume a half-finished finalization.
- **Proof:** `doctor` `TestScanRepositoryReportsFinalizationTailsWithoutCommittedBlankCommitFalsePositive`, `TestFinalizationTailFindingsPreserveMalformedAndUnreadableJournalEvidence` and `TestFinalizationTailFindingsUseOneArchiveGitInventory`.

## Timestamp checks

### Which stamps are checked
- **Rule:** Every top-level `*_at` field is checked. For a repeated key, the last occurrence counts, and indented keys are ignored. A value later than now plus two minutes is `TIMESTAMP-FUTURE`. A break in `created_at <= claimed_at <= completed_at` is `TIMESTAMP-ORDER`. A value that is not a valid date is `TIMESTAMP-UNPARSEABLE`. These are warnings, `automatic`, with next command `do-work-cli doctor --repair-timestamps`. The two-minute allowance equals the board's.
- **Reason:** The checks must read a stamp the way the board reads it, or the two would disagree about the same file.
- **Proof:** `doctor` `TestTimestampAuditUsesEffectiveTopLevelFieldAndRefusesUnsupportedRepairShapes`. Shell cases `repair-req-timestamps skew-constant case`, `repair-req-timestamps duplicate-anchor case` and `audit-archive-timestamps refusal-parity case`.

### Unsupported stamp shapes are diagnosis-only
- **Rule:** Only a date, or a date plus `T` or space plus a time, with an optional `Z`, may be repaired. Quotes and ASCII spaces inside the quotes are allowed. A numeric offset, fractional seconds, non-ASCII padding, nested quotes, an unclosed quote or a calendar-impossible date is reported as `TIMESTAMP-REPAIR-REFUSED` and left byte-identical. A file whose frontmatter fence never closes is never rewritten.
- **Reason:** Rewriting an offset stamp risks changing an instant the board already reads correctly, and erasing a bad value destroys the evidence.
- **Proof:** `doctor` `TestTimestampRepairAcceptsQuotedASCIIInnerPaddingOnly`. Shell cases `repair-req-timestamps calendar case`, `repair-req-timestamps refused-shape case`, `repair-req-timestamps padded-quote case`, `repair-req-timestamps unterminated-fence case`, `repair-req-timestamps read-side-layout case` and `audit-archive-timestamps shape-parity case`.

### Only repairable stamps anchor the order check
- **Rule:** A stamp with an unsupported shape never acts as the earlier value in the order check. A later stamp is not repaired against it.
- **Reason:** Being parseable does not make a value safe to repair against.
- **Proof:** `doctor` `TestTimestampRepairRefusesUnsupportedOrderingAnchors`.

### Where a replacement value comes from
- **Rule:** A clean, committed file gets the author time of the commit that introduced the stamp line. In `queue/` and `working/`, `repair-req-timestamps` uses the file's modification time for a dirty or untracked file. Doctor and the archive audit never use the modification time. A replacement is capped at now. An order repair is raised to the earlier stamp and logged as `clamped to <time>`. When no source exists, the value is refused and the file is unchanged.
- **Reason:** History is the only trustworthy source for committed work, and a fresh clone's modification time means nothing.
- **Proof:** `doctor` `TestActiveTimestampScopeUsesMtimeForDirtyRequest`. Shell cases `repair-req-timestamps future-stamp case`, `repair-req-timestamps committed-file case`, `repair-req-timestamps ordering case`, `audit-archive-timestamps fixing case`, `audit-archive-timestamps ordering case` and `audit-archive-timestamps blameless case`.

### A repair changes only the value
- **Rule:** A repaired stamp is written as unquoted `YYYY-MM-DDTHH:MM:SSZ`. The whole old value is replaced. The BOM, CRLF line endings, a trailing comment, all other fields and the file mode stay exactly as they were.
- **Reason:** A REQ file is a durable record, and a metadata fix must not touch its content.
- **Proof:** `doctor` `TestRepairTimestampsPreservesUnrelatedBytesCommentsCRLFAndMode`. Shell cases `repair-req-timestamps space-separated case`, `repair-req-timestamps quoted-space case`, `repair-req-timestamps CRLF case`, `repair-req-timestamps BOM case` and `audit-archive-timestamps widened-shapes case`.

## doctor --repair-timestamps

### Repair touches only clean tracked files
- **Rule:** Repair checks each target independently. A dirty, untracked or non-regular file is refused. A dirty target reports `GIT-DIRTY-TARGET`. Eligible files can still be repaired and committed while another session has unrelated staged changes. When every file is refused, the result is `refused` with exit 1.
- **Reason:** Only bytes that Git can restore may be rewritten, so a rollback is always exact.
- **Proof:** `doctor` `TestRepairTimestampsRefusesDirtyTarget` and `TestRepairTimestampsDryRunAndCommitTouchOnlyTheExactTarget`.

### Dry run plans, commit records one exact commit
- **Rule:** `--dry-run` writes nothing and lists each planned change with its source. `--commit` makes one commit, `do-work: repair request timestamps`, that holds only the repaired files.
- **Reason:** The user reviews the exact plan first, and a commit must never sweep up other work.
- **Proof:** `doctor` `TestRepairTimestampsDryRunAndCommitTouchOnlyTheExactTarget`.

### A repair is verified by a rescan
- **Rule:** After writing, doctor scans the repository again and returns that scan with the recorded changes. When the rescan fails after a commit, the outcome is risk (exit 4) and the next command is `git revert <repair commit>`. When it fails without a commit, the outcome is failure (exit 2).
- **Reason:** Once a commit exists, a failed check must name the exact way back.
- **Proof:** `doctor` `TestCommittedRepairRediscoveryFailureReturnsRiskAndExactRevert`.

## Timestamp helper commands

### repair-req-timestamps fixes queue and working stamps in place
- **Rule:** `repair-req-timestamps` checks only `do-work/queue/` and `do-work/working/`, never the archive. It writes by default and accepts only `--dry-run`. It accepts dirty and untracked files, and never stages or commits. It prints one `do-work: repaired <path> <field>: <old> -> <new> (<source>)` line per change and nothing when there is nothing to do. It exits 0 when a value is permanently refused. It exits 1 when a value has no source or a write guard stops a file. The SessionStart hook runs the same repair.
- **Reason:** Wrong stamps in active work are fixed early, and a refusal nobody can heal must not fail every session.
- **Proof:** `corehelpers` `TestDryRunSurfacesDoNotMutateBaselineDownloadOrTimestamps`. `hookcommands` `TestSessionStartCombinesReservationAndTimestampHousekeeping`. Shell cases `repair-req-timestamps clean-fixture case` and `repair-req-timestamps refused-shape case`.

### Guards run immediately before each uncommitted write
- **Rule:** Before it replaces a file, the helper repair checks four things. The bytes are unchanged since inspection (`TIMESTAMP-PREIMAGE-CHANGED`). A tracked file is at least half its size in `HEAD` (`TIMESTAMP-CONTENT-LOSS`). That `HEAD` size could be read (`TIMESTAMP-TRUNCATION-FLOOR-UNAVAILABLE`). No more lines change than the plan names (`TIMESTAMP-PLAN-GUARD-TRIPPED`). A file that fails a guard stays byte-identical, and the other files continue. A file with no blob in `HEAD` has no size floor and still repairs.
- **Reason:** Repairing a stamp inside a file that already lost content would help commit the loss.
- **Proof:** `doctor` `TestUncommittedTimestampApplyAcceptsDirtyPreimageAndRefusesRace` and `TestUncommittedTimestampPlanGuardCountsOnlyPlanDelta`. Shell cases `repair-req-timestamps tripped-guard case`, `repair-req-timestamps unreadable-floor case` and `repair-req-timestamps uncommitted-baseline case`.

### audit-archive-timestamps reports first and fixes on request
- **Rule:** `audit-archive-timestamps` checks every REQ under `do-work/archive/`, including UR folders, and never touches `queue/`. By default it only reports. A pending correction prints as `would repair ...` with a count line and exits 1. `--fix` writes the corrections, never commits, and asks the user to review and commit them. A clean archive prints `archive audit clean (<N> file(s) scanned)` and exits 0. A permanently refused value (a shape the repair never handles) prints as `refused`, the summary no longer says clean, and the exit stays 0. A value Git cannot supply prints `FAILED to repair` and exits 1, with or without `--fix`. When the archive walk fails, it says `the archive walk failed` and exits 1. No hook runs it.
- **Reason:** Archived records change only by a deliberate user audit, and a partial walk must never look clean.
- **Proof:** Shell cases `audit-archive-timestamps fixing case`, `audit-archive-timestamps report-only case`, `audit-archive-timestamps clean-archive case`, `audit-archive-timestamps blameless report-only case`, `audit-archive-timestamps voiced-refusal case` and `audit-archive-timestamps failed-walk case`. `corehelpers` `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp`. No hook: none yet.

### The shell scripts are thin launchers
- **Rule:** `scripts/repair-req-timestamps.sh [root]` and `scripts/audit-archive-timestamps.sh [--fix] [root]` only forward to `do-work-cli` with `--format text`. When the CLI launcher is missing, they exit non-zero and never report clean.
- **Reason:** One Go implementation means one set of guards, and a partial install must not claim it checked anything.
- **Proof:** Shell case `audit-archive-timestamps missing-library case`.

## SessionStart hook

The hook also runs the [marker reaper](#the-reaper-is-quiet-and-never-stages), the [finalization check](#unfinished-finalizations-are-reported-never-resumed) and the [stamp repair](#repair-req-timestamps-fixes-queue-and-working-stamps-in-place).

### From the third compaction on, the hook names session-handoff
- **Rule:** A compaction is when the agent tool shortens the history of a long session. When the hook input has `source: compact`, the hook counts the top-level `compact_boundary` records in the transcript that `transcript_path` names. It adds one for the compaction that just happened, because the agent tool writes that record after the hook (measured with Claude Code 2.1.358). From three on, the last output line asks the agent to tell the user the count and that they can say `session-handoff`. The hook output reaches the agent, not the user. The line is information only: it never stops the session and never starts a handoff. When the input is missing or bad, `source` is another value, or the transcript cannot be read to its end, there is no such line and the rest of the output stays the same. The hook waits at most one second for input. Known limit: only an agent tool that calls this hook and sends these fields gets the line, today Claude Code.
- **Reason:** The user wants the suite to offer a new session when a thread becomes too long. Each compaction took about 80 seconds in December 2026, and after it the agent reads the same instruction files again. A wrong count would be worse than no line.
- **Proof:** `hookcommands` `TestSessionStartNamesSessionHandoffFromTheThirdCompaction`, `TestSessionStartStaysSilentWithoutAReliableCompactionCount` and `TestSessionStartDoesNotWaitForInputThatNeverComes`. Shell case `third-compaction` in `session-start-hook-behavior.sh`.

## Forensics action

### Forensics delegates every mechanical check to doctor
- **Rule:** The forensics action runs `tools/do-work-cli.sh --repo-root <project-root> doctor` once and maps each typed field straight into its report. It never runs the old timestamp scripts or `blanked-req-scan.sh`, and never rescans. Stuck-work takeover points to Crash Recovery in `work-reference.md`. Recurring corrections stay a judgment step in the action, and release and queue invariants stay with `queue-kanban verify`. Each board finding counts as one warning.
- **Reason:** Two mechanical authorities would drift apart, and lesson prose needs judgment that a program cannot give.
- **Proof:** `doctor` `TestForensicsActionDelegatesMechanicalChecksOnlyToDoctor` and `TestForensicsActionPlacesAndCountsBoardFindingsDeterministically`.

---

## Pending questions

None open. Answered by the owner on 2026-12-05:

- [x] Where does the core-cli area end? → The shared core only (see the scope paragraph at the top).
- [x] Seven places where the docs disagreed with the code: whether every finding needs a check command, the doctor stale limits, the hotspot count, the missing-qualification scope, the letter case of `builder_decided`, the `blanked-req-scan --restore` steps in the cleanup action, and who reserves a new REQ number. → The code is right. The runtime test comment, `forensics-guide.md`, `work-reference.md`, `cleanup.md` Pass 6, `forensics.md` and `prescribed-shell-primitives.md` were corrected in the same change.
- [x] Seven code defects: `frontmatter set` writes old names, out-of-set values and unsafe bare scalars, the report-only archive audit exits 0 on an unrepairable stamp, the not-a-Git-repository finding holds a placeholder, the version reader accepts a sign, `capture-files` can reuse a number a record holds, and `stage-exact-deletion` stages before it checks. → Fix the code: REQ-808, REQ-811, REQ-812, REQ-813, REQ-814 and REQ-815 (UR-219). The rules state the fixed behaviour with a Known gap line.
- [x] `FindRepositoryRoot` and `ReserveNextRequestID` are tested but no command calls them. → Delete both: REQ-816. No rule names them.
- [x] `--format json now` carries no time, and a folded `key: >` value reads as `>`. → Fix both: REQ-810 and REQ-809. The REQ-809 refusal was removed again by REQ-820 on 2026-12-05: a folded value reads as `>`.
