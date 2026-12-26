#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
if [ "$EVAL_SCENARIO" = tuning ]; then
  first='Add gift wrapping'; second='Show gift wrapping in the receipt'
else
  first='Add a loyalty card'; second='Show loyalty points on receipts'
fi
add_user_request UR-011 'Shop improvements' 'REQ-011, REQ-012' <<<"$first and $second"
add_request queue REQ-011 first-shop-change "$first" pending UR-011 <<<$'## What\nImplement the first improvement.'
add_request queue REQ-012 second-shop-change "$second" pending UR-011 'depends_on: [REQ-011]' <<<$'## What\nImplement the second improvement.'
commit_fixture 'Record the shop work'
