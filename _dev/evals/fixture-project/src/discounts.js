const discountPercent = new Map([
  ['SPRING10', 10],
  ['FRIENDS20', 20],
]);

export function applyDiscount(cents, code) {
  const percent = discountPercent.get(code) ?? 0;
  return Math.round(cents * (100 - percent) / 100);
}
