package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// durationTicket builds one archived-REQ ticket for the aggregation tests.
func durationTicket(requestId string, route string, claimedAt string, completedAt string) *RequestTicket {
	return &RequestTicket{
		RequestId:   requestId,
		Status:      "completed",
		Route:       route,
		ClaimedAt:   claimedAt,
		CompletedAt: completedAt,
	}
}

func findDurationDay(t *testing.T, aggregate DurationAggregate, dayKey string) DurationDay {
	t.Helper()
	for _, day := range aggregate.Days {
		if day.DayKey == dayKey {
			return day
		}
	}
	t.Fatalf("no aggregated day for %s", dayKey)
	return DurationDay{}
}

func findDurationSample(t *testing.T, aggregate DurationAggregate, requestId string) DurationSample {
	t.Helper()
	for _, sample := range aggregate.Samples {
		if sample.RequestId == requestId {
			return sample
		}
	}
	t.Fatalf("no sample for %s", requestId)
	return DurationSample{}
}

// A REQ contributes a sample only when it reached terminal success AND both
// stamps parse. Anything else is absent from the view rather than plotted at
// zero, because a zero would read as "instant" instead of "unmeasured".
func TestDurationAggregateAdmitsOnlyMeasurableCompletedRequests(t *testing.T) {
	tickets := []*RequestTicket{
		durationTicket("REQ-001", "A", "2026-07-01T10:00:00Z", "2026-07-01T10:05:00Z"),
		durationTicket("REQ-002", "B", "", "2026-07-01T11:00:00Z"),           // no claim stamp
		durationTicket("REQ-003", "B", "2026-07-01T12:00:00Z", ""),           // no completion stamp
		durationTicket("REQ-004", "C", "2026-07-01T13:00:00Z", "not-a-time"), // unparseable
		{RequestId: "REQ-005", Status: "pending", ClaimedAt: "2026-07-01T14:00:00Z", CompletedAt: "2026-07-01T14:30:00Z"},
		{RequestId: "REQ-006", Status: "cancelled", ClaimedAt: "2026-07-01T15:00:00Z", CompletedAt: "2026-07-01T15:30:00Z"},
		{RequestId: "REQ-007", Status: "completed-with-issues", Route: "C", ClaimedAt: "2026-07-01T16:00:00Z", CompletedAt: "2026-07-01T16:20:00Z"},
	}

	aggregate := buildDurationAggregate(tickets)

	if len(aggregate.Samples) != 2 {
		t.Fatalf("expected 2 measurable samples, got %d", len(aggregate.Samples))
	}
	if aggregate.Samples[0].RequestId != "REQ-001" || aggregate.Samples[1].RequestId != "REQ-007" {
		t.Fatalf("samples are not the two measurable terminal-success REQs in completion order: %+v", aggregate.Samples)
	}
	if aggregate.Samples[1].Route != "C" {
		t.Fatalf("completed-with-issues is a terminal success and must keep its route, got %q", aggregate.Samples[1].Route)
	}
}

// The read-time rule is what stops one idle stretch inventing a five-hour day.
// This pins the rule as APPLIED, not merely present: the same day's naive median
// is asserted alongside the ruled one so a regression that drops the rule fails
// on a value, not on a missing symbol.
func TestDurationDayMedianAppliesTheReadTimeOutlierRule(t *testing.T) {
	tickets := []*RequestTicket{
		// 2.5 minutes — an ordinary span.
		durationTicket("REQ-101", "A", "2026-07-31T08:00:00Z", "2026-07-31T08:02:31Z"),
		// 655.2 minutes with no phase stamps, so the whole span is the largest gap
		// and it is far over the idle-gap ceiling.
		durationTicket("REQ-064", "C", "2026-07-31T09:00:00Z", "2026-07-31T19:55:12Z"),
	}

	aggregate := buildDurationAggregate(tickets)
	day := findDurationDay(t, aggregate, "2026-07-31")

	if !day.HasMedian {
		t.Fatal("the day has one in-rule sample, so it must carry a median")
	}
	if math.Abs(day.MedianMinutes-2.5167) > 0.01 {
		t.Fatalf("day median should be the in-rule sample's 2.5 min, got %.4f", day.MedianMinutes)
	}
	if day.KeptCount != 1 {
		t.Fatalf("expected 1 sample inside the rule, got %d", day.KeptCount)
	}
	// Panel C counts everything, rule-excluded or not — it is a count, not a duration.
	if day.CompletedCount != 2 {
		t.Fatalf("expected both REQs counted for the day, got %d", day.CompletedCount)
	}

	// Without the rule the same day would report 328.9 — the number the rule exists
	// to prevent. Asserting the gap is what proves the rule ran.
	naiveMedian, _ := medianOf([]float64{2.5167, 655.2})
	if math.Abs(naiveMedian-328.9) > 0.5 {
		t.Fatalf("test fixture drifted: naive median should be ~328.9, got %.4f", naiveMedian)
	}
	if math.Abs(day.MedianMinutes-naiveMedian) < 1 {
		t.Fatal("the day median matches the unruled median — the read-time rule is not being applied")
	}

	excluded := findDurationSample(t, aggregate, "REQ-064")
	if excluded.DayMedianExclusion != "idle-gap" {
		t.Fatalf("an over-ceiling gap must be excluded as idle-gap, got %q", excluded.DayMedianExclusion)
	}
	if math.Abs(excluded.WallMinutes-655.2) > 0.01 {
		t.Fatalf("panel A must still carry the raw span, got %.4f", excluded.WallMinutes)
	}
}

// A reversed span (completed before claimed) is the anomaly class the board
// exists to surface. It must survive aggregation raw and negative — never
// clamped to zero — and must stay out of the day medians. The archive carries
// none today, which is exactly why this is pinned by a fixture.
func TestDurationAggregateKeepsReversedSpansRawAndOutOfMedians(t *testing.T) {
	tickets := []*RequestTicket{
		durationTicket("REQ-091", "B", "2026-08-02T12:00:00Z", "2026-08-02T11:30:00Z"), // −30 min
		durationTicket("REQ-092", "A", "2026-08-02T13:00:00Z", "2026-08-02T13:10:00Z"), // +10 min
	}

	aggregate := buildDurationAggregate(tickets)
	reversed := findDurationSample(t, aggregate, "REQ-091")

	if reversed.WallMinutes >= 0 {
		t.Fatalf("a reversed span must stay negative, got %.4f", reversed.WallMinutes)
	}
	if math.Abs(reversed.WallMinutes+30) > 0.01 {
		t.Fatalf("expected the raw −30 min span, got %.4f", reversed.WallMinutes)
	}
	if reversed.DayMedianExclusion != "reversed" {
		t.Fatalf("a reversed span must be excluded as a broken stamp, got %q", reversed.DayMedianExclusion)
	}

	day := findDurationDay(t, aggregate, "2026-08-02")
	if day.KeptCount != 1 || math.Abs(day.MedianMinutes-10) > 0.01 {
		t.Fatalf("the day median must be the one sound sample's 10 min over 1 sample, got %.4f over %d", day.MedianMinutes, day.KeptCount)
	}
	if day.CompletedCount != 2 {
		t.Fatalf("the day count must include the reversed REQ, got %d", day.CompletedCount)
	}
}

// A day whose only samples are rule-excluded has no median. That is a distinct
// state from a median of zero, and the panel must be able to tell them apart.
func TestDurationDayWithOnlyExcludedSamplesHasNoMedian(t *testing.T) {
	aggregate := buildDurationAggregate([]*RequestTicket{
		durationTicket("REQ-201", "C", "2026-08-03T01:00:00Z", "2026-08-03T09:00:00Z"), // 8h, no phase stamps — idle-gap
	})

	day := findDurationDay(t, aggregate, "2026-08-03")
	if day.HasMedian {
		t.Fatal("a day with no in-rule samples must report no median rather than zero")
	}
	if day.CompletedCount != 1 || day.KeptCount != 0 {
		t.Fatalf("expected 1 completed and 0 kept, got %d and %d", day.CompletedCount, day.KeptCount)
	}
}

// Days are chronological and gaps are real: the aggregate reports only active
// days, and the view plots them on a linear calendar axis so idle stretches stay
// visible. Compressing to one column per active day would destroy the cadence
// answer the view exists to give.
func TestDurationDaysAreChronologicalAndOnlyActiveDaysAppear(t *testing.T) {
	aggregate := buildDurationAggregate([]*RequestTicket{
		durationTicket("REQ-301", "A", "2026-08-10T10:00:00Z", "2026-08-10T10:05:00Z"),
		durationTicket("REQ-302", "A", "2026-06-01T10:00:00Z", "2026-06-01T10:05:00Z"),
		durationTicket("REQ-303", "A", "2026-07-04T10:00:00Z", "2026-07-04T10:05:00Z"),
	})

	if len(aggregate.Days) != 3 {
		t.Fatalf("expected exactly the 3 active days, got %d", len(aggregate.Days))
	}
	wantOrder := []string{"2026-06-01", "2026-07-04", "2026-08-10"}
	for index, dayKey := range wantOrder {
		if aggregate.Days[index].DayKey != dayKey {
			t.Fatalf("day %d should be %s, got %s", index, dayKey, aggregate.Days[index].DayKey)
		}
		if !aggregate.Days[index].DayTime.Equal(mustParseDay(t, dayKey)) {
			t.Fatalf("%s must carry its midnight-UTC instant for the shared calendar axis", dayKey)
		}
	}
}

func mustParseDay(t *testing.T, dayKey string) time.Time {
	t.Helper()
	parsed, parseError := time.Parse("2006-01-02", dayKey)
	if parseError != nil {
		t.Fatalf("parse %s: %v", dayKey, parseError)
	}
	return parsed.UTC()
}

// These are the duration inputs for both calibrated days from the archive at
// e504db45 (before retirement 9ada6ea8). Keep this sample fixed as the live
// archive changes. REQ-065 had no claim stamp and contributed no duration.
func TestHistoricalDurationCalibration(t *testing.T) {
	tickets := []*RequestTicket{
		durationTicket("REQ-064", "", "2026-07-30T22:33:10Z", "2026-07-31T09:28:23Z"),
		durationTicket("REQ-065", "", "", "2026-07-31T09:35:42Z"),
		durationTicket("REQ-066", "", "2026-07-31T09:32:00Z", "2026-07-31T09:34:31Z"),
		durationTicket("REQ-175", "", "2026-08-15T09:09:38Z", "2026-08-15T09:24:43Z"),
		durationTicket("REQ-180", "", "2026-08-15T09:26:47Z", "2026-08-15T09:40:13Z"),
		durationTicket("REQ-181", "", "2026-08-15T09:41:50Z", "2026-08-15T09:48:44Z"),
		durationTicket("REQ-182", "", "2026-08-15T09:52:42Z", "2026-08-15T10:12:17Z"),
		durationTicket("REQ-183", "", "2026-08-15T10:14:36Z", "2026-08-15T10:27:19Z"),
		durationTicket("REQ-184", "", "2026-08-15T10:29:10Z", "2026-08-15T10:51:51Z"),
		durationTicket("REQ-185", "", "2026-08-15T10:53:45Z", "2026-08-15T11:22:22Z"),
		durationTicket("REQ-186", "", "2026-08-15T11:25:40Z", "2026-08-15T11:35:07Z"),
		durationTicket("REQ-187", "", "2026-08-15T11:37:24Z", "2026-08-15T12:11:43Z"),
		durationTicket("REQ-188", "", "2026-08-15T12:14:36Z", "2026-08-15T12:33:49Z"),
		durationTicket("REQ-189", "", "2026-08-15T16:01:10Z", "2026-08-15T16:35:04Z"),
		durationTicket("REQ-190", "", "2026-08-15T16:38:32Z", "2026-08-15T17:10:21Z"),
		durationTicket("REQ-191", "", "2026-08-15T17:13:15Z", "2026-08-15T17:44:24Z"),
		durationTicket("REQ-192", "", "2026-08-15T17:48:42Z", "2026-08-15T18:46:00Z"),
		durationTicket("REQ-193", "", "2026-08-15T12:37:36Z", "2026-08-15T13:07:45Z"),
		durationTicket("REQ-194", "", "2026-08-15T13:10:43Z", "2026-08-15T13:42:43Z"),
		durationTicket("REQ-195", "", "2026-08-15T13:46:00Z", "2026-08-15T14:24:38Z"),
		durationTicket("REQ-196", "", "2026-08-15T14:30:05Z", "2026-08-15T14:40:23Z"),
		{RequestId: "REQ-197", Status: "completed-with-issues", ClaimedAt: "2026-08-15T18:49:02Z", CompletedAt: "2026-08-15T19:20:09Z"},
		durationTicket("REQ-198", "", "2026-08-15T19:22:38Z", "2026-08-15T19:39:11Z"),
		durationTicket("REQ-199", "", "2026-08-15T19:41:49Z", "2026-08-15T20:01:55Z"),
		durationTicket("REQ-200", "", "2026-08-15T17:43:26Z", "2026-08-15T17:58:49Z"),
		durationTicket("REQ-201", "", "2026-08-15T20:04:38Z", "2026-08-15T20:15:07Z"),
		durationTicket("REQ-202", "", "2026-08-15T20:33:47Z", "2026-08-15T20:53:26Z"),
		durationTicket("REQ-207", "", "2026-08-15T20:25:23Z", "2026-08-15T20:25:23Z"),
	}
	aggregate := buildDurationAggregate(tickets)
	if len(aggregate.Samples) != 27 {
		t.Errorf("historical sample count = %d, want 27", len(aggregate.Samples))
	}

	pausedDay := findDurationDay(t, aggregate, "2026-07-31")
	if pausedDay.CompletedCount != 2 || pausedDay.KeptCount != 1 {
		t.Errorf("July 31: got %d completed and %d kept, want 2 and 1", pausedDay.CompletedCount, pausedDay.KeptCount)
	}
	if !pausedDay.HasMedian || math.Abs(pausedDay.MedianMinutes-2.5167) > 0.01 {
		t.Errorf("July 31 ruled median = %.4f (present: %t), want 2.5167", pausedDay.MedianMinutes, pausedDay.HasMedian)
	}
	paused := findDurationSample(t, aggregate, "REQ-064")
	if paused.DayMedianExclusion != "idle-gap" {
		t.Errorf("REQ-064 exclusion = %q, want idle-gap", paused.DayMedianExclusion)
	}
	rawPausedDaySpans := []float64{}
	for _, sample := range aggregate.Samples {
		if sample.DayKey == pausedDay.DayKey {
			rawPausedDaySpans = append(rawPausedDaySpans, sample.WallMinutes)
		}
	}
	rawMedian, hasRawMedian := medianOf(rawPausedDaySpans)
	if !hasRawMedian || math.Abs(rawMedian-328.8667) > 0.01 {
		t.Errorf("July 31 unruled median = %.4f (present: %t), want 328.8667", rawMedian, hasRawMedian)
	}

	busiestDay := findDurationDay(t, aggregate, "2026-08-15")
	if busiestDay.CompletedCount != 25 || busiestDay.KeptCount != 25 {
		t.Errorf("August 15: got %d completed and %d kept, want 25 and 25", busiestDay.CompletedCount, busiestDay.KeptCount)
	}
	if !busiestDay.HasMedian || math.Abs(busiestDay.MedianMinutes-19.65) > 0.01 {
		t.Errorf("August 15 median = %.4f (present: %t), want 19.65", busiestDay.MedianMinutes, busiestDay.HasMedian)
	}
}

// Exercise aggregation over parsed live tickets, including checkouts whose
// archive has become empty through retirement.
func TestLiveBoardDurationSamplesMatchMeasurableTickets(t *testing.T) {
	board := liveBoard(t)
	aggregate := buildDurationAggregate(board.AllRequests)
	sampleCount := 0
	for _, ticket := range board.AllRequests {
		if isCompletedStatus(ticket.Status) && measureImplementationSpan(ticket).StampsParsed {
			sampleCount++
		}
	}
	if len(aggregate.Samples) != sampleCount {
		t.Errorf("live board has %d duration samples for %d measurable completions", len(aggregate.Samples), sampleCount)
	}
}

// denseOverflowTickets builds a board whose overflow band is saturated: every
// REQ ran well over the ceiling and they all completed inside a two-day window,
// so consecutive marks sit far closer together than their label text is wide.
// The live archive cannot express this — it carries three overflow samples out
// of ~205 — which is why this fixture is synthetic rather than pinned.
func denseOverflowTickets(sampleCount int) []*RequestTicket {
	windowStart := time.Date(2026, 5, 4, 6, 0, 0, 0, time.UTC)
	windowLength := 48 * time.Hour
	tickets := make([]*RequestTicket, 0, sampleCount)
	for sampleIndex := 0; sampleIndex < sampleCount; sampleIndex++ {
		completedAt := windowStart.Add(time.Duration(sampleIndex) * windowLength / time.Duration(sampleCount-1))
		claimedAt := completedAt.Add(-95 * time.Minute)
		tickets = append(tickets, durationTicket(
			fmt.Sprintf("REQ-%03d", 400+sampleIndex),
			"C",
			claimedAt.Format(time.RFC3339),
			completedAt.Format(time.RFC3339),
		))
	}
	return tickets
}

// durationsWindowStart is the fixture window both label fixtures share, so the
// two aggregates below plot against an identical x-domain and their placements
// are comparable rather than merely similar.
var durationsWindowStart = time.Date(2026, 5, 4, 6, 0, 0, 0, time.UTC)

const durationsWindowLength = 48 * time.Hour

// reversedStampTickets pins three broken-stamp REQs to the window's start,
// middle and end, so they exist at the same x positions with or without an
// overflow burst beside them.
func reversedStampTickets() []*RequestTicket {
	tickets := []*RequestTicket{}
	for offsetIndex, offset := range []time.Duration{0, durationsWindowLength / 2, durationsWindowLength} {
		completedAt := durationsWindowStart.Add(offset)
		claimedAt := completedAt.Add(20 * time.Minute) // completed before claimed: a reversed stamp
		tickets = append(tickets, durationTicket(
			fmt.Sprintf("REQ-9%02d", offsetIndex),
			"A",
			claimedAt.Format(time.RFC3339),
			completedAt.Format(time.RFC3339),
		))
	}
	return tickets
}

// rendererNumericConstant reads one `var NAME = NUMBER;` out of an embedded view
// fragment. Parity tests and JavaScript behavior probes read the renderer's own
// values through it, so neither can drift into asserting against a hand-copied
// number. It is why every constant a test needs is written as a plain literal
// rather than as an expression.
func rendererNumericConstant(t *testing.T, assetPath string, constantName string) float64 {
	t.Helper()
	rendererText, readError := embeddedWebAssets.ReadFile(assetPath)
	if readError != nil {
		t.Fatalf("read %s: %v", assetPath, readError)
	}
	pattern := regexp.MustCompile(`(?m)^\s*var ` + regexp.QuoteMeta(constantName) + ` = (-?[0-9.]+);`)
	match := pattern.FindSubmatch(rendererText)
	if match == nil {
		t.Fatalf("%s declares no numeric constant %s", assetPath, constantName)
	}
	value, parseError := strconv.ParseFloat(string(match[1]), 64)
	if parseError != nil {
		t.Fatalf("parse %s: %v", constantName, parseError)
	}
	return value
}

func durationsRendererConstant(t *testing.T, constantName string) float64 {
	t.Helper()
	return rendererNumericConstant(t, "web/board-durations.js", constantName)
}

// Descent below the baseline for Panel B's 11px slowest-day annotation. It
// exists only in that test's clearance question, so it lives here.
const durationsLabelTextDescentUnits = 2.0

// The x-axis domain is anchored to whole UTC days, the first completion
// floored to its UTC midnight and the midnight AFTER the last, because the
// renderer's day buckets sit at their days' midnights and a domain that began at
// the first completion INSTANT put every bucket left of its samples and pushed
// Panel B off canvas at one or two active days.
//
// It lives in the test file so the parity assertion keeps a second side to be
// held against without leaving an unused definition in the shipped code. If the
// renderer's domain moves, TestJavaScriptBehaviorDurationsDayBucketsStayInsideThePlot
// fails; if this moves, the same test fails from the other direction.
func durationLabelTimeRange(samples []DurationSample) (time.Time, time.Time, bool) {
	if len(samples) == 0 {
		return time.Time{}, time.Time{}, false
	}
	rangeStart := samples[0].CompletionTime
	rangeEnd := samples[0].CompletionTime
	for _, sample := range samples {
		if sample.CompletionTime.Before(rangeStart) {
			rangeStart = sample.CompletionTime
		}
		if sample.CompletionTime.After(rangeEnd) {
			rangeEnd = sample.CompletionTime
		}
	}
	rangeStart = rangeStart.UTC().Truncate(24 * time.Hour)
	rangeEnd = rangeEnd.UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
	return rangeStart, rangeEnd, true
}

// durationLabelPlotX places one completion instant in plot-local user units, 0 at
// the plot's left edge and durationsPlotWidthUnits at its right. A zero-width
// domain collapses to a single column, exactly as the renderer's `timeSpan || 1`
// guard does.
func durationLabelPlotX(completionTime time.Time, rangeStart time.Time, rangeEnd time.Time) float64 {
	domainSeconds := rangeEnd.Sub(rangeStart).Seconds()
	if domainSeconds <= 0 {
		return 0
	}
	return (completionTime.Sub(rangeStart).Seconds() / domainSeconds) * durationsPlotWidthUnits
}

// ---- the done card's implementation span -----------------------------------

// The Recently-Done card's duration reading and the Durations view are two
// READERS of one read-time rule, never two definitions of it. The rule reads the
// LARGEST GAP between consecutive lifecycle stamps, not the raw span, and every
// boundary below is derived from activityGapCeiling itself: a restated "2 hours"
// would keep passing with the ceiling moved. Only a pair straddling the ceiling
// by one minute catches a second ceiling (lesson REQ-374).
func TestImplementationSpanVerdictReadsTheLargestStampGap(t *testing.T) {
	claimInstant := time.Date(2026, 7, 4, 9, 0, 0, 0, time.UTC)
	stampAt := func(offset time.Duration) string { return claimInstant.Add(offset).Format(time.RFC3339) }
	// dispatch → builder handback carries the gap under test; every other
	// interval is short, so only that gap can decide the verdict.
	gappedTicket := func(handbackGap time.Duration) *RequestTicket {
		return &RequestTicket{
			ClaimedAt:         stampAt(0),
			DispatchAt:        stampAt(10 * time.Minute),
			BuilderHandbackAt: stampAt(10*time.Minute + handbackGap),
			IntegrationAt:     stampAt(15*time.Minute + handbackGap),
			CompletedAt:       stampAt(60*time.Minute + handbackGap),
		}
	}
	// No phase stamps: the whole claimed → completed span is the only gap.
	phaselessTicket := func(span time.Duration) *RequestTicket {
		return &RequestTicket{ClaimedAt: stampAt(0), CompletedAt: stampAt(span)}
	}

	for _, testCase := range []struct {
		caseName   string
		ticket     *RequestTicket
		wantReason string
	}{
		{"a phase gap one minute under the ceiling is kept", gappedTicket(activityGapCeiling - time.Minute), ""},
		{"a phase gap exactly at the ceiling is kept — the rule excludes gaps OVER it", gappedTicket(activityGapCeiling), ""},
		{"a phase gap one minute over the ceiling is excluded, though the span is only 3h01m", gappedTicket(activityGapCeiling + time.Minute), "idle-gap"},
		{"no phase stamps, span one minute under the ceiling: kept", phaselessTicket(activityGapCeiling - time.Minute), ""},
		{"no phase stamps, span one minute over the ceiling: the whole span is the gap", phaselessTicket(activityGapCeiling + time.Minute), "idle-gap"},
		{
			// The calibration log writes the gap in whole minutes rounded down, so a
			// 2h00m40s gap is logged as 120 and a re-fit reading the log keeps it.
			// Panel B is the log's second reader and must agree at the boundary.
			"a 2h00m40s phase gap is kept: in whole minutes it is the ceiling, not over it",
			&RequestTicket{ClaimedAt: "2026-08-03T01:00:00Z", DispatchAt: "2026-08-03T03:00:40Z", CompletedAt: "2026-08-03T03:30:00Z"},
			"",
		},
		{"no phase stamps, span 59 seconds over the ceiling: still the ceiling in whole minutes, kept", phaselessTicket(activityGapCeiling + 59*time.Second), ""},
		{
			// The REQ's Red-Green case: 4h21m worked continuously, largest gap 67 min
			// (dispatch → builder handback). The retired 4h span rule excluded it.
			"a 4h21m span whose largest stamp gap is 67 minutes is kept",
			&RequestTicket{
				ClaimedAt:         "2026-08-24T10:05:00Z",
				PlanningAt:        "2026-08-24T10:35:00Z",
				DispatchAt:        "2026-08-24T11:05:00Z",
				BuilderHandbackAt: "2026-08-24T12:12:00Z",
				IntegrationAt:     "2026-08-24T13:05:00Z",
				ReviewAt:          "2026-08-24T13:55:00Z",
				CompletedAt:       "2026-08-24T14:26:00Z",
			},
			"",
		},
		{
			"release_at is outside the rule: shipping hours after completion is not idle work time",
			&RequestTicket{ClaimedAt: stampAt(0), CompletedAt: stampAt(30 * time.Minute), ReleaseAt: stampAt(30*time.Minute + 3*activityGapCeiling)},
			"",
		},
		{
			// Stamps are sorted chronologically before the gaps are taken, so a claim
			// rewritten after the phase work measures the real hole (integration →
			// claim), not a negative interval that would hide it.
			"a claim stamp rewritten after the phase work exposes the idle hole before it",
			&RequestTicket{
				ClaimedAt:     stampAt(4 * activityGapCeiling),
				PlanningAt:    stampAt(0),
				DispatchAt:    stampAt(10 * time.Minute),
				IntegrationAt: stampAt(40 * time.Minute),
				CompletedAt:   stampAt(4*activityGapCeiling + time.Minute),
			},
			"idle-gap",
		},
	} {
		span := measureImplementationSpan(testCase.ticket)
		if !span.StampsParsed {
			t.Fatalf("%s: stamps parse, yet the span measured nothing: %#v", testCase.caseName, span)
		}
		if span.ExclusionReason != testCase.wantReason {
			t.Errorf("%s: verdict %q, want %q (span %.0f min)", testCase.caseName, span.ExclusionReason, testCase.wantReason, span.WallMinutes)
		}
	}
}

// A reversed span is data, not an error to swallow, and an unparseable stamp is
// "unmeasured" rather than a span of zero — a zero would print "0.0 min" on the
// card and read as instant work.
func TestImplementationSpanMarksReversedStampsAndRefusesUnparseableOnes(t *testing.T) {
	reversed := measureImplementationSpan(durationTicket("REQ-403", "B",
		"2026-07-04T12:45:00Z", "2026-07-04T10:05:00Z"))
	if !reversed.StampsParsed {
		t.Fatalf("a reversed pair of parseable stamps measured nothing: %#v", reversed)
	}
	if reversed.ExclusionReason != "reversed" {
		t.Errorf("reversed span read %q, want \"reversed\"", reversed.ExclusionReason)
	}
	if reversed.WallMinutes != -160 {
		t.Errorf("reversed span = %v min, want the raw signed -160 (clamping to zero hides the broken stamp)", reversed.WallMinutes)
	}

	unmeasurableTickets := []struct {
		caseName string
		ticket   *RequestTicket
	}{
		{"no claim stamp", durationTicket("REQ-404", "B", "", "2026-07-04T10:05:00Z")},
		{"unparseable claim stamp", durationTicket("REQ-405", "B", "yesterday", "2026-07-04T10:05:00Z")},
		{"no completion stamp", durationTicket("REQ-406", "B", "2026-07-04T10:05:00Z", "")},
		{"unparseable completion stamp", durationTicket("REQ-407", "B", "2026-07-04T10:05:00Z", "not-a-time")},
		{"no ticket at all", nil},
	}
	for _, unmeasurable := range unmeasurableTickets {
		span := measureImplementationSpan(unmeasurable.ticket)
		if span.StampsParsed {
			t.Errorf("%s measured a span (%v min); want no span at all", unmeasurable.caseName, span.WallMinutes)
		}
		if span.WallMinutes != 0 || span.ExclusionReason != "" {
			t.Errorf("%s carried %v min / %q alongside an unmeasured span; want the zero value",
				unmeasurable.caseName, span.WallMinutes, span.ExclusionReason)
		}
	}
}

// The span OPENS at the earliest lifecycle stamp the REQ carries, not at
// claimed_at. A claim stamp rewritten after the work happened — REQ-505 carried
// planning_at 16:49 against a 23:00 claim and a 23:01 completion — otherwise
// reports 1m 23s for six hours of recorded phase work.
//
// created_at stays out because queue wait is not implementation time, and the
// three non-pipeline stamps (status_changed_at, blocked_at, testing_updated_at)
// stay out for the same reason: each of them can be written while the REQ is
// still waiting to be claimed, so admitting them would charge queue time to the
// work. The end of the span is still completed_at.
func TestImplementationSpanOpensAtTheEarliestLifecycleStamp(t *testing.T) {
	for _, testCase := range []struct {
		caseName     string
		ticket       *RequestTicket
		wantMeasured bool
		wantSpan     time.Duration
		wantReason   string
		requirement  string
	}{
		{
			caseName: "a claim stamp rewritten after the phase work still measures the phase work",
			ticket: &RequestTicket{
				ClaimedAt:         "2026-09-04T23:00:06Z",
				PlanningAt:        "2026-09-04T16:49:45Z",
				DispatchAt:        "2026-09-04T16:52:00Z",
				BuilderHandbackAt: "2026-09-04T17:24:00Z",
				IntegrationAt:     "2026-09-04T17:26:00Z",
				CompletedAt:       "2026-09-04T23:01:29Z",
			},
			wantMeasured: true,
			wantSpan:     6*time.Hour + 11*time.Minute + 44*time.Second,
			wantReason:   "idle-gap",
			requirement:  "the origin is planning_at 16:49:45, the earliest stamp, not the 23:00:06 claim",
		},
		{
			caseName: "an earliest claim stamp reads exactly as it did before",
			ticket: &RequestTicket{
				ClaimedAt:         "2026-09-01T10:00:00Z",
				PlanningAt:        "2026-09-01T10:05:00Z",
				DispatchAt:        "2026-09-01T10:10:00Z",
				BuilderHandbackAt: "2026-09-01T10:30:00Z",
				IntegrationAt:     "2026-09-01T10:35:00Z",
				ReviewAt:          "2026-09-01T10:45:00Z",
				CompletedAt:       "2026-09-01T11:15:00Z",
				ReleaseAt:         "2026-09-01T11:20:00Z",
			},
			wantMeasured: true,
			wantSpan:     75 * time.Minute,
			requirement:  "the control: historical cards whose claim is already earliest must not move",
		},
		{
			caseName: "an unparseable stamp is skipped rather than fatal",
			ticket: &RequestTicket{
				ClaimedAt:   "2026-09-01T12:00:00Z",
				PlanningAt:  "yesterday",
				DispatchAt:  "2026-09-01T11:00:00Z",
				CompletedAt: "2026-09-01T13:00:00Z",
			},
			wantMeasured: true,
			wantSpan:     2 * time.Hour,
			requirement:  "the garbage planning stamp neither wins the minimum nor blocks the good dispatch stamp",
		},
		{
			caseName:     "a completion stamp with no lifecycle stamp at all measures nothing",
			ticket:       &RequestTicket{CompletedAt: "2026-09-01T13:00:00Z"},
			wantMeasured: false,
			requirement:  "no origin means unmeasured, never a span of zero that would print as instant work",
		},
		{
			caseName: "created_at never opens the span",
			ticket: &RequestTicket{
				CreatedAt:   "2026-09-01T08:00:00Z",
				ClaimedAt:   "2026-09-04T10:00:00Z",
				CompletedAt: "2026-09-04T10:30:00Z",
			},
			wantMeasured: true,
			wantSpan:     30 * time.Minute,
			requirement:  "queue wait is not implementation time, so three days of waiting stay out of the span",
		},
		{
			caseName: "the non-pipeline state stamps never open the span",
			ticket: &RequestTicket{
				StatusChangedAt:  "2026-09-01T08:00:00Z",
				BlockedAt:        "2026-09-01T09:00:00Z",
				TestingUpdatedAt: "2026-09-01T09:30:00Z",
				ClaimedAt:        "2026-09-04T10:00:00Z",
				CompletedAt:      "2026-09-04T10:30:00Z",
			},
			wantMeasured: true,
			wantSpan:     30 * time.Minute,
			requirement:  "each of these three is written while a REQ can still be waiting, so they carry queue time, not work",
		},
		{
			caseName: "a reversed pair is still reversed when the origin is not the claim",
			ticket: &RequestTicket{
				PlanningAt:  "2026-09-04T12:45:00Z",
				ClaimedAt:   "2026-09-04T13:00:00Z",
				CompletedAt: "2026-09-04T10:05:00Z",
			},
			wantMeasured: true,
			wantSpan:     -(2*time.Hour + 40*time.Minute),
			wantReason:   "reversed",
			requirement:  "the reversed verdict keys on the origin the span actually used",
		},
	} {
		t.Run(testCase.caseName, func(t *testing.T) {
			span := measureImplementationSpan(testCase.ticket)
			if span.StampsParsed != testCase.wantMeasured {
				t.Fatalf("StampsParsed = %v, want %v (%s)", span.StampsParsed, testCase.wantMeasured, testCase.requirement)
			}
			if !testCase.wantMeasured {
				if span.WallMinutes != 0 || span.ExclusionReason != "" {
					t.Fatalf("unmeasured span carried %v min / %q, want the zero value (%s)",
						span.WallMinutes, span.ExclusionReason, testCase.requirement)
				}
				return
			}
			if span.WallMinutes != testCase.wantSpan.Minutes() {
				t.Errorf("span = %v min, want %v min (%s)", span.WallMinutes, testCase.wantSpan.Minutes(), testCase.requirement)
			}
			if span.ExclusionReason != testCase.wantReason {
				t.Errorf("verdict = %q, want %q (%s)", span.ExclusionReason, testCase.wantReason, testCase.requirement)
			}
		})
	}
}

// The anti-drift pin for the origin rule. The eligible set is DERIVED — the
// declared enumeration in model.go minus the documented exclusions — so this
// test is the only place the eight work-pipeline field names are written down a
// second time. That second spelling is the tripwire: a stamp added to the schema
// becomes origin-eligible by default and fails the comparison below, which is
// the prompt to decide whether it records work or queue time before a hundred
// archived cards silently move.
//
// The reverse direction matters too. An exclusion naming a field the schema no
// longer declares is dead weight that reads like a live rule, so every excluded
// name must still appear in the enumeration.
func TestImplementationSpanOriginEligibilityCoversTheDeclaredSchema(t *testing.T) {
	stampInstant := "2026-09-04T10:00:00Z"
	everyStamp := &RequestTicket{
		RequestId:         "REQ-909",
		CreatedAt:         stampInstant,
		ClaimedAt:         stampInstant,
		CompletedAt:       stampInstant,
		PlanningAt:        stampInstant,
		DispatchAt:        stampInstant,
		BuilderHandbackAt: stampInstant,
		IntegrationAt:     stampInstant,
		ReviewAt:          stampInstant,
		RemediationAt:     stampInstant,
		ReReviewAt:        stampInstant,
		ReleaseAt:         stampInstant,
		StatusChangedAt:   stampInstant,
		BlockedAt:         stampInstant,
		TestingUpdatedAt:  stampInstant,
	}

	declaredFields := map[string]bool{}
	var eligibleFields []string
	for _, lifecycleStamp := range lifecycleTimestampFields(everyStamp) {
		declaredFields[lifecycleStamp.FieldName] = true
		if _, excluded := implementationSpanOriginExcludedFields[lifecycleStamp.FieldName]; !excluded {
			eligibleFields = append(eligibleFields, lifecycleStamp.FieldName)
		}
	}
	sort.Strings(eligibleFields)

	wantEligible := []string{
		"builder_handback_at",
		"claimed_at",
		"dispatch_at",
		"integration_at",
		"planning_at",
		"re_review_at",
		"remediation_at",
		"review_at",
	}
	if strings.Join(eligibleFields, ",") != strings.Join(wantEligible, ",") {
		t.Fatalf("origin-eligible stamps = %v, want %v — a stamp joined or left the schema, so classify it as work or as queue/end time before this rule moves archived cards",
			eligibleFields, wantEligible)
	}

	for excludedField, reason := range implementationSpanOriginExcludedFields {
		if !declaredFields[excludedField] {
			t.Errorf("%q is excluded from span origins (%q) but the schema no longer declares it", excludedField, reason)
		}
		if reason == "" {
			t.Errorf("%q is excluded from span origins with no stated reason", excludedField)
		}
	}
}

// One definition, two readers. A second ceiling — or a second subtraction order —
// introduced on either side breaks this and nothing else in the suite would.
//
// The ceiling half of that claim needs the fixture to STRADDLE the ceiling, not
// merely to span it widely: three samples at 40 min, 18 h and −3 h agree under any
// second ceiling anywhere in (40 min, 18 h), which is most of the plausible ones.
// The straddling pair below is derived FROM activityGapCeiling, so a second
// definition disagrees with the real one at the only place a threshold can be
// caught — its own boundary — and moving the real ceiling moves the pair with it.
func TestImplementationSpanAgreesWithTheDurationsAggregate(t *testing.T) {
	ceilingClaim := time.Date(2026, 7, 5, 6, 0, 0, 0, time.UTC)
	tickets := []*RequestTicket{
		durationTicket("REQ-410", "A", "2026-07-05T09:00:00Z", "2026-07-05T09:40:00Z"),
		durationTicket("REQ-411", "B", "2026-07-05T09:00:00Z", "2026-07-06T03:00:00Z"),
		durationTicket("REQ-412", "C", "2026-07-05T12:00:00Z", "2026-07-05T09:00:00Z"),
		durationTicket("REQ-413", "B", ceilingClaim.Format(time.RFC3339),
			ceilingClaim.Add(activityGapCeiling).Format(time.RFC3339)),
		durationTicket("REQ-414", "B", ceilingClaim.Format(time.RFC3339),
			ceilingClaim.Add(activityGapCeiling+time.Minute).Format(time.RFC3339)),
	}
	aggregate := buildDurationAggregate(tickets)
	if len(aggregate.Samples) != len(tickets) {
		t.Fatalf("aggregate holds %d samples for %d tickets; the agreement has nothing to compare", len(aggregate.Samples), len(tickets))
	}

	verdictsWitnessed := map[string]bool{}
	for _, ticket := range tickets {
		sample := findDurationSample(t, aggregate, ticket.RequestId)
		span := measureImplementationSpan(ticket)
		if span.WallMinutes != sample.WallMinutes {
			t.Errorf("%s: card span = %v min, Durations sample = %v min", ticket.RequestId, span.WallMinutes, sample.WallMinutes)
		}
		if span.ExclusionReason != sample.DayMedianExclusion {
			t.Errorf("%s: card verdict = %q, Durations verdict = %q", ticket.RequestId, span.ExclusionReason, sample.DayMedianExclusion)
		}
		verdictsWitnessed[span.ExclusionReason] = true
	}
	// Vacuity guard: agreement over one verdict is not agreement about the rule.
	for _, requiredVerdict := range []string{"", "idle-gap", "reversed"} {
		if !verdictsWitnessed[requiredVerdict] {
			t.Fatalf("the fixture never produced the %q verdict, so this test cannot witness a disagreement about it", requiredVerdict)
		}
	}
	// Second vacuity guard, for the ceiling half specifically: the straddling pair
	// must actually land on opposite sides of the real ceiling, or a second ceiling
	// could sit between them and agree with the first everywhere this test looks.
	atCeiling := findDurationSample(t, aggregate, "REQ-413")
	pastCeiling := findDurationSample(t, aggregate, "REQ-414")
	if atCeiling.DayMedianExclusion != "" || pastCeiling.DayMedianExclusion != "idle-gap" {
		t.Fatalf("the straddling pair read %q / %q, want \"\" / \"idle-gap\" — it no longer brackets the ceiling, so a second ceiling would pass unnoticed",
			atCeiling.DayMedianExclusion, pastCeiling.DayMedianExclusion)
	}
}

func TestPhaseBreakdownUsesObservedPipelineOrderAndKeepsCalibrationSpan(t *testing.T) {
	ticket := &RequestTicket{
		ClaimedAt:         "2026-09-01T10:00:00Z",
		PlanningAt:        "2026-09-01T10:05:00Z",
		DispatchAt:        "2026-09-01T10:10:00Z",
		BuilderHandbackAt: "2026-09-01T10:30:00Z",
		IntegrationAt:     "2026-09-01T10:35:00Z",
		ReviewAt:          "2026-09-01T10:45:00Z",
		RemediationAt:     "2026-09-01T11:00:00Z",
		ReReviewAt:        "2026-09-01T11:10:00Z",
		CompletedAt:       "2026-09-01T11:15:00Z",
		ReleaseAt:         "2026-09-01T11:20:00Z",
	}
	breakdown := buildPhaseBreakdown(ticket)
	want := []struct {
		field    string
		label    string
		previous string
		minutes  float64
	}{
		{"planning_at", "Planning", "Claimed", 5},
		{"dispatch_at", "Dispatch", "Planning", 5},
		{"builder_handback_at", "Builder handback", "Dispatch", 20},
		{"integration_at", "Integration", "Builder handback", 5},
		{"review_at", "Review", "Integration", 10},
		{"remediation_at", "Remediation", "Review", 15},
		{"re_review_at", "Re-review", "Remediation", 10},
		{"completed_at", "Completed", "Re-review", 5},
		{"release_at", "Release", "Completed", 5},
	}
	if len(breakdown) != len(want) {
		t.Fatalf("phase breakdown has %d entries, want %d: %#v", len(breakdown), len(want), breakdown)
	}
	for index, expectation := range want {
		got := breakdown[index]
		if got.FieldName != expectation.field || got.Label != expectation.label ||
			got.PreviousLabel != expectation.previous || !got.HasElapsed || got.ElapsedMinutes != expectation.minutes {
			t.Errorf("phase %d = %#v, want field=%q label=%q previous=%q minutes=%v",
				index, got, expectation.field, expectation.label, expectation.previous, expectation.minutes)
		}
	}

	// The control for the origin rule at the phase-breakdown seam: claimed_at is
	// already this ticket's earliest stamp, so the span it opens must still be
	// the 75 minutes it was before the origin moved off claimed_at.
	calibration := measureImplementationSpan(ticket)
	if !calibration.StampsParsed || calibration.WallMinutes != 75 {
		t.Fatalf("an earliest claimed_at no longer measures the whole claim-to-completion span: %#v", calibration)
	}
}

func TestPhaseBreakdownOmitsSkippedMalformedAndHistoricalPhases(t *testing.T) {
	skipped := &RequestTicket{
		ClaimedAt:   "2026-09-01T10:00:00Z",
		PlanningAt:  "not-a-timestamp",
		DispatchAt:  "2026-09-01T10:10:00Z",
		ReviewAt:    "2026-09-01T10:40:00Z",
		CompletedAt: "2026-09-01T10:45:00Z",
		ReleaseAt:   "2026-09-01T10:50:00Z",
	}
	breakdown := buildPhaseBreakdown(skipped)
	wantFields := []string{"dispatch_at", "review_at", "completed_at", "release_at"}
	wantPrevious := []string{"Claimed", "Dispatch", "Review", "Completed"}
	wantMinutes := []float64{10, 30, 5, 5}
	if len(breakdown) != len(wantFields) {
		t.Fatalf("skipped-phase breakdown = %#v, want %d observed entries", breakdown, len(wantFields))
	}
	for index := range wantFields {
		if breakdown[index].FieldName != wantFields[index] || breakdown[index].PreviousLabel != wantPrevious[index] || breakdown[index].ElapsedMinutes != wantMinutes[index] {
			t.Errorf("entry %d = %#v, want %s since %s after %v min", index, breakdown[index], wantFields[index], wantPrevious[index], wantMinutes[index])
		}
	}

	historical := &RequestTicket{ClaimedAt: "2026-09-01T10:00:00Z", CompletedAt: "2026-09-01T10:45:00Z"}
	if got := buildPhaseBreakdown(historical); len(got) != 0 {
		t.Fatalf("historical REQ with no phase observations fabricated a breakdown: %#v", got)
	}
	if got := buildPhaseBreakdown(nil); len(got) != 0 {
		t.Fatalf("nil ticket fabricated a breakdown: %#v", got)
	}
}
