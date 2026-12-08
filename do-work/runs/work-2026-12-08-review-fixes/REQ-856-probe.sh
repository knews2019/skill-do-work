#!/usr/bin/env bash
# Focused tests for REQ-856 (serial-remainder deletion): the plain-advance collision hold and selection tests.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -count=1 -run 'TestPlainAdvance|TestNext|TestSelect' ./internal/lifecycleadvance/ ./internal/nextselection/
