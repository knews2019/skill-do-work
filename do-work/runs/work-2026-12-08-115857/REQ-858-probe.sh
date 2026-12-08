#!/usr/bin/env bash
# REQ-858 focused probe: the budget runner behavior test holds the new log-header case.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
bash _dev/tests/run-go-tests-with-budget-behavior.sh
