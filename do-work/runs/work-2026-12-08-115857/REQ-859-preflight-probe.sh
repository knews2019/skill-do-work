#!/usr/bin/env bash
# REQ-859 pre-flight probe: the auto-manifest and release-mirror tests are green before the build.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
go -C skills/do-work/tools/do-work-cli test ./internal/finalization/ -run "AutoManifest"
go -C skills/do-work/tools/do-work-cli test ./internal/publication/ -run "ReleaseMirror|BuildReleasePlan"
