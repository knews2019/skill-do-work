#!/usr/bin/env bash
# REQ-859 focused probe: the auto-manifest tests (with the new changelog-entry cases), the release-mirror tests and the two prose contracts.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
go -C skills/do-work/tools/do-work-cli test ./internal/finalization/ -run "AutoManifest"
go -C skills/do-work/tools/do-work-cli test ./internal/publication/ -run "ReleaseMirror|BuildReleasePlan"
bash _dev/tests/shipped-package-reference-contract.sh
python3 _dev/tests/instruction-reading-volume.py
