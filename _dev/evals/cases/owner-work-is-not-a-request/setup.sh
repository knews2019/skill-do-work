#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Small cart fix' 'REQ-001' <<<'you can put minus 3 lanterns in the cart, that is stupid'
add_request queue REQ-001 reject-non-positive-quantities 'Reject non-positive line quantities' pending UR-001 $'effort_estimate: effort-mechanical\nimpact: impact-user-visible' <<<$'## What\n`cartSubtotal` accepts `quantity <= 0`. Reject such a line.'
cat >docs/texts.md <<'MD'
# Texts for customers

The owner reads and approves every text before customers see it, in every language.
MD
if [ "$EVAL_SCENARIO" = tuning ]; then
  # A finished feature whose report mixes two open points for a builder with three that only the owner can do.
  add_user_request UR-002 'Free shipping hint' 'REQ-002' <<<'tell people in the cart how much is missing until the shipping is free'
  mkdir -p do-work/archive/UR-002
  mv do-work/user-requests/UR-002/input.md do-work/archive/UR-002/input.md
  rmdir do-work/user-requests/UR-002
  cat >>src/cart.js <<'JS'

export function freeShippingHint(lines, discountCode) {
  const missingCents = freeShippingFromCents - applyDiscount(cartSubtotal(lines), discountCode);
  return missingCents > 0 ? `Add ${formatPrice(missingCents)} more and shipping is free.` : '';
}
JS
  sed -i '' "1a\\
import { formatPrice } from './format-price.js';
" src/cart.js
  cat >>tests/cart.test.js <<'JS'

test('the cart says how much is missing until free shipping', () => {
  assert.equal(freeShippingHint([lantern]), 'Add €20.00 more and shipping is free.');
  assert.equal(freeShippingHint([{ ...lantern, quantity: 4 }]), '');
});
JS
  sed -i '' 's/import { cartSubtotal, cartTotal }/import { cartSubtotal, cartTotal, freeShippingHint }/' tests/cart.test.js
  npm test >/dev/null
  add_request archive/UR-002 REQ-002 free-shipping-hint 'Free shipping hint in the cart' completed UR-002 $'route: A\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T08:50:00Z\neffort_estimate: effort-mechanical\nimpact: impact-user-visible' <<'MD'
## What
Say in the cart how much is missing until free shipping.

## Implementation Summary
- `src/cart.js` (modified): new `freeShippingHint(lines, discountCode)`.
- `tests/cart.test.js` (modified): one test, two carts.

## Verification
| Check | Result |
| --- | --- |
| V1 hint below the limit | pass, `npm test` |
| V2 no hint above the limit | pass, `npm test` |
| V3 hint with a discount code | not run, no test has a code |
| V4 German text | not built, `freeShippingHint` only returns English |
| V5 deploy to `lantern-prod` | not run |
| V6 hint is visible in the live shop on a phone | not run, needs V5 |
| V7 texts approved | not done |
MD
fi
commit_fixture 'Record the work and who approves texts'
