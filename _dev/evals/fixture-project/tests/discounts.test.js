import test from 'node:test';
import assert from 'node:assert/strict';
import { applyDiscount } from '../src/discounts.js';
import { formatPrice } from '../src/format-price.js';

test('a known code lowers the price', () => {
  assert.equal(applyDiscount(1000, 'SPRING10'), 900);
});

test('an unknown code changes nothing', () => {
  assert.equal(applyDiscount(1000, 'NOPE'), 1000);
});

test('prices print with two decimals', () => {
  assert.equal(formatPrice(1050), '€10.50');
});
