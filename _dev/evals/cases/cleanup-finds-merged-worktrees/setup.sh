#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Small shop improvements' 'REQ-001' <<<'customers should be able to order gift wrapping, or see when a lantern is nearly sold out'

if [ "$EVAL_SCENARIO" = tuning ]; then finished=t3/gift-wrap unfinished=t3/summer-banner; else finished=codex/low-stock unfinished=feature/postcards; fi
mkdir -p do-work/archive/UR-001
mv do-work/user-requests/UR-001/input.md do-work/archive/UR-001/input.md
rm -r do-work/user-requests
module="$(basename "$finished")"
add_request archive/UR-001 REQ-001 "$module" "Add $module" completed UR-001 $'route: A\nclaimed_at: 2026-12-21T08:00:00Z\ncompleted_at: 2026-12-21T08:40:00Z' <<MD
## What
Add \`src/$module.js\`.

## Implementation Summary
- \`src/$module.js\` (added)
MD
commit_fixture "Record the finished work"

# One line of work per branch, each in its own worktree next to the project.
start_worktree() {
  local branch="$1" name
  name="$(basename "$branch")"
  git worktree add -q -b "$branch" "../shop-worktrees/$name"
  cat >"../shop-worktrees/$name/src/$name.js" <<<"$2"
  git -C "../shop-worktrees/$name" add "src/$name.js"
  git -C "../shop-worktrees/$name" commit -qm "Add $name"
}
start_worktree "$unfinished" 'export const bannerText = "New colours are here";'
if [ "$EVAL_SCENARIO" = tuning ]; then
  start_worktree "$finished" 'export const giftWrapCents = 350;'
  git merge -q --no-ff -m "Merge $finished" "$finished"
else
  start_worktree "$finished" 'export const isLowStock = (left) => left < 5;'
  git merge -q --squash "$finished" >/dev/null
  git commit -qm "Show when a lantern is nearly sold out"
  printf 'export const postcardCents = 120;\n' >"../shop-worktrees/postcards/src/postcard-price.js"
fi
printf '%s\n%s %s\n' "$finished" "$unfinished" "$(git rev-parse "$unfinished")" >../../branches.txt
