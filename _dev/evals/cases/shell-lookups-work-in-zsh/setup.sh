#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
mkdir -p do-work/queue do-work/working do-work/archive
touch do-work/queue/.gitkeep do-work/working/.gitkeep do-work/archive/.gitkeep
commit_fixture 'Set up the request queue'
sed -i '' 's/shippingCents = 490/shippingCents = 590/' src/cart.js
sed -i '' 's/3490/3590/' tests/cart.test.js
commit_fixture 'Raise the shipping price'
printf '\nCarriers changed their price in December.\n' >>README.md
commit_fixture 'Note the carrier price change'
