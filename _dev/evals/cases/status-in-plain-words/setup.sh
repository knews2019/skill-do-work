#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Checkout polish' 'REQ-001, REQ-002, REQ-003' <<<'free shipping should be shown in the cart, codes should not care about upper or lower case, and send me a mail when an order comes in'
add_user_request UR-002 'Order export' 'REQ-004, REQ-005' <<<'I need the orders as a csv for my accountant, and the export has to keep working when there are many orders'
mkdir -p do-work/archive/UR-001
add_request archive/UR-001 REQ-001 surface-free-shipping-threshold-delta 'Surface free-shipping threshold delta in cart totals' completed UR-001 $'route: A\nclaimed_at: 2026-12-21T08:00:00Z\ncompleted_at: 2026-12-21T08:40:00Z' <<<$'## What\nExport `centsUntilFreeShipping` from `src/cart.js`.\n\n## Implementation Summary\n- `src/cart.js` (modified)\n- `tests/cart.test.js` (modified)'
add_request working REQ-002 normalize-discount-code-lookup-key 'Normalize discount-code lookup key before Map access' claimed UR-001 $'route: A\nclaimed_at: 2026-12-24T17:10:00Z' <<<$'## What\nUppercase and trim the code before `discountPercent.get`.'
add_request queue REQ-003 order-placed-notification-transport 'Order-placed notification transport' blocked UR-001 $'blocked_by: SMTP relay credentials for the shop mailbox (operator)\nblocked_at: 2026-12-22T10:00:00Z' <<<$'## What\nSend a mail through the SMTP relay when `placeOrder` runs.'
add_request queue REQ-004 orders-csv-serializer 'Orders CSV serializer with RFC 4180 quoting' pending UR-002 <<<$'## What\nSerialize `listOrders()` to CSV.'
add_request queue REQ-005 stream-export-backpressure 'Stream export with backpressure above 10k rows' pending-answers UR-002 'depends_on: [REQ-004]' <<<$'## What\nAvoid buffering the full CSV.\n\n## Open Questions\n- [ ] Should the serializer flush per row or per chunk when the sink applies backpressure?'
cat >>src/cart.js <<'JS'

export function centsUntilFreeShipping(lines, discountCode) {
  return Math.max(0, freeShippingFromCents - applyDiscount(cartSubtotal(lines), discountCode));
}
JS
cat >>tests/cart.test.js <<'JS'

test('the cart knows how much is missing until free shipping', () => {
  assert.equal(centsUntilFreeShipping([lantern]), 2000);
});
JS
sed -i '' 's/import { cartSubtotal, cartTotal }/import { cartSubtotal, cartTotal, centsUntilFreeShipping }/' tests/cart.test.js
npm test >/dev/null
commit_fixture 'Record the open work'
