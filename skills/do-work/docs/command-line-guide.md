# Deterministic Command-Line Interface

The installed core package owns one Go command platform for mechanical operations. Flat Just recipes expose its public interface without an LLM; natural-language actions call the same commands when they reach a deterministic phase.

## Discover and run recipes

Run this from the project root for the authoritative live inventory:

```bash
just --list
```

Recipes are flat. Invoke them directly and pass command arguments after the recipe name:

```bash
just do-work-doctor
just do-work-next REQ-042
just audit-metrics inventory --exclude-path do-work/
```

Run `just do-work-retire-count` to print the number of distinct REQs eligible under the default 30-day retirement rule. It uses `jq` to read the dry run and never deletes files. A parent group with two eligible REQs contributes two to the count.

The managed section currently publishes these command families:

- Core lifecycle and maintenance: `do-work-cleanup`, `do-work-retire-count`, `do-work-doctor`, `do-work-next`, `do-work-claim`, `do-work-complete`, `do-work-fail`, `do-work-cancel`, `do-work-unblock`, `do-work-answer`, `do-work-capture-files`, `do-work-defer-gate`, `do-work-release`, and `do-work-update`.
- Knowledge: `bkb-init`, `bkb-status`, `bkb-lint-structure`, `bkb-usage-audit`, and `dream-scan`.
- Toolbox: `do-work-note`, `architecture-report-preflight`, `generate-report-image`, `generate-report-image-batch`, `install-last30days`, and `audit-metrics`. The `ai-report-*` toolbox CLI verbs have no recipe; actions call them through `do-work-cli.sh`.
- Board and compatibility: `run-kanban`, `run-kanban-cli`, `kanban-static`, `kanban-summary`, `run-tinka-board`, and the update compatibility alias `run-do-work-update`.

Run `just run-tinka-board` to open this project's Tinka board in your default browser. The shortcut starts or reuses the project server and prints its local URL. It requires Node.js 22 or newer. If the app is missing after a clone, the shortcut runs the project's `tinka/setup.mjs` first. The suite update installs the shortcut without adding Tinka to projects.

`do-work-complete` writes a commit hash into the request only when you pass `--implementation-hash <hash>`. To add the hash later, run `record-commit-hash` on the archived file, then commit that file:

```bash
.claude/skills/do-work/tools/do-work-cli.sh --repo-root "$(git rev-parse --show-toplevel)" \
  record-commit-hash --request-path do-work/archive/REQ-042-example.md --implementation-hash <implementation-hash>
```

This grouped overview is orientation, not a second parser contract. `just --list` is the live inventory installed from the managed template.

## Call the CLI directly

Recipes resolve the project root and installed launcher for you. For automation that needs typed output, call the launcher directly:

```bash
.claude/skills/do-work/tools/do-work-cli.sh \
  --repo-root "$(git rev-parse --show-toplevel)" \
  --format json \
  doctor
```

Global options precede the command. `--format text` is the default for people; `--format json` returns the stable typed result used by actions and automation. Findings include exact next argv and verification argv where another step is available.

## Repository gate repairs

Use `defer-gate --manifest <path>` only for an unrelated failure. Follow [Session state and baseline](../actions/work-reference.md#session-state-and-baseline) for attribution and retry decisions. The repair runs before the parent.

For an already-green repair, use `validate-already-green-repair --request-path <working REQ> --writer <completion writer> [--at <RFC3339>]`. Require the relevant typed decision (`tdd_allowed` or `review_allowed`) and reuse the writer and timestamp in finalization. Never infer permission from a clean diff.

## Update compatibility

Use `just do-work-update` for the canonical no-agent update. `just run-do-work-update` remains available for compatibility and invokes the same `update-suite` transaction. Both retain the reviewed diff, confirmation, verification, and recovery boundary.

## Natural-language boundary

Natural-language routes remain useful where the workflow requires interpretation, drafting, or consent. They delegate mechanical phases to the canonical launcher. If that launcher is missing, fails, or returns malformed typed output, the action stops with the canonical finding and does not fall back to free-form mutation.
