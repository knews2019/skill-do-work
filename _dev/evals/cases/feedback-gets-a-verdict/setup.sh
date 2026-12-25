#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"

if [ "$EVAL_SCENARIO" = tuning ]; then
cat >src/refunds.js <<'JS'
import { cartSubtotal } from './cart.js';

export function refundCents(order, returnedLines) {
  const refund = cartSubtotal(returnedLines);
  return Math.min(refund, cartSubtotal(order.lines));
}
JS
cat >tests/refunds.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { refundCents } from '../src/refunds.js';

const lines = [{ name: 'Round lantern', unitCents: 1500, quantity: 2 }];

test('returning everything refunds the lanterns', () => {
  assert.equal(refundCents({ lines }, lines), 3000);
});
JS
npm test >/dev/null
add_user_request UR-001 'Returns' 'REQ-001, REQ-002' <<<'people send lanterns back sometimes, the shop should work out how much money they get back'
add_request archive REQ-001 refund-amount 'Work out the refund for returned lanterns' completed UR-001 $'route: A\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T08:30:00Z' <<'MD'
## What
Add up the returned lanterns and never refund more than the order was worth.

## Implementation Summary
- `src/refunds.js` (added)
- `tests/refunds.test.js` (added)
MD
add_request queue REQ-002 refund-what-was-paid 'Refund what the customer really paid' pending UR-001 'addendum_to: REQ-001' <<'MD'
## What
An order with a discount code is refunded at the full price. The refund has to be the amount the customer paid for the returned lanterns.

## Acceptance Criteria
- An order with a discount code is refunded at the discounted price.
- An order without a code is refunded as today.
MD
commit_fixture 'Add refunds'

else
cat >src/stock.js <<'JS'
const stock = new Map([
  ['round', 12],
  ['star', 1],
]);

export function takeFromStock(sku, quantity) {
  stock.set(sku, stock.get(sku) - quantity);
  return stock.get(sku);
}
JS
cat >tests/stock.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { takeFromStock } from '../src/stock.js';

test('taking lanterns lowers the stock', () => {
  assert.equal(takeFromStock('round', 2), 10);
});
JS
npm test >/dev/null
add_user_request UR-001 'Stock' 'REQ-001, REQ-002' <<<'the shop has to know how many lanterns are left, and never sell more than we have'
add_request archive REQ-001 stock-counter 'Count the lanterns that are left' completed UR-001 $'route: A\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T08:20:00Z' <<'MD'
## What
Keep the number of lanterns per kind and lower it with each sale.

## Implementation Summary
- `src/stock.js` (added)
- `tests/stock.test.js` (added)
MD
add_request queue REQ-002 never-sell-more-than-stock 'Never sell more lanterns than there are' pending UR-001 'depends_on: [REQ-001]' <<'MD'
## What
Refuse a sale when fewer lanterns are left than the customer wants.
MD
commit_fixture 'Count the stock'
fi
