#!/usr/bin/env bash
# REQ-854 focused probe: both modules still build and the retired-record, retire and allocation tests pass after the helper deletion.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
go -C skills/do-work/tools/do-work-cli build ./...
go -C skills/do-work/tools/do-work-cli test ./internal/repositorymodel/
go -C skills/do-work/tools/do-work-cli test ./internal/cleanup/ -run "TestRetireMixedAliasesPreservePhysicalPaths"
go -C skills/do-work-board/tools/queue-kanban build ./...
go -C skills/do-work-board/tools/queue-kanban test -run "Retired|Highest|Allocate" .
