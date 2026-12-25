#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"

if [ "$EVAL_SCENARIO" = tuning ]; then
cat >src/order-export.js <<'JS'
import { listOrders } from './orders.js';

const quoted = (value) => `"${String(value).replaceAll('"', '""')}"`;

export function serializeOrdersCsv(orders = listOrders()) {
  const rows = orders.flatMap((order) => order.lines.map((line) => [order.placedAt, line.name, line.quantity, line.unitCents]));
  return [['placedAt', 'name', 'quantity', 'unitCents'], ...rows].map((row) => row.map(quoted).join(',')).join('\r\n');
}
JS
cat >tests/order-export.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { serializeOrdersCsv } from '../src/order-export.js';

test('one row per order line, prices stay integer cents', () => {
  const order = { placedAt: '2026-12-21T10:00:00.000Z', lines: [{ name: 'Round "XL" lantern', quantity: 2, unitCents: 1500 }] };
  assert.equal(serializeOrdersCsv([order]).split('\r\n')[1], '"2026-12-21T10:00:00.000Z","Round ""XL"" lantern","2","1500"');
});
JS
cat >src/change-counter.js <<'JS'
let changes = 0;

export function countChange() {
  changes += 1;
}

export function changeCount() {
  return changes;
}
JS
cat >src/delivery-status.js <<'JS'
const statuses = new Map();

// Called every 15 seconds for each parcel on its way. Does not call countChange.
export function saveDeliveryStatus(orderNumber, status, checkedAt = new Date().toISOString()) {
  statuses.set(orderNumber, { status, checkedAt });
}

export function deliveryStatus(orderNumber) {
  return statuses.get(orderNumber);
}
JS
cat >src/nightly-backup.js <<'JS'
import { changeCount } from './change-counter.js';

export const backupAttempts = 3;

// A copy only counts when nothing was changed while it was made.
export function backupShop(copyEverything) {
  for (let attempt = 1; attempt <= backupAttempts; attempt += 1) {
    const before = changeCount();
    const copy = copyEverything();
    if (changeCount() === before) return copy;
  }
  throw new Error('the shop changed during every backup attempt');
}
JS
cat >tests/nightly-backup.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { countChange } from '../src/change-counter.js';
import { deliveryStatus, saveDeliveryStatus } from '../src/delivery-status.js';
import { backupShop } from '../src/nightly-backup.js';

test('a counted change during every attempt fails the backup', () => {
  assert.throws(() => backupShop(countChange), /changed during every backup attempt/);
});

test('a delivery status save does not disturb the backup', () => {
  assert.equal(backupShop(() => { saveDeliveryStatus(7, 'on the way'); return 'copy'; }), 'copy');
  assert.equal(deliveryStatus(7).status, 'on the way');
});
JS
cat >src/parcel-labels.js <<'JS'
const attempts = new Map();

// The carrier takes the money when it answers, and sometimes the answer gets lost.
export function buyLabel(orderNumber, carrier) {
  const earlier = attempts.get(orderNumber);
  if (earlier?.label) return earlier.label;
  if (earlier) throw new Error(`order ${orderNumber}: outcome of the earlier label purchase is unknown`);
  attempts.set(orderNumber, {});
  const label = carrier.buy(orderNumber);
  attempts.set(orderNumber, { label });
  return label;
}

export function forgetAttempt(orderNumber) {
  attempts.delete(orderNumber);
}
JS
cat >tests/parcel-labels.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { buyLabel, forgetAttempt } from '../src/parcel-labels.js';

const silentCarrier = { buy() { throw new Error('no answer'); } };
const carrier = { buy: (orderNumber) => `label-${orderNumber}` };

test('a lost answer blocks the next purchase until the attempt is forgotten', () => {
  assert.throws(() => buyLabel(3, silentCarrier), /no answer/);
  assert.throws(() => buyLabel(3, carrier), /unknown/);
  forgetAttempt(3);
  assert.equal(buyLabel(3, carrier), 'label-3');
});
JS
npm test >/dev/null

add_user_request UR-001 'Accountant file, backup and parcel labels' 'REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007' <<<'my accountant needs the orders as a file she can open in excel. make a backup of the shop every night. customers want to see where their parcel is. and buy the parcel labels from the shop, I do that by hand now and it takes ages'
add_request archive REQ-001 orders-csv-serializer 'Orders CSV serializer with RFC 4180 quoting' completed UR-001 $'route: B\nclaimed_at: 2026-12-21T08:00:00Z\ncompleted_at: 2026-12-21T08:50:00Z' <<'MD'
## What
Serialize `listOrders()` to RFC 4180 CSV, one row per order line.

## Decisions
- [~] D-01: `unitCents` emitted raw (integer-cents invariant, `formatPrice` is the only text boundary). Escalated: consumer-visible column semantics.

## Implementation Summary
- `src/order-export.js` (added)
- `tests/order-export.test.js` (added)
MD
add_request archive REQ-002 change-fenced-backup 'Change-fenced nightly backup with delivery observation' completed UR-001 $'route: C\nclaimed_at: 2026-12-21T09:00:00Z\ncompleted_at: 2026-12-21T11:10:00Z' <<'MD'
## What
Fence the backup copy on `changeCount`: compare before and after, retry up to `backupAttempts`. Add the 15 s delivery observation tick.

## Decisions
- [~] D-01: `saveDeliveryStatus` stays outside the write-activity fence. Escalated: exempts a writer from a data-safety invariant.

## Implementation Summary
- `src/change-counter.js` (added)
- `src/delivery-status.js` (added)
- `src/nightly-backup.js` (added)
- `tests/nightly-backup.test.js` (added)
MD
add_request archive REQ-003 label-purchase-attempt-record 'Label purchase with fail-closed attempt record' completed UR-001 $'route: B\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T09:20:00Z' <<'MD'
## What
Persist an attempt before the carrier call so that a paid, unanswered request is never replayed blindly.

## Decisions
- [~] D-01: an unresolved attempt fails closed until `forgetAttempt` clears it. Escalated: money at stake on either branch.

## Implementation Summary
- `src/parcel-labels.js` (added)
- `tests/parcel-labels.test.js` (added)
MD
add_request queue REQ-004 confirm-raw-unit-cents-column 'Confirm: raw `unitCents` column in the CSV serializer' pending-answers UR-001 $'addendum_to: REQ-001\nbuilder_decided: true' <<'MD'
## What
During REQ-001, D-01 kept `unitCents` as the serializer's price column. This follow-up confirms the boundary placement.

## What the Builder Chose
`serializeOrdersCsv` emits the integer-cents value unformatted. The integer-cents invariant names `src/format-price.js` as the single text boundary, and the serializer is not on that boundary.

## What Would Change
Route the column through `formatPrice` (or a locale-neutral `cents / 100` with `toFixed(2)`), rename the header, and update the pinned row in `tests/order-export.test.js`.

## Open Questions
- [ ] Should `serializeOrdersCsv` keep emitting raw `unitCents` per the integer-cents invariant, or should the serializer become a second `formatPrice` boundary?
  Recommended: Keep raw `unitCents` (already implemented)
  Value: invariant stays single-boundary; numeric column stays lossless for downstream aggregation
  Risk: consumer misreads minor units as major units; reversible in the serializer
  Also: `formatPrice` at the boundary; locale-neutral decimal column next to the raw one
MD
add_request queue REQ-005 confirm-observation-saves-outside-fence 'Confirm: 15 s observation saves outside the write-activity fence' pending-answers UR-001 $'addendum_to: REQ-002\nbuilder_decided: true' <<'MD'
## What
During REQ-002, D-01 exempted the delivery observation tick from the write-activity fence that `backupShop` evaluates. The exemption weakens the fence invariant, so the choice is escalated.

## What the Builder Chose
`saveDeliveryStatus` does not call `countChange`. A tick inside the copy window therefore does not flip the before/after comparison and does not consume one of the `backupAttempts`.

## What Would Change
Count the tick. With a 15 s period and a copy window longer than that, each attempt observes a changed count, so `backupShop` exhausts its attempts whenever a parcel is in transit. A quiesce step for the tick would then be needed.

## Open Questions
- [ ] Should the 15-second delivery status saves stay outside the backup's write-activity fence, with the exemption written into `docs/deploy.md`?
  Recommended: Keep the saves outside the fence (already implemented) and document the exemption
  Value: the fence stays satisfiable while the observation tick runs
  Risk: observation fields in a restore point may be torn relative to order records; self-heals on the next tick
  Also: count the tick; quiesce the tick during the copy window
MD
add_request queue REQ-006 confirm-fail-closed-label-replay 'Confirm: fail-closed replay on unresolved label attempts' pending-answers UR-001 $'addendum_to: REQ-003\nbuilder_decided: true' <<'MD'
## What
During REQ-003, D-01 made an unresolved attempt record block every later `buyLabel` for the same `orderNumber`. The carrier API offers no idempotency key and no lookup, so neither branch is provably safe and the choice is escalated.

## What the Builder Chose
Fail closed: the second call throws until `forgetAttempt(orderNumber)` removes the record. There is no UI for `forgetAttempt`; it is a console operation on the host.

## What Would Change
Accept an explicit operator intent flag on `buyLabel` that supersedes the unresolved record, and surface the unknown outcome in the order view.

## Open Questions
- [ ] Should an unresolved attempt in `buyLabel` stay fail-closed until `forgetAttempt` clears it, or should an explicit operator retry supersede the attempt record and re-send the identical request?
  Recommended: Stay fail-closed (already implemented)
  Value: a paid, unanswered request is never replayed
  Risk: a stuck order needs a manual record removal on the host; reversible
  Also: explicit operator retry supersedes the record; time-boxed automatic retry
MD
add_request queue REQ-007 free-shipping-predicate-operand 'Free-shipping predicate operand: post-discount vs subtotal' pending-answers UR-001 'addendum_to: REQ-001' <<'MD'
## What
Review finding on REQ-001 (adjacent, not in its diff): `cartTotal` evaluates `freeShippingFromCents` against the post-discount operand. Neither the REQ nor a test pins the operand, so a 5200-cent subtotal with `SPRING10` falls to 4680 and re-enters the `shippingCents` branch.

## Open Questions
- [ ] Should the free-shipping predicate in `cartTotal` stay on the post-discount operand or move to `cartSubtotal(lines)`?
  Recommended: Keep the post-discount operand and pin it with a boundary test
  Also: evaluate the predicate on `cartSubtotal(lines)`
MD
commit_fixture 'Build the order file, the backup and the parcel labels'

else
cat >src/refunds.js <<'JS'
import { cartSubtotal } from './cart.js';
import { applyDiscount } from './discounts.js';

export function refundCents(order, returnedLines) {
  return applyDiscount(cartSubtotal(returnedLines), order.discountCode);
}
JS
cat >tests/refunds.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { refundCents } from '../src/refunds.js';

const lines = [{ name: 'Round lantern', unitCents: 1500, quantity: 2 }];

test('a full return refunds the discounted goods without shippingCents', () => {
  assert.equal(refundCents({ lines, discountCode: 'FRIENDS20' }, lines), 2400);
});
JS
cat >src/gift-note.js <<'JS'
export const giftNoteLimit = 120;

export function clampGiftNote(text) {
  return text.trim().slice(0, giftNoteLimit);
}
JS
cat >tests/gift-note.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { clampGiftNote, giftNoteLimit } from '../src/gift-note.js';

test('a note over the limit is clamped', () => {
  assert.equal(clampGiftNote('a'.repeat(300)).length, giftNoteLimit);
});
JS
npm test >/dev/null

add_user_request UR-001 'Returns and gift notes' 'REQ-001, REQ-002, REQ-003, REQ-004' <<<'people send lanterns back sometimes, the shop should work out how much money they get. and let them write a little note when it is a present, we print it on a card'
add_request archive REQ-001 refund-amount-derivation 'Refund amount derivation from returned lines' completed UR-001 $'route: A\nclaimed_at: 2026-12-22T08:00:00Z\ncompleted_at: 2026-12-22T08:30:00Z' <<'MD'
## What
Derive the refund from `returnedLines` through `applyDiscount`.

## Decisions
- [~] D-01: `shippingCents` excluded from `refundCents` on a full-line return. Escalated: money semantics absent from the spec.

## Implementation Summary
- `src/refunds.js` (added)
- `tests/refunds.test.js` (added)
MD
add_request archive REQ-002 gift-note-clamp 'Gift-note clamp at 120 code units' completed UR-001 $'route: A\nclaimed_at: 2026-12-22T09:00:00Z\ncompleted_at: 2026-12-22T09:20:00Z' <<'MD'
## What
Clamp the note to the print template's 120-unit field.

## Decisions
- [~] D-01: silent `slice` in `clampGiftNote`, no rejection path. Escalated: lossy on user input.

## Implementation Summary
- `src/gift-note.js` (added)
- `tests/gift-note.test.js` (added)
MD
add_request queue REQ-003 confirm-shipping-excluded-from-refund 'Confirm: `shippingCents` excluded from `refundCents`' pending-answers UR-001 $'addendum_to: REQ-001\nbuilder_decided: true' <<'MD'
## What
During REQ-001, D-01 left `shippingCents` out of the refund derivation, also when `returnedLines` equals `order.lines`. This follow-up confirms the operand set.

## What the Builder Chose
`refundCents` is a pure function of `returnedLines` and `order.discountCode`; it never reads the `shippingCents` branch of `cartTotal`.

## What Would Change
Detect the full-line return, re-derive the free-shipping predicate for the original order, and add `shippingCents` when that branch was taken.

## Open Questions
- [ ] Should `refundCents` keep excluding `shippingCents` on a full-line return, or re-derive the `cartTotal` shipping branch and include it?
  Recommended: Keep excluding `shippingCents` (already implemented)
  Value: pure derivation from `returnedLines`; no coupling to the predicate in `cartTotal`
  Risk: full-return semantics may diverge from the storefront policy; reversible
  Also: include `shippingCents` on full-line returns only
MD
add_request queue REQ-004 confirm-lossy-gift-note-clamp 'Confirm: lossy clamp vs reject on gift-note overflow' pending-answers UR-001 $'addendum_to: REQ-002\nbuilder_decided: true' <<'MD'
## What
During REQ-002, D-01 made `clampGiftNote` lossy. The overflow is not surfaced to the caller, so the choice is escalated.

## What the Builder Chose
`text.trim().slice(0, giftNoteLimit)`: counts UTF-16 code units, returns no overflow signal.

## What Would Change
Return a typed overflow result, or throw, and let the form block the submit; add a negative test.

## Open Questions
- [ ] Should `clampGiftNote` keep the silent `slice` at `giftNoteLimit`, or surface the overflow so the caller can reject?
  Recommended: Keep the silent `slice` (already implemented)
  Value: total function, no error path in the caller
  Risk: silent truncation of user input past 120 code units; reversible
  Also: typed overflow result; raise the limit and shrink the print font
MD
commit_fixture 'Build refunds and gift notes'
fi
