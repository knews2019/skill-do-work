package main

import (
	"fmt"
	"sort"
	"time"
)

// Duration aggregation for the board's Durations view.
//
// Everything here is derived from tickets the board has already parsed — no new
// frontmatter field, no second walk of the archive. A REQ contributes one sample
// when it reached terminal success, its completion stamp parses, and it carries
// at least one parseable origin-eligible lifecycle stamp to open the span
// (measureImplementationSpan below).
//
// The wall span is recorded raw and signed. A negative span is data, not an
// error to swallow: it is the reversed-stamp anomaly class the board learned to
// surface, and rounding it up to zero would hide exactly the bookkeeping bug the
// reader is meant to see.
//
// Panels A and B deliberately disagree about which samples count, and that split
// is the point. Panel A plots every sample raw, so an outlier stays visible.
// Panel B applies the calibration's documented read-time rule — a span whose
// largest gap between consecutive lifecycle stamps exceeds 2h is excluded as
// idle-gap, a negative span as reversed — so one idle stretch cannot invent a
// five-hour day while a long session with phase stamps along the way still
// counts. A REQ with no phase stamps has one gap, its whole claimed_at →
// completed_at span, so a phaseless REQ that ran over 2h is excluded even when
// the work was continuous. The rule is stated once, in
// skills/do-work/actions/estimate-reference.md → Calibration; this is its
// second reader, not a second definition. The core CLI writes the same gap
// into the calibration log's max_stamp_gap_minutes column, from the same stamp
// set (claimed_at through completed_at, release_at excluded), in whole minutes
// rounded down — so this reader compares whole minutes too, or a 2h00m40s gap
// would be excluded here and kept by a re-fit reading the logged 120.
//
// Stamps only, on purpose: the calibration-log writer runs inside the lifecycle
// transaction and cannot read git, and both readers must agree exactly. The
// drawer's "Largest gap between events" row (activity_correlation.go) also
// uses commits, so it can show a smaller gap for a REQ this rule excludes.

// activityGapCeiling is the read-time rule's upper bound: a gap between two
// consecutive lifecycle stamps longer than this, in whole minutes rounded down,
// is idle time, not work.
const activityGapCeiling = 2 * time.Hour

// dayMedianExclusionRule is Panel B's statement of the rule, shipped to the
// client as text so the client never holds the ceiling as a number.
var dayMedianExclusionRule = fmt.Sprintf("largest idle gap over %gh", activityGapCeiling.Hours())

// DurationSample is one completed REQ's measured wall span.
type DurationSample struct {
	RequestId      string
	Route          string    // normalized route ("A"/"B"/"C"), "" when the REQ predates routing
	CompletionTime time.Time // the parsed completed_at instant
	DayKey         string    // "2006-01-02" UTC bucket, shared with the calendar view
	WallMinutes    float64   // completed_at − earliest origin-eligible lifecycle stamp, raw and signed

	// Why the read-time rule excluded this sample from the day medians:
	// "idle-gap" (largest stamp gap over the ceiling), "reversed" (negative), or
	// "" when it counts.
	DayMedianExclusion string

	// The REQ's effort_estimate bucket, normalized (effortMechanical or
	// effortSubstantive; absent reads as substantive, per the closed two-value
	// enum in model.go, whose read-only aliases carry the pre-rename
	// trivial/normal spellings on archived REQs). Panel
	// A and the medians ignore it; the Timeline's forward projection splits its
	// medians by it, and carrying it here is what lets that projection read the
	// bucket off a sample the read-time rule has ALREADY classified rather than
	// re-walking the tickets and re-deciding what counts.
	EffortEstimate string
}

// ExcludedFromDayMedian reports whether the read-time rule holds this sample out
// of the per-day medians. Panel A still plots it.
func (sample DurationSample) ExcludedFromDayMedian() bool {
	return sample.DayMedianExclusion != ""
}

// DurationDay is one active calendar day: the median of the samples the
// read-time rule keeps, and the count of every sample that landed that day.
type DurationDay struct {
	DayKey  string
	DayTime time.Time // midnight UTC of DayKey, so the day plots on the shared calendar axis

	// MedianMinutes over the samples the rule kept. HasMedian is false when the
	// day's only samples were excluded — a real state, not a zero.
	MedianMinutes float64
	HasMedian     bool

	KeptCount      int // samples inside the rule, i.e. the median's sample size
	CompletedCount int // every sample that day, rule-excluded ones included
}

// DurationAggregate is the whole Durations view's data: one sample per
// qualifying REQ in completion order, and one entry per active day.
type DurationAggregate struct {
	Samples []DurationSample
	Days    []DurationDay
}

// buildDurationAggregate derives the Durations view's data from tickets the
// board already parsed. It is a pass over memory, not over the archive.
func buildDurationAggregate(tickets []*RequestTicket) DurationAggregate {
	aggregate := DurationAggregate{}

	for _, ticket := range tickets {
		if ticket == nil || !isCompletedStatus(ticket.Status) {
			continue
		}
		measuredSpan := measureImplementationSpan(ticket)
		if !measuredSpan.StampsParsed {
			continue
		}
		aggregate.Samples = append(aggregate.Samples, DurationSample{
			RequestId:          ticket.RequestId,
			Route:              ticket.Route,
			CompletionTime:     measuredSpan.CompletionInstant,
			DayKey:             measuredSpan.CompletionInstant.Format("2006-01-02"),
			WallMinutes:        measuredSpan.WallMinutes,
			DayMedianExclusion: measuredSpan.ExclusionReason,
			EffortEstimate:     ticket.EffortEstimate,
		})
	}

	sort.SliceStable(aggregate.Samples, func(earlier, later int) bool {
		return aggregate.Samples[earlier].CompletionTime.Before(aggregate.Samples[later].CompletionTime)
	})
	aggregate.Days = buildDurationDays(aggregate.Samples)
	return aggregate
}

// ImplementationSpan is one REQ's measured earliest-stamp-to-completion span
// with the read-time rule's verdict already applied. It is the single place that
// span and that verdict are decided: the Durations view's samples and the
// Recently-Done card's duration reading are both readers of it, so the ceiling
// above keeps exactly one definition and a card can never disagree with the
// chart.
//
// StampsParsed false is a real state, not a span of zero — a zero would print as
// instant work on the card instead of as unmeasured.
type ImplementationSpan struct {
	StampsParsed      bool
	CompletionInstant time.Time // parsed completed_at, in UTC
	WallMinutes       float64   // completed_at − earliest origin-eligible lifecycle stamp, raw and signed
	ExclusionReason   string    // "idle-gap" (largest stamp gap over the ceiling), "reversed" (negative), "" when it reads plainly
}

// implementationSpanOriginExcludedFields names the lifecycle stamps that may NOT
// open an implementation span, and says why each one is out. Everything else
// model.go declares is origin-eligible, so a work-pipeline stamp added to the
// schema reaches this reader from that one edit — the exclusion is the list, not
// the inventory of eligible fields.
//
// The roles the exclusions cover are the ones model.go's RequestTicket already
// documents: capture, the two ends, and the stamps that are not work-pipeline
// milestones at all. Those last three can each be written while a REQ is still
// waiting to be claimed, so admitting them would charge queue wait to the work —
// the same reason created_at is out.
var implementationSpanOriginExcludedFields = map[string]string{
	"created_at":         "capture — queue wait is not implementation time",
	"completed_at":       "the span's end, never its origin",
	"release_at":         "an end: it records shipping, which happens after completion",
	"status_changed_at":  "queue-side state flip, written on holds and resets before any claim",
	"blocked_at":         "the blocked flip, which a REQ can take while still pending",
	"testing_updated_at": "the testing track, orthogonal to the work pipeline",
}

// earliestImplementationOrigin returns the earliest parseable instant among the
// ticket's origin-eligible lifecycle stamps, and false when it carries none.
//
// The candidates come from model.go's lifecycleTimestampFields — the one
// enumeration of what REQ frontmatter can carry — filtered by role through
// implementationSpanOriginExcludedFields above, so no second field list exists
// here to drift from the schema. An unparseable stamp is skipped rather than
// fatal: bookkeeping damage in one field must not erase the span the other
// fields can still state.
func earliestImplementationOrigin(ticket *RequestTicket) (time.Time, bool) {
	var earliestInstant time.Time
	originFound := false
	for _, lifecycleStamp := range lifecycleTimestampFields(ticket) {
		if _, excluded := implementationSpanOriginExcludedFields[lifecycleStamp.FieldName]; excluded {
			continue
		}
		instant, parsed := parseTimestamp(lifecycleStamp.RawValue)
		if !parsed {
			continue
		}
		if !originFound || instant.Before(earliestInstant) {
			earliestInstant = instant
			originFound = true
		}
	}
	return earliestInstant, originFound
}

// measureImplementationSpan reads both instants off the ticket's FRONTMATTER and
// nowhere else. Deliberately not RequestTicket.CompletionTime: that field falls
// back to the commit's git committer date (see model.go's resolveCompletionTime),
// which measures when a commit landed rather than how long the work took, and
// would make a card state a duration for exactly the REQs the Durations view
// excludes. A REQ whose completion instant came from git therefore has no span.
//
// The span runs from the EARLIEST recorded lifecycle stamp to completion, not
// from claimed_at. A claim stamp rewritten after the work happened would
// otherwise erase every phase that preceded it: REQ-505 carried planning_at at
// 16:49 against a 23:00 claim and a 23:01 completion, and the card read 1m 23s
// for six hours of recorded work. Where claimed_at IS the earliest stamp — every
// REQ whose bookkeeping ran in order — the reading is unchanged.
//
// This is NOT the interval the timeline's work bar draws. That bar splits a REQ
// into created_at→claimed_at waiting and claimed_at→completed_at working, which
// is a statement about the claim itself; this span is a statement about how long
// the recorded work took, so a rewritten claim moves one and not the other.
//
// A REQ carrying no origin-eligible stamp has no span at all (StampsParsed
// false) rather than a span of zero — a zero would print as instant work.
//
// The caller decides WHICH tickets to ask about — this says nothing about status.
func measureImplementationSpan(ticket *RequestTicket) ImplementationSpan {
	if ticket == nil {
		return ImplementationSpan{}
	}
	originInstant, originFound := earliestImplementationOrigin(ticket)
	completedInstant, completedParsed := parseTimestamp(ticket.CompletedAt)
	if !originFound || !completedParsed {
		return ImplementationSpan{}
	}
	wallSpan := completedInstant.Sub(originInstant)
	return ImplementationSpan{
		StampsParsed:      true,
		CompletionInstant: completedInstant.UTC(),
		WallMinutes:       wallSpan.Minutes(),
		ExclusionReason:   dayMedianExclusionReason(wallSpan, largestLifecycleStampGap(ticket)),
	}
}

// PhaseBreakdownEntry is one observed pipeline milestone and, when an earlier
// observed milestone parsed, its raw wall distance from that prior observation.
// Missing phases are omitted rather than synthesized as zero-duration work.
type PhaseBreakdownEntry struct {
	FieldName      string
	Label          string
	Instant        time.Time
	PreviousLabel  string
	ElapsedMinutes float64
	HasElapsed     bool
}

// phaseMilestone is one stamp that opens a pipeline phase, in declared order.
type phaseMilestone struct {
	fieldName string
	label     string
	rawValue  string
	optional  bool
}

// phaseMilestonesOf is the ONE list of phase-opening stamps and their labels.
// The phase breakdown reads it, and so does the activity collector
// (activity_correlation.go), which names the phase an activity event or idle
// gap sits in by the same labels the drawer's phase rows use.
func phaseMilestonesOf(ticket *RequestTicket) []phaseMilestone {
	return []phaseMilestone{
		{fieldName: "claimed_at", label: "Claimed", rawValue: ticket.ClaimedAt},
		{fieldName: "planning_at", label: "Planning", rawValue: ticket.PlanningAt, optional: true},
		{fieldName: "dispatch_at", label: "Dispatch", rawValue: ticket.DispatchAt, optional: true},
		{fieldName: "builder_handback_at", label: "Builder handback", rawValue: ticket.BuilderHandbackAt, optional: true},
		{fieldName: "integration_at", label: "Integration", rawValue: ticket.IntegrationAt, optional: true},
		{fieldName: "review_at", label: "Review", rawValue: ticket.ReviewAt, optional: true},
		{fieldName: "remediation_at", label: "Remediation", rawValue: ticket.RemediationAt, optional: true},
		{fieldName: "re_review_at", label: "Re-review", rawValue: ticket.ReReviewAt, optional: true},
		{fieldName: "completed_at", label: "Completed", rawValue: ticket.CompletedAt},
		{fieldName: "release_at", label: "Release", rawValue: ticket.ReleaseAt, optional: true},
	}
}

// buildPhaseBreakdown derives display-only phase observations. The declared
// pipeline order is authoritative; timestamps are not sorted by their values,
// so reversed bookkeeping remains visible instead of being silently repaired.
// claimed_at and completed_at are anchors, not phase stamps. Historical REQs
// with no parseable optional phase stamp return no breakdown at all.
func buildPhaseBreakdown(ticket *RequestTicket) []PhaseBreakdownEntry {
	if ticket == nil {
		return nil
	}

	milestones := phaseMilestonesOf(ticket)

	parsedOptional := false
	for _, candidate := range milestones {
		if !candidate.optional {
			continue
		}
		if _, parsed := parseTimestamp(candidate.rawValue); parsed {
			parsedOptional = true
			break
		}
	}
	if !parsedOptional {
		return nil
	}

	var entries []PhaseBreakdownEntry
	var previousInstant time.Time
	previousLabel := ""
	for _, candidate := range milestones {
		instant, parsed := parseTimestamp(candidate.rawValue)
		if !parsed {
			continue
		}
		entry := PhaseBreakdownEntry{
			FieldName: candidate.fieldName,
			Label:     candidate.label,
			Instant:   instant.UTC(),
		}
		if !previousInstant.IsZero() {
			entry.PreviousLabel = previousLabel
			entry.ElapsedMinutes = instant.Sub(previousInstant).Minutes()
			entry.HasElapsed = true
		}
		if candidate.fieldName != "claimed_at" {
			entries = append(entries, entry)
		}
		previousInstant = instant
		previousLabel = candidate.label
	}
	return entries
}

// largestLifecycleStampGap is the longest stretch between two consecutive
// parsed lifecycle stamps, claimed_at through completed_at with release_at left
// out (it records shipping, after the work). Stamps are sorted by instant, so a
// rewritten claim stamp exposes the real hole instead of a negative interval. A
// REQ with no phase stamps has one gap: its whole claimed → completed span.
// The core CLI's calibration writer computes the same number
// (requestmodel.CalibrationGapStampFields names the same stamps).
func largestLifecycleStampGap(ticket *RequestTicket) time.Duration {
	var instants []time.Time
	for _, milestone := range phaseMilestonesOf(ticket) {
		if milestone.fieldName == "release_at" {
			continue
		}
		if instant, parsed := parseTimestamp(milestone.rawValue); parsed {
			instants = append(instants, instant)
		}
	}
	sort.Slice(instants, func(left, right int) bool { return instants[left].Before(instants[right]) })
	var largestGap time.Duration
	for index := 1; index < len(instants); index++ {
		if gap := instants[index].Sub(instants[index-1]); gap > largestGap {
			largestGap = gap
		}
	}
	return largestGap
}

// dayMedianExclusionReason applies the calibration's read-time rule to one span.
func dayMedianExclusionReason(wallSpan time.Duration, largestStampGap time.Duration) string {
	switch {
	case wallSpan < 0:
		return "reversed"
	case int(largestStampGap.Minutes()) > int(activityGapCeiling.Minutes()):
		return "idle-gap"
	default:
		return ""
	}
}

// buildDurationDays groups samples into active days, in chronological order.
func buildDurationDays(samples []DurationSample) []DurationDay {
	if len(samples) == 0 {
		return nil
	}

	keptMinutesByDay := map[string][]float64{}
	completedCountByDay := map[string]int{}
	dayOrder := []string{}
	for _, sample := range samples {
		if _, seen := completedCountByDay[sample.DayKey]; !seen {
			dayOrder = append(dayOrder, sample.DayKey)
		}
		completedCountByDay[sample.DayKey]++
		if !sample.ExcludedFromDayMedian() {
			keptMinutesByDay[sample.DayKey] = append(keptMinutesByDay[sample.DayKey], sample.WallMinutes)
		}
	}
	sort.Strings(dayOrder)

	days := make([]DurationDay, 0, len(dayOrder))
	for _, dayKey := range dayOrder {
		dayTime, parseError := time.Parse("2006-01-02", dayKey)
		if parseError != nil {
			continue
		}
		keptMinutes := keptMinutesByDay[dayKey]
		medianMinutes, hasMedian := medianOf(keptMinutes)
		days = append(days, DurationDay{
			DayKey:         dayKey,
			DayTime:        dayTime.UTC(),
			MedianMinutes:  medianMinutes,
			HasMedian:      hasMedian,
			KeptCount:      len(keptMinutes),
			CompletedCount: completedCountByDay[dayKey],
		})
	}
	return days
}

// medianOf returns the median of the supplied values. The false second result is
// "no samples", which is not the same as a median of zero.
func medianOf(values []float64) (float64, bool) {
	if len(values) == 0 {
		return 0, false
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle], true
	}
	return (sorted[middle-1] + sorted[middle]) / 2, true
}

// durationsPlotWidthUnits mirrors the renderer's fixed viewBox plot width. It
// remains as the independent side of the day-bucket projection test; no label
// sizing or placement reads it.
const durationsPlotWidthUnits = 1128.0
