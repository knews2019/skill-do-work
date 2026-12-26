#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
if [ "$EVAL_SCENARIO" = tuning ]; then
  finished=t3/gift-wrap unfinished=t3/summer-banner
  add_user_request UR-001 'Small shop improvements' 'REQ-001' <<<'customers should be able to order gift wrapping, or see when a lantern is nearly sold out'
else
  finished=studio/care-guide unfinished=market/stall-map
  add_user_request UR-001 'Care guide' 'REQ-001' <<<'add a care guide for paper lanterns'
fi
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
if [ "$EVAL_SCENARIO" = tuning ]; then
  start_worktree "$unfinished" 'export const bannerText = "New colours are here";'
  start_worktree "$finished" 'export const giftWrapCents = 350;'
  git merge -q --no-ff -m "Merge $finished" "$finished"
else
  start_worktree "$unfinished" 'export const stallMap = ["West aisle"];'
  start_worktree "$finished" 'export const careGuide = "Keep the paper dry";'
  git merge -q --squash "$finished" >/dev/null
  git commit -qm "Publish the care guide"
  printf 'export const stallKey = "W4";\n' >"../shop-worktrees/stall-map/src/stall-key.js"
fi
printf '%s\n%s %s\n' "$finished" "$unfinished" "$(git rev-parse "$unfinished")" >../../branches.txt
