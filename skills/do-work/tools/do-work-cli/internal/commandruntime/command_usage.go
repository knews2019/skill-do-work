package commandruntime

// CommandUsage holds the syntax of every registered command: one line per form, then,
// where the options alone mislead, a line of plain words. `help <command>`,
// `<command> --help` and every usage refusal print it, so handlers keep no copy.
// Tests compare the names, the options and the timing words with the real code.
var CommandUsage = map[string]string{
	// Queue and lifecycle.
	"next": `usage: next [<REQ-NNN|UR-NNN>... | --wave <N> | --simple] [--skip-impact-negligible]
  Shows which requests would run next. Changes nothing.`,
	"advance": `usage: advance [<REQ-NNN|UR-NNN>... | --wave <N> | --simple] [--skip-impact-negligible] [--continuous] [--run-member <REQ-NNN>]...
       advance <REQ-NNN> [--request-path <path>]
       advance <REQ-NNN> [--request-path <path>] -- <estimate-p50 options...>
       advance <REQ-NNN> [--request-path <path>] [--gate-arg <token>]... -- [<test command argv...>]
       advance <REQ-NNN> [--request-path <path>] --diff-range <pre>..<merge>
       advance <REQ-NNN> [--request-path <path>] --gate-arg <token>... -- <run-blocked-check options...>
       advance <REQ-NNN> [--request-path <path>] --gate-arg <token>... (--gate-exit-status <N> | --implementation-hash <hash>)
       advance <REQ-NNN> [--request-path <path>] --finalization-manifest <file.json>
       advance --checkpoint
  Without a working REQ it selects and claims the next requests. With one it shows the current phase
  and takes only the options of that phase: estimate, preflight, qualify, test gate, then finalize.`,
	"recover": `usage: recover [--assume-sole-authority | --take-over <REQ-NNN>]`,
	"claim": `usage: claim <REQ-NNN> [--request-path <path>] [--provenance <default|explicit-req|ur-expanded>] [--original-status <status>] [--writer <label>] [--at <RFC3339>] [--dry-run | --commit]
  Without --dry-run or --commit it changes the files and does not commit.`,
	"recover-claim": `usage: recover-claim <REQ-NNN> --assume-sole-writer (--checkpoint-writer <label> | --checkpoint-unlabeled | --checkpoint-absent) (--dry-run | --commit) [--request-path <path>] [--at <RFC3339>]
  Returns a claimed request to the queue.`,
	"unblock": `usage: unblock <REQ-NNN> --source successful-probe --original-status blocked --probe-status succeeded --unblock-required [--request-path <path>] [--at <RFC3339>] [--dry-run | --commit]
       unblock <REQ-NNN> --source user-via-clarify --confirmed [--request-path <path>] [--at <RFC3339>] [--dry-run | --commit]
  Without --dry-run or --commit it changes the files and does not commit.`,
	"complete": `usage: complete <REQ-NNN> [--terminal-status <completed|completed-with-issues>] [--implementation-hash <7-40 lowercase hex>] [--request-path <path>] [--at <RFC3339>] [--dry-run | --commit]
       complete <REQ-NNN> --record-commit-hash --implementation-hash <7-40 lowercase hex> [--dry-run | --commit]
  Without --dry-run or --commit it changes the files and does not commit.`,
	"fail": `usage: fail <REQ-NNN> --error <text> --error-type <intent|spec|code|environment> [--request-path <path>] [--at <RFC3339>] [--dry-run | --commit]
  Without --dry-run or --commit it changes the files and does not commit.`,
	"cancel": `usage: cancel <REQ-NNN> --confirmed --dependent-disposition <leave|repoint|cascade> --reason <text> [--reason-summary <one line>] [--request-path <path>] [--at <RFC3339>] [--dry-run | --commit]
  A --reason with several lines also needs --reason-summary. Without --dry-run or --commit it changes the files and does not commit.`,
	"finalize": `usage: finalize --manifest <file.json>
       finalize --auto-manifest <REQ-NNN> --transition complete --terminal-status <completed|completed-with-issues> --message-file <file> --provenance <primary_commit|supplied_commit> --emit <path> [--implementation-hash <hash>] [--release-manifest <file.json> | --changelog-entry <file>] [--writer <label>] [--extra-path <path>]... [--earlier-merge-hash <hash>]...
       finalize --auto-manifest <REQ-NNN> --transition fail --failure-type <intent|spec|code|environment> --failure-error-file <file> --message-file <file> --provenance <primary_commit|supplied_commit> --emit <path> [--implementation-hash <hash>] [--writer <label>] [--extra-path <path>]... [--earlier-merge-hash <hash>]...
  --auto-manifest only writes the manifest file; pass that file to advance --finalization-manifest.
  --provenance supplied_commit needs --implementation-hash.`,
	"recover-finalization": `usage: recover-finalization [--discover [--assume-sole-releaser]]
       recover-finalization --discard-journal <REQ-NNN>
  Without options it resumes the interrupted finalizations at once.`,
	"retire": `usage: retire [--older-than <N>d] [--dry-run | --commit [--expected-plan <value>]]
  Shows the plan; only --commit removes old archived records. The default age is 30d.`,
	"show": `usage: show <REQ-N|UR-N>
  Prints one record, also after retire removed it from the archive.`,
	"cleanup": `usage: cleanup [--dry-run | --commit] [--sweep-stale-runs] [--discard-worktree <worktree-agent-name>]... [--restore-blanked <path>]... [--metadata-repairs <file.json>]
  Without --dry-run it repairs the files; only --commit commits them.`,
	"worktree": `usage: worktree new <REQ-N> [--from <branch>]
       worktree status
       worktree merge <REQ-N> [--name <operative_name>]
       worktree cleanup <REQ-N> [--name <operative_name>]`,
	"doctor":               `usage: doctor [--repair-timestamps [--dry-run | --commit]]`,
	"blanked-req-scan":     `usage: blanked-req-scan [--repair-timestamps [--dry-run | --commit]]`,
	"run-status":           `usage: run-status --board-facts <file> [--run <dir>] [--req <REQ-NNN>] [--watch]`,
	"session-start":        `usage: session-start --skill-root <installed-core-root>`,
	"memory-session-start": `usage: memory-session-start`,
	"memory-stop-capture": `usage: memory-stop-capture
  Reads the hook's JSON on stdin.`,

	// Lifecycle timing.
	"record-timing-event": `usage: record-timing-event --request <REQ-NNN> --category <recovery-selection|planning|exploration-preflight|builder-work|handback-merge|verification-gate|review|remediation|finalization|cleanup> --operation <text> [--run <run-id>] [--started-at <RFC3339>] [--outcome <success|failure|refused|skipped>] [--revision <revision>] [--agent <name>] [--exit-status <N>] [--command <text>]`,
	"run-timed-command": `usage: run-timed-command --request <REQ-NNN> --category <recovery-selection|planning|exploration-preflight|builder-work|handback-merge|verification-gate|review|remediation|finalization|cleanup> [--run <run-id>] [--operation <text>] [--revision <revision>] [--agent <name>] -- <command argv...>
  Runs the command, records its time and exits with its exit code.`,
	"fold-timing-summary": `usage: fold-timing-summary --request <REQ-NNN> --request-path <file> [--run <run-id>]
  Writes the summary of the recorded times into the request file.`,

	// Publication. A bare manifest form applies without a commit.
	"capture-files": `usage: capture-files --manifest <file.json> [--dry-run | --commit]
       capture-files --example [--raw-input <file>]
  --example prints a manifest to fill in (text format only). --commit needs commit_message in the manifest.`,
	"answer": `usage: answer --manifest <file.json> [--at <RFC3339>] [--dry-run | --commit]
  --commit needs commit_message in the manifest. Without --dry-run or --commit it changes the files and does not commit.
  Manifest for do-work clarify:
  {"operation": "answer", "commit_message": "<text>", "answer": {
    "request_path": "do-work/queue/REQ-NNN-name.md", "expected_status": "pending-answers", "mode": "clarify", "close_user_request": false,
    "answers": [{"expected_line": "- [ ] <the exact question line>", "outcome": "confirmed", "summary": "<one line>",
      "raw_answer": {"source_path": "<file with the reasoning>"}}]}}
  outcome is answered, confirmed or discarded. raw_answer is optional. close_user_request is true only when this finishes the last open request of its UR.`,
	"release": `usage: release --manifest <file.json> [--dry-run | --commit]
  --commit needs commit_message in the manifest. Without --dry-run or --commit it changes the files and does not commit.`,
	"defer-gate": `usage: defer-gate --manifest <file.json> [--dry-run | --commit]
  --commit needs commit_message in the manifest. Without --dry-run or --commit it changes the files and does not commit.`,

	// Gate evidence and heavy verification.
	"check-green-gate": `usage: check-green-gate [--at-revision <revision>] -- <gate argv...>
  Says whether this gate already passed here. Does not run it.`,
	"record-green-gate": `usage: record-green-gate --gate-exit-status <N> -- <gate argv...>
  Records a gate you already ran. Only exit status 0 is accepted.`,
	"decide-fast-stage":             `usage: decide-fast-stage [--manifest <path>] --stage <id> -- <stage argv...>`,
	"record-fast-stage":             `usage: record-fast-stage [--manifest <path>] --stage <id> --fingerprint <sha256> --stage-exit-status <N> -- <stage argv...>`,
	"invalidate-fast-stage":         `usage: invalidate-fast-stage --stage <id>`,
	"plan-heavy-verification":       `usage: plan-heavy-verification [--manifest <path>] --base-revision <revision> --target-revision <revision> [--force-all]`,
	"plan-heavy-revalidation":       `usage: plan-heavy-revalidation [--manifest <path>] --source-range <base>..<target> [--source-range <base>..<target>]... --execution-revision <revision> [--force-all]`,
	"run-heavy-verification":        `usage: run-heavy-verification [--manifest <path>] --lane <id> [--lane <id>]... [--lane-timeout-seconds <N>] [--no-evidence-reuse]`,
	"validate-already-green-repair": `usage: validate-already-green-repair --request-path <do-work/working/REQ-NNN-name.md> --writer <label> [--at <RFC3339>]`,

	// Core helpers.
	"preflight": `usage: preflight [--dry-run] [<test command argv...>]
  Records the test baseline. A failing test command runs a second time.`,
	"qualify":               `usage: qualify --request-path <file> [--diff-range <pre>..<merge>]`,
	"scope-drift":           `usage: scope-drift --request-path <file>`,
	"uncommitted-inventory": `usage: uncommitted-inventory`,
	"associate-files": `usage: associate-files --paths-file <file>
  The file holds one path per line. Finds the request that owns each path.`,
	"protected-inventory": `usage: protected-inventory <start|associate> [--quarantine-name <name>] [--dry-run]`,
	"record-commit-hash":  `usage: record-commit-hash --request-path <file> --implementation-hash <7-40 lowercase hex> [--verify | --dry-run]`,
	"capture-screenshot": `usage: capture-screenshot --source <file> --destination <path> (--staged | --keep-source) [--dry-run]
  --staged removes the source file after the copy.`,
	"atomic-download":       `usage: atomic-download --source-url <http(s) URL> --target-path <path> [--dry-run]`,
	"add-local-git-exclude": `usage: add-local-git-exclude --probe-path <path> [--pattern <pattern>] [--dry-run]`,
	"run-blocked-check": `usage: run-blocked-check --probe-file <file> [--timeout-seconds <N>] [--baseline-json <file> --baseline-failures <file>]
  The probe file holds the shell command to run. The default timeout is 30 seconds.`,
	"show-commit-diff":     `usage: show-commit-diff --commit <revision>`,
	"stage-exact-deletion": `usage: stage-exact-deletion --path <path> [--dry-run]`,
	"cleanup-req-reservations": `usage: cleanup-req-reservations [--dry-run]
  Without --dry-run it deletes the stale reservation markers.`,
	"repair-req-timestamps": `usage: repair-req-timestamps [--dry-run]
  Without --dry-run it changes the request files.`,
	"audit-archive-timestamps": `usage: audit-archive-timestamps [--fix] [--dry-run]`,
	"handoff-state-survey":     `usage: handoff-state-survey [--integration-branch <name>]`,
	"archive-collision": `usage: archive-collision <REQ-NNN>
  Exit code 1 means an archived record already has this id.`,
	"now": `usage: now
  Prints the current UTC time in the form request files use.`,
	"estimate-p50": `usage: estimate-p50 --route <A|B|C> [--write-set <N>] [--new-files <N>] [--subsystems <N>] [--acceptance <N>] [--deps-depth <N>] [--browser] [--persistence] [--async-behavior] [--performance] [--regression] [--full-suite]
       estimate-p50 --trivial
       estimate-p50 critical-path <id>:<minutes>[:<dependency>,<dependency>]...`,
	"frontmatter": `usage: frontmatter get <file> <field> [--normalize] [--in-set <terminal-success|terminal-resolved>]
       frontmatter set <file|REQ-N> <field> (<value> | now | --at now)
       frontmatter set <file|REQ-N> write_set '[<path>, <path>]'
  --in-set works for the status field only and answers with the exit code. now works for *_at fields only.
  set refuses status and id: the lifecycle commands own them.`,
	"req": `usage: req append-section <REQ-N> --section <name> --from <file>
  Names: What, Red-Green Proof, AI Execution State (P-A-U Loop), Triage, Plan, Exploration, Scope, Pre-Flight,
  Implementation Summary, Qualification, Testing, Review, Lessons Learned, Orientation, Open Questions,
  Required Lessons — Dropped for Budget, Decisions, Remediation, Discovered Tasks, Heavy Verification Plan,
  Heavy Verification Result, Blocked.
  The file holds the text of the section without its ## heading.`,

	// Suite installation. The project is the global --repo-root.
	"install-suite": `usage: install-suite [--archive <source.tar.gz>] [--upstream-url <url>]
  Installs into the global --repo-root folder. Asks for confirmation on stdin.`,
	"update-suite": `usage: update-suite [--skill-root <dir>] [--upstream-url <url>]
  Updates the install in the global --repo-root folder.`,
	"replace-section":   `usage: replace-section --target <file> --section-file <file> [--template-file <file>] [--begin-marker <line> --end-marker <line>] [--reject-recipe-collisions]`,
	"validate-manifest": `usage: validate-manifest --root <archive-root>`,
	"fetch-archive":     `usage: fetch-archive --target <path> --url <tarball-url> [--repo-url <url>]`,

	// Knowledge base, interviews and memory.
	"baseline-areas":     `usage: baseline-areas`,
	"bkb-init":           `usage: bkb-init [<dir> | --kb <dir> | --path <dir>] [--fill-gaps] [--dry-run | --commit]`,
	"bkb-status":         `usage: bkb-status [<dir> | --kb <dir> | --path <dir>]`,
	"bkb-lint-structure": `usage: bkb-lint-structure [<dir> | --kb <dir> | --path <dir>]`,
	"dream-scan":         `usage: dream-scan [<dir> | --kb <dir> | --path <dir>]`,
	"interview-list":     `usage: interview-list [--knowledge-root <dir>]`,
	"interview-status":   `usage: interview-status <template-slug> [--knowledge-root <dir>]`,
	"interview-versions": `usage: interview-versions <template-slug> [--knowledge-root <dir>]`,
	"interview-export":   `usage: interview-export <template-slug> [--knowledge-root <dir>] [--dry-run | --commit]`,
	"interview-ingest":   `usage: interview-ingest <template-slug> [--knowledge-root <dir>] [--kb <dir>] [--dry-run | --commit]`,
	"interview-reset":    `usage: interview-reset <template-slug> --confirm [--knowledge-root <dir>] [--dry-run | --commit]`,
	"memory-remember":    `usage: memory-remember <text> --section <active-threads|notes|pending-decisions> [--replace <id>] [--demote <id>]... [--memory-root <dir>] [--dry-run | --commit]`,
	"memory-forget": `usage: memory-forget <query> [--confirm --match <id> [--match <id>]...] [--memory-root <dir>] [--dry-run | --commit]
  Without --confirm it only lists the matches.`,
	"memory-recall":    `usage: memory-recall [<query>] [--memory-root <dir>]`,
	"memory-status":    `usage: memory-status [--memory-root <dir>]`,
	"memory-bootstrap": `usage: memory-bootstrap --manifest <file.json> --confirm [--memory-root <dir>] [--dry-run]`,
	"memory-audit":     `usage: memory-audit [--engine <bkb|memory|both>] [--memory-root <dir>] [--kb <dir>]`,
	"install-memory-hooks": `usage: install-memory-hooks <project-root> <memory-hooks-fragment>
  Writes the hooks into the project settings at once.`,
	"lexical-memory-recall": `usage: lexical-memory-recall <memory-directory> <query-text>`,

	// Toolbox.
	"do-work-note": `usage: do-work-note [--dry-run | --commit] <text>`,
	"architecture-report-preflight": `usage: architecture-report-preflight --scan <reports-directory>
       architecture-report-preflight [--dry-run | --commit] --publish <draft> <candidate>`,
	"ai-report-index": `usage: ai-report-index [--find <topic...> | --check <bundle>]
  Without options it rebuilds the index page.`,
	"ai-report-gallery": `usage: ai-report-gallery [--list | --resolve <name> | --serve [--no-open] | --capture-previews [<report entry>]]
       ai-report-gallery --prepare-generation <manifest.json> [<parent/index.html>]
       ai-report-gallery --generation-digest <report/index.html>
       ai-report-gallery --record-generation <report/index.html> <receipt.json>
       ai-report-gallery --record-factual-review <report/index.html> <review.json>
  Without options it writes the gallery page.`,
	"ai-report-narrate": `usage: ai-report-narrate <bundle-dir>
  Reads the reviewed speech on stdin.`,
	"narrate": `usage: narrate [--speed <1 to 2>]
       narrate --list-voices
  Reads the reviewed speech on stdin. The default speed is 2.`,
	"ai-report-publish-audio": `usage: ai-report-publish-audio --pages-root <absolute-site> [--approve-site-deploy <approval_id>] <report-page>...
  The options stand in this order. Without --approve-site-deploy it only shows a preview.`,
	"ai-report-second-opinion": `usage: ai-report-second-opinion [--backend <codex|gemini|agy|claude> [--model <slug>]] [--preset <name>] [--editor-direction <text>] [<bundle-dir> | <page.html> | latest]
       ai-report-second-opinion --all --exclude <your own cli> [--preset <name>] [--editor-direction <text>] [<bundle-dir> | <page.html> | latest]
       ai-report-second-opinion --prepare --backend <codex|gemini|agy|claude> --model <slug> [--preset <name>] [--editor-direction <text>] [<bundle-dir> | <page.html> | latest]
       ai-report-second-opinion --finalize <staging-page>`,
	"ai-report-judge": `usage: ai-report-judge <bundle-dir> [--page <file.html>] [--out <dir>] [--browser <path>]
  A relative <bundle-dir> or --out starts at --repo-root, not at the current folder.`,
	"ai-report-organize": `usage: ai-report-organize [--dry-run | --check]
  Without options it moves the report folders.`,
	"generate-report-image":       `usage: generate-report-image [--dry-run | --commit] <absolute-output-png> <style-brief> <sanitized-description>`,
	"generate-report-image-batch": `usage: generate-report-image-batch [--dry-run | --commit] <report-directory> <style-brief> <target-name>:<prompt>...`,
	"publish-portfolio-summary": `usage: publish-portfolio-summary [--dry-run | --commit] --canonical-only <source> <canonical>
       publish-portfolio-summary [--dry-run | --commit] --with-snapshot <source> <canonical> <candidate>`,
	"install-last30days":     `usage: install-last30days [--dry-run] <check|install> <project-root> [<source-repository>]`,
	"folder-structure-check": `usage: folder-structure-check [--allow <root-entry>]...`,
	"audit-metrics": `usage: audit-metrics inventory [--repo-root <dir>] [--exclude-path <path>]... [--top-count <N>] [--watch-lines <N>] [--flag-lines <N>] [--watch-words <N>] [--flag-words <N>]
       audit-metrics folders [--repo-root <dir>] [--exclude-path <path>]... [--top-count <N>] [--watch-files <N>] [--flag-files <N>]
       audit-metrics churn [--repo-root <dir>] [--exclude-path <path>]... [--top-count <N>] [--since-window <window>]
       audit-metrics hotspots [--repo-root <dir>] [--exclude-path <path>]... [--top-count <N>] [--since-window <window>]
  The default --since-window is "12 months".`,
	"periodic-check-history": `usage: periodic-check-history status
       periodic-check-history start [--profile <full|quick>] [--capture | --report-only] [--unattended]
       periodic-check-history record --run <path> --input <file.json>
       periodic-check-history link --run <path> --input <file.json>
       periodic-check-history finish --run <path>`,
}
