#!/usr/bin/env bash
# Focused tests for REQ-875: narration speed, the voice choice and report narration in the toolbox commands package.
set -e
go test -C skills/do-work/tools/do-work-cli ./internal/toolboxcommands -count=1 -run 'Test(Narrat|ReportNarration|ReportAudio)'
