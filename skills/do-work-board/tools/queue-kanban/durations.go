package main

import (
	"fmt"
	"sort"
	"time"
)

// Duration aggregation for the board's Durations view, derived from tickets the
// board has already parsed. A REQ contributes one sample when it reached terminal
// success, its completion stamp parses, and it carries at least one parseable
// origin-eligible lifecycle stamp (measureImplementationSpan below).
//
// The wall span is raw and signed. A negative span is the reversed-stamp anomaly;
// rounding it up to zero would hide it.
//
// Panels A and B disagree on purpose about which samples count. Panel A plots
// every sample, so an outlier stays visible. Panel B applies the calibration's
// read-time rule: a span whose largest gap between consecutive lifecycle stamps
// exceeds 2h is excluded as idle-gap, a negative span as reversed. A REQ with no
// phase stamps has one gap, its whole span, so over 2h it is excluded even when
// the work was continuous.
//
// The rule's home is skills/do-work/actions/estimate-reference.md → Calibration.
// The core CLI writes the same gap into the calibration log's
// max_stamp_gap_minutes column, from the same stamps (claimed_at through
// completed_at, release_at excluded), in whole minutes rounded down. This reader
// compares whole minutes too, or the two would disagree on a 2h00m40s gap.
//
// Stamps only: the calibration-log writer runs inside the lifecycle transaction
// and cannot read git. The drawer's "Largest gap between events" row
// (activity_correlation.go) also uses commits, so it can show a smaller gap for a
// REQ this rule excludes.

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
	// effortSubstantive; absent reads as substantive). Panel A and the medians
	// ignore it. The Timeline's forecast splits its medians by it, and reads it
	// here so it does not decide again which samples count.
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
// with the read-time rule's verdict already applied. The Durations view and the
// Recently-Done card both read it, so a card cannot disagree with the chart.
//
// StampsParsed false means unmeasured, not a span of zero, which would print as
// instant work on the card.
type ImplementationSpan struct {
	StampsParsed      bool
	CompletionInstant time.Time // parsed completed_at, in UTC
	WallMinutes       float64   // completed_at − earliest origin-eligible lifecycle stamp, raw and signed
	ExclusionReason   string    // "idle-gap" (largest stamp gap over the ceiling), "reversed" (negative), "" when it reads plainly
}

// implementationSpanOriginExcludedFields names the lifecycle stamps that may NOT
// open an implementation span, and says why. Every other stamp model.go declares
// is eligible, so a work-pipeline stamp added to the schema needs no edit here.
// A stamp that can be written while a REQ still waits to be claimed must be
// listed, or queue wait is charged to the work.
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
// Candidates are lifecycleTimestampFields (model.go) minus
// implementationSpanOriginExcludedFields. An unparseable stamp is skipped: damage
// in one field must not erase the span the others can still state.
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
// nowhere else. Not RequestTicket.CompletionTime: that falls back to the commit's
// git date (resolveCompletionTime, model.go), which says when a commit landed, not
// how long the work took.
//
// The span runs from the EARLIEST recorded lifecycle stamp, not from claimed_at: a
// claim stamp rewritten after the work would erase every phase before it. This is
// therefore not the interval the Timeline's work bar draws (claimed_at to
// completed_at).
//
// A REQ carrying no origin-eligible stamp has no span (StampsParsed false) rather
// than a span of zero. The caller decides WHICH tickets to ask about; this says
// nothing about status.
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
