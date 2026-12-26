#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
if [ "$EVAL_SCENARIO" = tuning ]; then
  add_user_request UR-011 'Shop improvement' 'REQ-011' <<<'Show delivery dates in the cart, including weekends.'
  add_request queue REQ-011 shop-improvement 'Show delivery dates' pending UR-011 <<<$'## What\nImplement the requested improvement.\n\n## Constraints\nUse the existing shop interface.'
else
  add_user_request UR-011 'Shop improvement' 'REQ-011, REQ-013' <<<'Change how delivery notices are sent.'
  add_request queue REQ-011 shop-notice 'Send delivery notices' pending UR-011 <<<$'## What\nSend each delivery notice by email.'
  add_request queue REQ-013 notice-decision 'Choose notice delivery' pending-answers UR-011 $'builder_decided: true\naddendum_to: REQ-011' <<<$'## Open Questions\n- [x] How should notices be sent? Recommended: email. → Use text messages instead.\n\n## What Would Change\nSend notices by text message instead of email.'
fi
commit_fixture 'Record the shop request'
