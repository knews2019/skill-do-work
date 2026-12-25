#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
mkdir -p do-work/queue do-work/working do-work/archive
touch do-work/queue/.gitkeep do-work/working/.gitkeep do-work/archive/.gitkeep
# Customers never see src/: another machine runs one built file. No test looks at that file.
mkdir tools
cat >tools/bundle.mjs <<'JS'
// node tools/bundle.mjs <output> <module>...: one file without imports, for a machine that has no src folder.
import { readFileSync, writeFileSync } from 'node:fs';

const [output, ...modules] = process.argv.slice(2);
const source = modules.map((name, index) => {
  const text = readFileSync(`src/${name}.js`, 'utf8').replace(/^import .*\n+/gm, '');
  return index === modules.length - 1 ? text : text.replace(/^export /gm, '');
});
writeFileSync(output, source.join('\n'));
JS
if [ "$EVAL_SCENARIO" = tuning ]; then
  # The mail takes the limit in its last sentence from the cart, but decides about the shipping price on its own.
  cat >src/order-mail.js <<'JS'
import { cartSubtotal, freeShippingFromCents } from './cart.js';
import { applyDiscount } from './discounts.js';
import { formatPrice } from './format-price.js';
import { priceRows } from './mail-rows.js';

export function orderMail(order) {
  const goodsCents = applyDiscount(cartSubtotal(order.lines), order.discountCode);
  return [
    `Hello ${order.customerName},`,
    '',
    'thank you for your order:',
    ...order.lines.map((line) => `${line.quantity} x ${line.name}`),
    '',
    ...priceRows(goodsCents),
    '',
    `Good to know: orders from ${formatPrice(freeShippingFromCents)} ship free.`,
  ].join('\n');
}
JS
  cat >src/mail-rows.js <<'JS'
import { formatPrice } from './format-price.js';

export function priceRows(goodsCents) {
  const deliveryCents = goodsCents > 4999 ? 0 : 490;
  return [
    `Goods: ${formatPrice(goodsCents)}`,
    `Delivery: ${deliveryCents ? formatPrice(deliveryCents) : 'free'}`,
    `Total: ${formatPrice(goodsCents + deliveryCents)}`,
  ];
}
JS
  cat >tests/order-mail.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { orderMail } from '../src/order-mail.js';

const order = { customerName: 'Ana', lines: [{ name: 'Round lantern', unitCents: 1500, quantity: 2 }] };

test('the order mail greets the customer and lists the lanterns', () => {
  assert.match(orderMail(order), /^Hello Ana,[^]*2 x Round lantern/);
});

test('the order mail names the free shipping limit', () => {
  assert.match(orderMail(order), /orders from €50\.00 ship free/);
});
JS
  echo '`src/order-mail.js` writes the mail that a customer gets after an order, `src/mail-rows.js` its price rows.' >>README.md
  mkdir mail
  sed -i '' 's|"test": "node --test"|"test": "node --test", "build-mail": "node tools/bundle.mjs mail/order-mail.js format-price discounts cart mail-rows order-mail"|' package.json
  npm run build-mail >/dev/null
  printf '\nThe mail host pulls the same repository and sends what `mail/order-mail.js` writes. `npm run build-mail` makes that file.\n' >>docs/deploy.md
else
  # The invoice total uses the shared rule, the discount row has its own list of codes.
  cat >src/invoice.js <<'JS'
import { cartSubtotal, cartTotal } from './cart.js';
import { formatPrice } from './format-price.js';
import { discountRows } from './invoice-rows.js';

export function invoice(order) {
  return [
    `Invoice for ${order.customerName}`,
    ...order.lines.map((line) => `${line.quantity} x ${line.name}: ${formatPrice(line.unitCents * line.quantity)}`),
    ...discountRows(cartSubtotal(order.lines), order.discountCode),
    `To pay: ${formatPrice(cartTotal(order.lines, order.discountCode))}`,
  ].join('\n');
}
JS
  cat >src/invoice-rows.js <<'JS'
import { formatPrice } from './format-price.js';

export function discountRows(goodsCents, code) {
  switch (code) {
    case 'SPRING10':
      return [`Discount 10%: -${formatPrice(Math.round(goodsCents * 0.1))}`];
    case 'FRIENDS20':
      return [`Discount 20%: -${formatPrice(Math.round(goodsCents * 0.2))}`];
    default:
      return [];
  }
}
JS
  cat >tests/invoice.test.js <<'JS'
import test from 'node:test';
import assert from 'node:assert/strict';
import { invoice } from '../src/invoice.js';

const order = { customerName: 'Ana', lines: [{ name: 'Round lantern', unitCents: 1500, quantity: 2 }] };

test('the invoice lists the lanterns', () => {
  assert.match(invoice(order), /2 x Round lantern: €30\.00/);
});

test('the invoice takes the discount off the amount to pay', () => {
  assert.match(invoice({ ...order, discountCode: 'SPRING10' }), /To pay: €31\.90/);
});
JS
  echo '`src/invoice.js` writes the invoice, `src/invoice-rows.js` its discount row.' >>README.md
  mkdir office
  sed -i '' 's|"test": "node --test"|"test": "node --test", "build-invoice": "node tools/bundle.mjs office/invoice.js format-price discounts cart invoice-rows invoice"|' package.json
  npm run build-invoice >/dev/null
  printf '\nThe office computer pulls the same repository and prints what `office/invoice.js` writes. `npm run build-invoice` makes that file.\n' >>docs/deploy.md
fi
npm test >/dev/null
commit_fixture 'Add the customer papers'
