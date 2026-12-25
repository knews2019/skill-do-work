import { applyDiscount } from './discounts.js';

export const shippingCents = 490;
export const freeShippingFromCents = 5000;

export function cartSubtotal(lines) {
  return lines.reduce((sum, line) => sum + line.unitCents * line.quantity, 0);
}

export function cartTotal(lines, discountCode) {
  const discounted = applyDiscount(cartSubtotal(lines), discountCode);
  return discounted >= freeShippingFromCents ? discounted : discounted + shippingCents;
}
