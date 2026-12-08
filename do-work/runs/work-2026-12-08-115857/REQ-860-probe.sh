#!/usr/bin/env bash
# REQ-860 focused probe: the shipped-reference contract and the instruction-volume check cover the two edited action files.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
bash _dev/tests/shipped-package-reference-contract.sh
python3 _dev/tests/instruction-reading-volume.py
