#!/usr/bin/env bash
# REQ-862 focused probe: the gittransaction package (reflog-action commit id, exact index entries) and the retire revert tests.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
go -C skills/do-work/tools/do-work-cli build ./...
go -C skills/do-work/tools/do-work-cli test -p 1 ./internal/gittransaction/
go -C skills/do-work/tools/do-work-cli test -p 1 ./internal/cleanup/ -run "^(TestRetireRevertAfterForeignCommit|TestRetireOmitsRevertForUnknownCommit)$"
