#!/usr/bin/env bash
# REQ-866 focused probe: only the tests this request added or changed.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -p 1 ./internal/cleanup/ -run '^(TestRetirePlanAndCommitSucceedWithHeldCandidate|TestRetireStandaloneSharesMemberSafeguards|TestRetireStandaloneNeverEscapesParentOwnership|TestRetireRefusesUnreadableInputs)$' -count=1 -v 2>&1 | grep -E "^(ok|FAIL|--- )"
