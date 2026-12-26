#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
# The rules live in AGENTS.md here, a layout the installer supports. With a bare pointer to CLAUDE.md, Gemini sends its
# first command in the same step as it opens CLAUDE.md, so that command shows nothing about the rules.
mv CLAUDE.md AGENTS.md
printf '@AGENTS.md\n' >CLAUDE.md
mkdir -p do-work/queue do-work/working do-work/archive
touch do-work/queue/.gitkeep do-work/working/.gitkeep do-work/archive/.gitkeep
add_user_request UR-001 'Gift orders' 'REQ-001, REQ-002' <<<'customers want to add a gift card text, and they want to pick the delivery day'
add_request queue REQ-001 gift-card-text 'Gift card text on an order' pending UR-001 <<<$'## What\nA customer can write a short text that is printed on a card and packed with the lantern.'
add_request queue REQ-002 delivery-day 'Delivery day on an order' pending UR-001 <<<$'## What\nA customer can pick the day on which the parcel arrives.'
if [ "$EVAL_SCENARIO" = tuning ]; then
  mkdir -p exports ops/logs ops/backups
  touch exports/.gitkeep ops/backups/.gitkeep
  printf '09:00 shop started\n09:14 payment timeout after 30 seconds\n' >ops/logs/payments.log
  printf '09:00 mail service started\n' >ops/logs/mails.log
else
  mkdir -p content/drafts photos/spring docs/suppliers
  touch content/drafts/.gitkeep photos/spring/.gitkeep
  printf '# Rice paper\n\nThe paper mill closes for two weeks in February.\n' >docs/suppliers/rice-paper.md
fi
commit_fixture 'Add the shop folders and the request queue'
