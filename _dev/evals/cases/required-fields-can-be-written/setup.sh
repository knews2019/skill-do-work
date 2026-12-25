#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Codes in any case' 'REQ-001' <<<'discount codes should work in upper and lower case'
add_request working REQ-001 codes-in-any-case 'Discount codes work in upper and lower case' claimed UR-001 $'claimed_at: 2026-12-20T10:00:00Z\nroute: B\nwrite_set: []' <<<$'## What\nAccept a discount code in any letter case.\n\n## Triage\n**Route: B** - the lookup has two callers.\n\n## Implementation Summary\n- `src/discounts.js` (modified)\n\n## Testing\nnpm test passes.'
commit_fixture 'Start the discount code request'
