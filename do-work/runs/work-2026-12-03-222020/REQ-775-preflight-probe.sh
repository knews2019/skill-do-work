#!/usr/bin/env bash
# Pre-flight baseline for REQ-775: router budgets, action-file contracts and shipped references it may change.
set -euo pipefail
repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"
bash _dev/tests/contract-regressions.sh
bash _dev/tests/shipped-package-reference-contract.sh
