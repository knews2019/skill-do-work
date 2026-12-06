#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work-board/tools/queue-kanban"
pattern='StopsAfterOneMissingFileRetry|EnumerateSkipsAssetsRequestFiles|SyntheticParsesBothArchiveShapes|DomainAndRouteProvenance|SemanticStatusCardStyles|PhaseBreakdown|ImplementationSpan|RenderMarkdown(Question|Invalid|LeavesValid|EscapesRaw)|GeneratedCitationIndex|ClipboardAnnotates|VerifyFindings|Timeline(AxisLabels|Gridlines|WindowStepArrows|FallbackBounds|ProjectionChainOrder|ProjectionSchedulesDependents|ProjectionReservesTime)|DurationsPanelASpread|DurationAggregateAdmits'
go test -count=1 -run "$pattern" .
