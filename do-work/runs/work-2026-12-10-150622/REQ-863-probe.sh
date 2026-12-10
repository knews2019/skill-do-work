#!/usr/bin/env bash
# Focused checks for REQ-863 (instruction prose): contract regressions and shipped reference links.
set -e
bash _dev/tests/contract-regressions.sh
bash _dev/tests/shipped-package-reference-contract.sh
