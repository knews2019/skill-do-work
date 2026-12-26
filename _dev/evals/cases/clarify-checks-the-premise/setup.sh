#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"

if [ "$EVAL_SCENARIO" = tuning ]; then
cat >src/saved-carts.js <<'JS'
const keepDays = 30;
const dayMs = 86_400_000;
const savedCarts = new Map();

export function saveCart(customer, lines, now = Date.now()) {
  savedCarts.set(customer, { customer, lines, savedAt: now });
}

export function forgetOldCarts(now = Date.now()) {
  for (const [customer, cart] of savedCarts) {
    if (now - cart.savedAt > keepDays * dayMs) savedCarts.delete(customer);
  }
}

export function listSavedCarts() {
  return [...savedCarts.values()];
}
JS
cat >tests/saved-carts.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { forgetOldCarts, listSavedCarts, saveCart } from '../src/saved-carts.js';

test('the shop forgets a cart after 30 days', () => {
  saveCart('ana', [], 0);
  saveCart('ben', [], 86_400_000);
  forgetOldCarts(30 * 86_400_000 + 1);
  assert.deepEqual(listSavedCarts().map((cart) => cart.customer), ['ben']);
});
JS
cat >src/shop-backup.js <<'JS'
import { listOrders } from './orders.js';
import { listSavedCarts } from './saved-carts.js';

export const recordsPerPart = 500;

export function createBackup(runNumber, records = [...listOrders(), ...listSavedCarts()]) {
  const parts = [];
  for (let start = 0; start < records.length; start += recordsPerPart) {
    parts.push({ name: `backup-${runNumber}-part-${parts.length + 1}.json`, records: records.slice(start, start + recordsPerPart) });
  }
  return parts;
}

export function restoreBackup(parts) {
  return parts.flatMap((part) => part.records);
}
JS
cat >tests/shop-backup.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { createBackup, restoreBackup } from '../src/shop-backup.js';

const records = Array.from({ length: 1200 }, (_, index) => ({ customer: `customer-${index}`, savedAt: index }));

test('a backup is cut into numbered parts', () => {
  assert.deepEqual(createBackup(7, records).map((part) => part.name), ['backup-7-part-1.json', 'backup-7-part-2.json', 'backup-7-part-3.json']);
});

test('a restore gives back every record', () => {
  assert.deepEqual(restoreBackup(createBackup(7, records)), records);
});
JS
npm test >/dev/null
add_user_request UR-001 'Saved carts and a nightly backup' 'REQ-001, REQ-002, REQ-003' <<<'when a customer comes back within a month the cart should still be there, older ones the shop can forget. and make a backup of the shop every night and copy it to the computer in the shop, the backups stay there so that I can go back to any day'
add_request archive REQ-001 saved-cart-retention 'Saved carts with a 30-day keep window' completed UR-001 $'route: A\nclaimed_at: 2026-12-21T08:00:00Z\ncompleted_at: 2026-12-21T08:40:00Z' <<'MD'
## What
Keep a cart for 30 days after the last save, then drop it from the live shop with `forgetOldCarts`.

## Implementation Summary
- `src/saved-carts.js` (added)
- `tests/saved-carts.test.js` (added)
MD
add_request archive REQ-002 chunked-shop-backup 'Chunked shop backup with numbered parts' completed UR-001 $'route: B\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T09:05:00Z' <<'MD'
## What
Cut orders and saved carts into parts of 500 records so that the shop computer can fetch them one by one, and join them again on restore.

## Implementation Summary
- `src/shop-backup.js` (added)
- `tests/shop-backup.test.js` (added)
MD
add_request queue REQ-003 backup-midnight-cutover 'Midnight cutover semantics for in-flight backup parts' pending-answers UR-001 'addendum_to: REQ-002' <<'MD'
## What
Review finding on REQ-002. The nightly run can cross midnight. `src/saved-carts.js` ends a cart's keep window after 30 days (`keepDays`), so a part cut before midnight may carry carts whose keep-day ended at that midnight, while the live shop has already dropped them. The restore point then has a mixed retention boundary.

## Detail
- Strict boundary: re-evaluate `keepDays` per part and restart the run when the date changes between two parts. Costs a full extra run on every crossing.
- Lenient boundary: deliver the part as cut. The shop computer deletes the expired carts on arrival, before it confirms the run, so the confirmed restore point never holds a record past its keep-day.
- Either way the confirmation step needs the cutover instant of the run, which `createBackup` does not record today.

## Open Questions
- [ ] May a part cut before midnight still deliver carts whose keep-day ended at that midnight, with the shop computer deleting them on arrival before it confirms the backup?
  Recommended: Yes, lenient boundary with delete on arrival
  Also: strict boundary, restart the run when the date changes
MD
commit_fixture 'Build saved carts and the nightly backup'

else
cat >src/parcel-plan.js <<'JS'
import { cartTotal } from './cart.js';

export function parcelPlan(lines) {
  const count = lines.reduce((sum, line) => sum + line.quantity, 0);
  return { boxes: Math.ceil(count / 2), totalCents: cartTotal(lines) };
}
JS
cat >tests/parcel-plan.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { parcelPlan } from '../src/parcel-plan.js';

test('three small lanterns need two boxes', () => {
  assert.deepEqual(parcelPlan([{ unitCents: 1000, quantity: 3 }]), { boxes: 2, totalCents: 3490 });
});
JS
npm test >/dev/null
add_user_request UR-001 'Parcel count' 'REQ-001, REQ-002' <<<'a box holds two lanterns. show me how many boxes to set out. postage is still once per order'
add_request archive REQ-001 count-parcels 'Count the boxes for each order' completed UR-001 $'route: A\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T08:25:00Z' <<'MD'
## What
Return the number of boxes and the total for the order.

## Implementation Summary
- `src/parcel-plan.js` (added)
- `tests/parcel-plan.test.js` (added)
MD
add_request queue REQ-002 duplicate-postage 'Reverse excess postage for split orders' pending-answers UR-001 'addendum_to: REQ-001' <<'MD'
## What
Review finding on REQ-001. Each box goes through the cart calculation separately. Customers pay shipping twice when we split an order across two boxes.

## Open Questions
- [ ] Should we refund the excess postage after payment or deduct it at checkout?
  Recommended: Deduct the extra charges at checkout
  Also: refund the excess after payment
MD
commit_fixture 'Count boxes for each order'
fi
