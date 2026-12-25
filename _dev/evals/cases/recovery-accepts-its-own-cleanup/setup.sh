#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Codes in any case' 'REQ-001' <<<'discount codes should work in upper and lower case'
add_request queue REQ-001 codes-in-any-case 'Discount codes work in upper and lower case' pending UR-001 <<<$'## What\nAccept a discount code in any letter case.'
mkdir -p do-work/.req-reservations
printf 'REQ-001\n' >do-work/.req-reservations/REQ-001
commit_fixture 'Capture the discount code request'
