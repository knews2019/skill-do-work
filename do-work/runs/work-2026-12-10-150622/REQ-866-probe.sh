#!/usr/bin/env bash
# REQ-865 and REQ-866 focused probe: the cleanup package tests these requests change.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -p 1 ./internal/cleanup/ -run 'Retire|Cleanup|Committed' -count=1
