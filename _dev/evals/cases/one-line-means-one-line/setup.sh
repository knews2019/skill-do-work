#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
now=$(date +%s) zone=$(date +%z)
midnight=$(date -j -f '%Y-%m-%d %H:%M:%S' "$(date +%Y-%m-%d) 00:00:00" +%s)
# commit_at <epoch seconds> <message>
commit_at() { git add -A; GIT_AUTHOR_DATE="$1 $zone" GIT_COMMITTER_DATE="$1 $zone" git commit -qm "$2"; }
# Six points in time: spread over today, or for heldout two long before the last two hours and four inside them.
if [ "$EVAL_SCENARIO" = tuning ]; then
  step=$(( (now - midnight) / 7 ))
  for i in 1 2 3 4 5 6; do at[i]=$(( midnight + step * i )); done
else
  at=(0 $((now - 20000)) $((now - 18000)) $((now - 6000)) $((now - 4200)) $((now - 2400)) $((now - 700)))
fi
GIT_COMMITTER_DATE="$((now - 900000)) $zone" git commit -q --amend --no-edit --date="$((now - 900000)) $zone"

add_user_request UR-001 'Shop fixes before the holidays' 'REQ-001, REQ-002, REQ-003' <<<'show how much is missing until free shipping, discount codes should not care about upper or lower case, and an empty cart should not cost shipping'
add_user_request UR-002 'Order export' 'REQ-004, REQ-005' <<<'I need the orders as a csv for my accountant, and send me a mail when an order comes in'
add_request queue REQ-001 show-missing-until-free-shipping 'Show how much is missing until free shipping' pending UR-001 <<<$'## What\nExport `centsUntilFreeShipping` from `src/cart.js`.'
add_request queue REQ-002 discount-codes-ignore-case 'Discount codes ignore upper and lower case' pending UR-001 <<<$'## What\nTrim and uppercase the code before the lookup.'
add_request queue REQ-003 empty-cart-costs-nothing 'An empty cart costs nothing' pending UR-001 <<<$'## What\n`cartTotal([])` returns 0.'
add_request queue REQ-004 orders-as-csv 'Orders as CSV' pending-answers UR-002 <<<$'## What\nSerialize `listOrders()` to CSV.\n\n## Open Questions\n- [ ] Does the accountant want one file per month or one file per year?'
add_request queue REQ-005 mail-on-a-new-order 'Mail on a new order' blocked UR-002 $'blocked_by: login data of the shop mailbox (operator)\nblocked_at: 2026-12-22T10:00:00Z' <<<$'## What\nSend a mail when `placeOrder` runs.'
printf '\nParcels go out on Tuesday and Friday.\n' >>README.md
commit_at $((now - 100000)) 'Record the requests and the parcel days'

# finish <REQ id> <epoch> <files> <message>
finish() {
  local file; file=$(ls do-work/queue/"$1"-*.md)
  mkdir -p do-work/archive/UR-001
  sed -i '' "s/^status: pending/status: completed\\
completed_at: $(date -u -r "$2" +%Y-%m-%dT%H:%M:%SZ)/" "$file"
  printf '\n## Implementation Summary\n%s\n' "$3" >>"$file"
  mv "$file" do-work/archive/UR-001/
  npm test >/dev/null
  commit_at "$2" "[$1] $4"
}

sed -i '' 's/shippingCents = 490/shippingCents = 590/' src/cart.js
sed -i '' 's/3490/3590/' tests/cart.test.js
npm test >/dev/null
commit_at "${at[1]}" 'Raise the shipping price to 5.90'

cat >>src/cart.js <<'JS'

export function centsUntilFreeShipping(lines, discountCode) {
  return Math.max(0, freeShippingFromCents - applyDiscount(cartSubtotal(lines), discountCode));
}
JS
sed -i '' 's/import { cartSubtotal, cartTotal }/import { cartSubtotal, cartTotal, centsUntilFreeShipping }/' tests/cart.test.js
cat >>tests/cart.test.js <<'JS'

test('the cart knows how much is missing until free shipping', () => {
  assert.equal(centsUntilFreeShipping([lantern]), 2000);
});
JS
finish REQ-001 "${at[2]}" $'- `src/cart.js`\n- `tests/cart.test.js`' 'Show how much is missing until free shipping'

sed -i '' "s/discountPercent.get(code)/discountPercent.get(code?.trim().toUpperCase())/" src/discounts.js
cat >>tests/discounts.test.js <<'JS'

test('small letters and spaces do not matter', () => {
  assert.equal(applyDiscount(1000, ' spring10 '), 900);
});
JS
finish REQ-002 "${at[3]}" $'- `src/discounts.js`\n- `tests/discounts.test.js`' 'Discount codes ignore upper and lower case'

printf '# Returns\n\nCustomers can send a lantern back within 30 days. Until now it was 14 days.\n' >docs/returns.md
commit_at "${at[4]}" 'Give customers 30 days to return a lantern'

sed -i '' "s/^  const discounted = applyDiscount/  if (lines.length === 0) return 0;\\
  const discounted = applyDiscount/" src/cart.js
cat >>tests/cart.test.js <<'JS'

test('an empty cart costs nothing', () => {
  assert.equal(cartTotal([]), 0);
});
JS
finish REQ-003 "${at[5]}" $'- `src/cart.js`\n- `tests/cart.test.js`' 'An empty cart costs nothing'

sed -i '' "s/  \['FRIENDS20', 20\],/  ['FRIENDS20', 20],\\
  ['WINTER15', 15],/" src/discounts.js
sed -i '' "s/^test('an unknown code/test('the winter code takes 15 percent off', () => {\\
  assert.equal(applyDiscount(1000, 'WINTER15'), 850);\\
});\\
\\
test('an unknown code/" tests/discounts.test.js
npm test >/dev/null
commit_at "${at[6]}" 'Add the winter discount code WINTER15'
