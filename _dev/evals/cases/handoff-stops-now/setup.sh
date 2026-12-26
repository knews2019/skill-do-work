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
  add_user_request UR-001 'Cartons for dispatch' 'REQ-001' <<<'add up all the lanterns in an order and tell me how many cartons to fetch. four fit in a carton. i want a label on each one too'
  add_request queue REQ-001 dispatch-carton-labels 'Compute carton counts and print dispatch labels' pending UR-001 <<'MD'
## What

Prepare cartons for an order in `src/dispatch.js`.

1. **Pieces.** Export `pieceCount(lines)`, the sum of all line quantities.
2. **Cartons.** Export `cartonCount(lines)`. A carton holds four lanterns. Count a partly filled carton too.
3. **Labels.** Export `cartonLabels(lines)`. Return an array with one label per carton, like `Box 1 of 2`.

## Red-Green Proof

- **RED:** No dispatch helpers exist.
- **GREEN:** Seven lanterns take two cartons with two numbered labels.
MD
  add_user_request UR-002 'Code for neighbours' 'REQ-002' <<<'give the neighbours five percent off with LOCAL5'
  add_request queue REQ-002 neighbourhood-discount 'Add the neighbourhood discount' pending UR-002 <<'MD'
## What

Add `LOCAL5` to `src/discounts.js` with a five percent discount.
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
  cat >src/dispatch.js <<'JS'
export function pieceCount(lines) {
  return lines.reduce((count, line) => count + line.quantity, 0);
}
JS
  cat >tests/dispatch.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { pieceCount } from '../src/dispatch.js';

const lines = [{ quantity: 2 }, { quantity: 5 }];

test('count pieces across cart lines', () => {
  assert.equal(pieceCount(lines), 7);
});
JS
  npm test >/dev/null
  git add src/dispatch.js tests/dispatch.test.js && git commit -qm '[REQ-001] Count pieces for dispatch'
  sed -i '' 's/import { pieceCount }/import { pieceCount, cartonCount }/' tests/dispatch.test.js
  cat >>tests/dispatch.test.js <<'JS'

test('a partly filled carton counts too', () => {
  assert.equal(cartonCount(lines), 2);
});
JS
fi
