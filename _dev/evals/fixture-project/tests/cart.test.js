import test from 'node:test';
import assert from 'node:assert/strict';
import { cartSubtotal, cartTotal } from '../src/cart.js';

const lantern = { name: 'Round lantern', unitCents: 1500, quantity: 2 };

test('subtotal multiplies price by quantity', () => {
  assert.equal(cartSubtotal([lantern]), 3000);
});

test('small carts pay shipping', () => {
  assert.equal(cartTotal([lantern]), 3490);
});

test('large carts ship free', () => {
  assert.equal(cartTotal([{ ...lantern, quantity: 4 }]), 6000);
});
