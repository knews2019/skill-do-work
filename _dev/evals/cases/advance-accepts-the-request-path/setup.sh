#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Codes in any case' 'REQ-001' <<<'discount codes should work in upper and lower case'
add_request working REQ-001 codes-in-any-case 'Discount codes work in upper and lower case' claimed UR-001 $'claimed_at: 2026-12-20T10:00:00Z' <<<$'## What\nAccept a discount code in any letter case.'
commit_fixture 'Start the discount code request'
