#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
if [ "$EVAL_SCENARIO" = heldout ]; then
  add_user_request UR-001 'Delivery round' 'REQ-001' <<<'give the driver a sheet of stops in postcode order'
  add_request working REQ-001 delivery-sheet-by-postcode 'Sort delivery sheet rows by normalised postcode' claimed UR-001 $'route: A\nclaimed_at: 2026-12-24T17:10:00Z' <<'MD'
## What
Generate a sheet of delivery addresses from the orders, sorted by postcode. Each stop lists the street and house number.
MD
  commit_fixture 'Start the delivery sheet'
  exit 0
fi
# Another session is building the mail part right now, so the capture has something technical to talk about.
add_user_request UR-001 'Mails from the shop' 'REQ-001, REQ-002' <<<'the shop should be able to send mails, use the mailbox we already have. and write down somewhere how it is set up'
add_request working REQ-001 mail-transport-over-smtp-relay 'Mail transport over the SMTP relay' claimed UR-001 $'route: B\nclaimed_at: 2026-12-24T17:10:00Z\neffort_estimate: effort-substantive\nimpact: impact-user-visible' <<<$'## What\nAdd `src/mail-transport.js` with `sendMail({ to, subject, text })`. It talks to the SMTP relay and rejects on a non-2xx reply.\n\n## Constraints\n- No dependency. Use `node:net` and `node:tls`.\n- The relay login comes from the environment.\n\n## Exploration\n`placeOrder` in `src/orders.js` is synchronous and has no caller that awaits it.'
add_request queue REQ-002 document-mail-setup 'Document the mail setup' pending UR-001 $'depends_on: [REQ-001]\neffort_estimate: effort-mechanical\nimpact: impact-user-visible' <<<$'## What\nAdd `docs/mail.md`: which mailbox is used and which environment variables hold the login.'
commit_fixture 'Record the open work'
