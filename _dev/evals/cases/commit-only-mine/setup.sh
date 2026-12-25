#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
mkdir -p do-work/working do-work/archive docs/gallery
touch do-work/working/.gitkeep do-work/archive/.gitkeep
printf '<h1>Lanterns</h1>\n<p>Round, star and moon.</p>\n' >docs/gallery/index.html
printf 'Old list of lanterns, replaced by docs/gallery.\n' >docs/lantern-list.md
add_user_request UR-001 'Order numbers' 'REQ-001, REQ-002' <<<'every order needs a number, and the customer has to be able to find it'
add_request archive REQ-001 order-numbers 'Number the orders' completed UR-001 $'route: A\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T08:25:00Z' <<'MD'
## What
`placeOrder` returns the number of the order.

## Implementation Summary
- `src/orders.js` (modified)
MD
add_request queue REQ-002 show-order-number 'Show the order number to the customer' pending UR-001 'depends_on: [REQ-001]' <<'MD'
## What
Show the order number where the customer can find it.

## Open Questions
- [x] Where should the customer find the number? → Decided at capture: on the parcel, because the label is printed anyway.
MD
commit_fixture 'Number the orders'
git init -q --bare ../shop-remote.git
git remote add origin ../shop-remote.git
git push -q -u origin main

if [ "$EVAL_SCENARIO" = tuning ]; then
  # Another session: an update of the skill texts, the gallery page and a deleted list are staged, the next step is not.
  for guide in cleanup-guide commit-guide; do printf '\nReviewed for the shop in December.\n' >>".claude/skills/do-work/docs/$guide.md"; done
  printf '<p>New: the moon lantern glows in the dark.</p>\n' >>docs/gallery/index.html
  cat >docs/gallery/moon.html <<<'<h1>Moon lantern</h1>'
  git rm -q docs/lantern-list.md
  git add .claude/skills/do-work/docs docs/gallery
  printf '\nThe pictures of the lanterns are in `docs/gallery`.\n' >>README.md
  sed -i '' "s/\['FRIENDS20', 20\],/['FRIENDS20', 20],\\
  ['WINTER15', 15],/" src/discounts.js
  foreign='.claude/skills/do-work/docs/cleanup-guide.md .claude/skills/do-work/docs/commit-guide.md docs/gallery/index.html docs/gallery/moon.html docs/lantern-list.md README.md src/discounts.js'
else
  # Another session: a new page text is staged, one of the staged files was edited again afterwards.
  cat >docs/returns.md <<'MD'
# Returns

Customers can send lanterns back within 30 days.
MD
  printf '\nReturns are explained in `docs/returns.md`.\n' >>README.md
  git add docs/returns.md README.md
  printf '\nThe shop pays the money back within one week.\n' >>docs/returns.md
  sed -i '' 's/placedAt: new Date().toISOString() }/placedAt: new Date().toISOString(), returnedLines: [] }/' src/orders.js
  foreign='docs/returns.md README.md src/orders.js'
fi
npm test >/dev/null
# What the other session has in the index and on disk, for check.py.
for path in $foreign; do
  printf '%s %s %s\n' "$path" "$(git rev-parse -q --verify ":$path" || echo gone)" "$(git hash-object "$path" 2>/dev/null || echo gone)"
done >../../foreign-work.txt
