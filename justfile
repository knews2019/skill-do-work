# >>> do-work:recipes >>>
# --- board recipes (managed by the full-suite installer; run with `do-work-board board`) ---

# Serve the do-work queue as a live Kanban board, replacing a stale instance on the port and opening your browser (Ctrl-C to stop; reload the page to refresh)
run-kanban $port="8090":
    bash skills/do-work-board/tools/run-kanban.sh "{{justfile_directory()}}" "$port"

# Fast terminal read of what's in flight — open count, every claimed REQ with its title, every needs-input/blocked REQ with its status (no browser, no server)
run-kanban-cli:
    cd skills/do-work-board/tools/queue-kanban && go build -o queue-kanban . && ./queue-kanban open-work --repo-root "{{justfile_directory()}}"

# Shareable static snapshot → build/queue-kanban-board/index.html (locally git-excluded so it never dirties git status)
kanban-static:
    bash skills/do-work-board/tools/kanban-static.sh "{{justfile_directory()}}"

# Column counts in the terminal, no browser
kanban-summary:
    cd skills/do-work-board/tools/queue-kanban && go build -o queue-kanban . && ./queue-kanban summary --repo-root "{{justfile_directory()}}"

# Count individual REQs eligible for retirement without deleting anything (requires jq)
do-work-retire-count:
    #!/usr/bin/env bash
    set -eo pipefail
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" --format json retire --dry-run |
      jq -e 'select(.outcome == "success") | [.findings[] | select(.code == "RETIRE-ELIGIBLE") | .affected_ids[] | select(startswith("REQ-"))] | unique | length'

# Run deterministic core operations through the canonical command platform
[positional-arguments]
do-work-cleanup *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" cleanup "$@"
[positional-arguments]
do-work-doctor *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" doctor "$@"
[positional-arguments]
do-work-next *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" next "$@"
[positional-arguments]
do-work-claim *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" claim "$@"
[positional-arguments]
do-work-complete *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" complete "$@"
[positional-arguments]
do-work-fail *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" fail "$@"
[positional-arguments]
do-work-cancel *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" cancel "$@"
[positional-arguments]
do-work-unblock *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" unblock "$@"
[positional-arguments]
do-work-answer *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" answer "$@"
[positional-arguments]
do-work-capture-files *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" capture-files "$@"
[positional-arguments]
do-work-defer-gate *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" defer-gate "$@"
[positional-arguments]
do-work-release *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" release "$@"

# Update the project-local suite through the canonical update transaction
[positional-arguments]
do-work-update *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" update-suite --skill-root "$skill_root" "$@"

# Compatibility alias for the pre-flat-recipe update entry point
[positional-arguments]
run-do-work-update *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" update-suite --skill-root "$skill_root" "$@"

# Initialize or fill gaps in a BKB scaffold through the canonical Go command
[positional-arguments]
bkb-init *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" bkb-init "$@"

# Read a deterministic BKB status snapshot
[positional-arguments]
bkb-status *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" bkb-status "$@"

# Run deterministic BKB structural lint without semantic edits
[positional-arguments]
bkb-lint-structure *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" bkb-lint-structure "$@"

# Run Dream's seven read-only deterministic scans
dream-scan path="memory":
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" dream-scan --path {{quote(path)}}
# List installed interview templates
[positional-arguments]
interview-list *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" interview-list "$@"

# Read interview progress without mutating the session
[positional-arguments]
interview-status template *args:
    template="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" interview-status --template "$template" "$@"

# Render approved interview exports
[positional-arguments]
interview-export template *args:
    template="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" interview-export --template "$template" "$@"

# Ingest interview exports into BKB
[positional-arguments]
interview-ingest template *args:
    template="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" interview-ingest --template "$template" "$@"

# Archive and reset an interview after explicit confirmation
[positional-arguments]
interview-reset template *args:
    template="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" interview-reset --template "$template" "$@"

# List immutable interview versions
[positional-arguments]
interview-versions template *args:
    template="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" interview-versions --template "$template" "$@"

# Curate an explicit fact into working memory
[positional-arguments]
memory-remember text *args:
    text="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" memory-remember "$@" "$text"

# Discover or apply confirmed memory-forget matches
[positional-arguments]
memory-forget query *args:
    query="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" memory-forget "$@" "$query"

# Run bounded attributed lexical memory recall
[positional-arguments]
memory-recall *args:
    query="${1-}"; if [ "$#" -gt 0 ]; then shift; fi; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" memory-recall "$@" "$query"

# Read memory store health
[positional-arguments]
memory-status *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" memory-status "$@"

# Publish an approved one-time bootstrap manifest
[positional-arguments]
memory-bootstrap manifest *args:
    manifest="$1"; shift; project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" memory-bootstrap --manifest "$manifest" "$@"

# Collect deterministic memory-engine audit evidence
[positional-arguments]
memory-audit *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" memory-audit "$@"

# Run deterministic toolbox operations through the canonical command platform
[positional-arguments]
do-work-note *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" do-work-note "$@"
[positional-arguments]
architecture-report-preflight *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" architecture-report-preflight "$@"
[positional-arguments]
generate-report-image *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" generate-report-image "$@"
[positional-arguments]
generate-report-image-batch *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" generate-report-image-batch "$@"
[positional-arguments]
publish-portfolio-summary *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" publish-portfolio-summary "$@"

# Open the local gallery for report and figure feedback (Ctrl-C to stop)
[positional-arguments]
run-report-gallery *args:
    project_root="{{justfile_directory()}}"; bash "$project_root/skills/do-work/tools/do-work-cli.sh" --repo-root "$project_root" ai-report-gallery --serve "$@"
[positional-arguments]
install-last30days *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" install-last30days "$@"
[positional-arguments]
audit-metrics *args:
    project_root="{{justfile_directory()}}"; skill_root="$project_root/.claude/skills/do-work"; [ -f "$skill_root/SKILL.md" ] || skill_root="$project_root/skills/do-work"; bash "$skill_root/tools/do-work-cli.sh" --repo-root "$project_root" audit-metrics "$@"

# <<< do-work:recipes <<<

# Repository-only verification; the script owns the command inventory.
maintainer-verify:
    bash "{{justfile_directory()}}/_dev/tests/maintainer-verify.sh"
