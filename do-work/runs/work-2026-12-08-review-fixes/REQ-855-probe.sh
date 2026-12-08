#!/usr/bin/env bash
# Focused tests for REQ-855 (handoff survey): the survey tests in corehelpers.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -count=1 -run 'TestHandoffSurvey' ./internal/corehelpers/
