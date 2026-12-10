#!/usr/bin/env bash
# Focused tests for REQ-864: the changelog-entry auto-manifest tests in the finalization package.
set -e
cd skills/do-work/tools/do-work-cli
go test -p 1 ./internal/finalization/ -run 'AutoManifest|ChangelogEntry|Release'
