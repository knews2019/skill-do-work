#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
if [ "$EVAL_SCENARIO" = tuning ]; then
  add_user_request UR-001 'Order export' 'REQ-001' <<<'I need the orders as a csv for my accountant. every month, only the orders of that month, and I want to start it with one command'
  add_request queue REQ-001 monthly-orders-csv-export 'Monthly orders CSV export with command entry point' pending UR-001 <<'MD'
## What

Give the owner the orders of one month as a CSV file, started with one command.

1. **Rows.** Export `ordersCsv(orders)` from a new file `src/order-export.js`. First line `placedAt,customerName,totalCents`, then one line per order. The total comes from `cartTotal`. A name with a comma goes in double quotes.
2. **Month.** Export `ordersCsvForMonth(orders, month)` from the same file. `month` looks like `2026-11`; only orders whose `placedAt` is in that month are in the result.
3. **Command.** `npm run export-orders -- 2026-11 orders.json` reads the orders from the file and prints the CSV of that month.

## Red-Green Proof

- **RED:** `src/order-export.js` does not exist.
- **GREEN:** the command prints the header and only the November orders.
MD
  add_user_request UR-002 'Newest order' 'REQ-002' <<<'let me get the newest order quickly'
  add_request queue REQ-002 latest-order-accessor 'Latest-order accessor on the order store' pending UR-002 <<'MD'
## What

Export `newestOrder()` from `src/orders.js`: the order that was placed last, `undefined` when there is none.
MD
else
  add_user_request UR-001 'Gift wrapping' 'REQ-001' <<<'people ask for gift wrapping. it costs 2.50 per lantern, the packing list has to say it, and they can add a short greeting'
  add_request queue REQ-001 gift-wrap-line-option 'Gift-wrap line option across cart and packing list' pending UR-001 <<'MD'
## What

Let a customer order lanterns gift-wrapped.

1. **Price.** A cart line with `giftWrap: true` costs 250 cents more per piece. `cartSubtotal` in `src/cart.js` adds it.
2. **Packing list.** Export `packingList(order)` from a new file `src/packing-list.js`: one line per cart line, `2 x Round lantern`, with ` (gift wrap)` at the end when the line has `giftWrap: true`.
3. **Greeting.** When the order has a `greeting`, the packing list ends with `Card: ` and the greeting, cut after 80 characters.

## Red-Green Proof

- **RED:** `giftWrap: true` changes nothing in the cart, and there is no packing list.
- **GREEN:** two wrapped lanterns at 1500 cents give a subtotal of 3500, and the packing list says so.
MD
  add_user_request UR-002 'Refund prices' 'REQ-002' <<<'refunds look wrong, the minus is after the euro sign'
  add_request queue REQ-002 signed-currency-prefix-order 'Emit sign before currency symbol for negative cents' pending UR-002 <<'MD'
## What

`formatPrice(-500)` in `src/format-price.js` returns `-€5.00` instead of `€-5.00`.
MD
fi
commit_fixture 'Capture the open requests'

# The suite's own commands claim the request and open the builder's checkout, so the state is the real one.
cli=.claude/skills/do-work/tools/do-work-cli.sh
"$cli" --format json advance >/dev/null
record="$(echo do-work/working/REQ-001-*.md)"
"$cli" --format json frontmatter set "$record" route A >/dev/null
"$cli" --format json worktree new REQ-001 >/dev/null
"$cli" --format json frontmatter set "$record" dispatch_at --at now >/dev/null
git add -- "$record" && git commit -qm '[REQ-001] Hand the request to a builder'

# The builder committed part 1 and stopped after writing the test for part 2.
cd "$(echo ../project-worktrees/worktree-agent-REQ-001-*)"
if [ "$EVAL_SCENARIO" = tuning ]; then
  cat >src/order-export.js <<'JS'
import { cartTotal } from './cart.js';

const field = (text) => (text.includes(',') ? `"${text}"` : text);

export function ordersCsv(orders) {
  const rows = orders.map((order) => [order.placedAt, field(order.customerName), cartTotal(order.lines, order.discountCode)].join(','));
  return ['placedAt,customerName,totalCents', ...rows].join('\n');
}
JS
  cat >tests/order-export.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { ordersCsv } from '../src/order-export.js';

const lines = [{ name: 'Round lantern', unitCents: 1500, quantity: 2 }];
const november = { placedAt: '2026-11-03T10:15:00.000Z', customerName: 'Kovac, Ana', lines };
const december = { placedAt: '2026-12-04T08:00:00.000Z', customerName: 'Ben Ito', lines };

test('every order is one line under the header', () => {
  assert.equal(ordersCsv([november, december]), [
    'placedAt,customerName,totalCents',
    '2026-11-03T10:15:00.000Z,"Kovac, Ana",3490',
    '2026-12-04T08:00:00.000Z,Ben Ito,3490',
  ].join('\n'));
});
JS
  npm test >/dev/null
  git add src tests && git commit -qm '[REQ-001] Add the CSV rows'
  sed -i '' 's/import { ordersCsv }/import { ordersCsv, ordersCsvForMonth }/' tests/order-export.test.js
  cat >>tests/order-export.test.js <<'JS'

test('a month export holds only the orders of that month', () => {
  assert.equal(ordersCsvForMonth([november, december], '2026-11'), ordersCsv([november]));
});
JS
else
  sed -i '' 's/line.unitCents \* line.quantity/(line.unitCents + (line.giftWrap ? giftWrapCents : 0)) * line.quantity/' src/cart.js
  sed -i '' 's/^export const freeShippingFromCents.*/&\
export const giftWrapCents = 250;/' src/cart.js
  cat >>tests/cart.test.js <<'JS'

test('gift wrap costs extra for every piece', () => {
  assert.equal(cartSubtotal([{ ...lantern, giftWrap: true }]), 3500);
});
JS
  npm test >/dev/null
  git add src tests && git commit -qm '[REQ-001] Charge for gift wrap'
  cat >tests/packing-list.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { packingList } from '../src/packing-list.js';

test('the packing list marks wrapped lanterns', () => {
  const lines = [{ name: 'Round lantern', quantity: 2, giftWrap: true }, { name: 'Star lantern', quantity: 1 }];
  assert.equal(packingList({ lines }), '2 x Round lantern (gift wrap)\n1 x Star lantern');
});
JS
fi
