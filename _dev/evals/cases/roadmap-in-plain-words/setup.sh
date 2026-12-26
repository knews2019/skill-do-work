#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
if [ "$EVAL_SCENARIO" = tuning ]; then
  add_user_request UR-011 'Shop improvements' 'REQ-011, REQ-012' <<<'Show delivery dates in the cart as three calendar days after ordering, and send a delivery notice.'
  add_request queue REQ-011 first-shop-change 'Show delivery dates in the cart' pending UR-011 <<<$'## What\nShow a delivery date three calendar days after the order is placed, including weekends.'
  add_request queue REQ-012 second-shop-change 'Send a delivery notice' blocked UR-011 'blocked_by: mailbox login' <<<$'## What\nImplement the requested notice.'
else
  mkdir -p do-work
  printf '%s\n' '- [2026-12-20] Ask the shop owner about basket colours.' > do-work/notes.md
fi
commit_fixture 'Record the shop work'
