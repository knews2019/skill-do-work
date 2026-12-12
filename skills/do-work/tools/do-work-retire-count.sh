#!/usr/bin/env bash
set -euo pipefail

project_root="${1:?usage: do-work-retire-count.sh <project-root>}"
tools_directory="$(dirname "${BASH_SOURCE[0]}")"
if [ -f "$project_root/.claude/skills/do-work/SKILL.md" ]; then
  tools_directory="$project_root/.claude/skills/do-work/tools"
fi

bash "$tools_directory/do-work-cli.sh" --repo-root "$project_root" --format json retire --dry-run |
  jq -e 'select(.outcome == "success")
    | [.findings[] | select(.code == "RETIRE-ELIGIBLE") | .affected_ids[] | select(startswith("REQ-"))]
    | unique | length'
