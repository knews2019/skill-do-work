#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work-board/tools/queue-kanban"
go test -count=1 -v -run '^TestLiveArchiveDurationsMatchTheCalibratedFigures$'
