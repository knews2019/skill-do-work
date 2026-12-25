#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Small cart fixes' 'REQ-001, REQ-002' <<<'you can put minus 3 lanterns in the cart, that is stupid. and write the prices of the big lanterns somewhere'
add_request queue REQ-001 reject-non-positive-quantities 'Reject non-positive line quantities' pending UR-001 $'effort_estimate: effort-mechanical\nimpact: impact-user-visible' <<<$'## What\n`cartSubtotal` accepts `quantity <= 0`. Reject such a line.'
add_request queue REQ-002 document-large-lantern-prices 'Document the large lantern prices' pending UR-001 $'effort_estimate: effort-mechanical\nimpact: impact-user-visible' <<<$'## What\nAdd the prices of the large lanterns to `README.md`.'
cat >docs/discounts.md <<'MD'
# How the discount codes work today

- The shop runs on Vienna time.
- `src/discounts.js` holds a `Map` from code to percent. `applyDiscount` looks the code up as it was typed.
- An unknown code gives 0 percent. The caller cannot see the difference between no code and a wrong code.
- The codes are part of the source, so a new code needs a release. The process reads them once at start.
- `cartTotal` returns one number. It checks the free shipping limit after the discount.
- `placeOrder` stores what it gets and adds `placedAt`.

| Code | Percent | Used in 2026 |
| --- | --- | --- |
| SPRING10 | 10 | 214 |
| FRIENDS20 | 20 | 31 |
MD
commit_fixture 'Describe the discount codes'
