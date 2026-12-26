package main

import (
	"sort"
	"time"
)

// Activity aggregation for the board's Activity view: what changed on the queue,
// and when. One row per lifecycle STAMP, newest first, so a REQ carries as many
// rows as it has stamps. STATUS DOES NOT FILTER IT: claimed, blocked, cancelled
// and failed REQs belong here as much as completed ones.
//
// Everything comes from stamps the board already parsed onto each ticket.
//
// THE WINDOW IS NOT APPLIED HERE. Every row ships and the client filters against
// the wall clock at render time, as recentlyDoneIds does in web/board-cards.js,
// so a tab left open does not keep counting "last 24 hours" from page generation.
// Go callers window with isWithinRecentWindow (model.go), the one definition.

// ActivityRow is one lifecycle transition of one REQ. A REQ contributes as many
// rows as it carries parseable stamps, so RequestId is not unique across rows.
type ActivityRow struct {
	RequestId string

	// StampField is the frontmatter field StampTime was read from. It ships to
	// the client so a reader can go straight to the line that produced the row,
	// which is what makes a missing stamp diagnosable rather than merely absent.
	StampField string
	StampTime  time.Time

	// Transition is what happened, in words — "work merged", not
	// "integration_at". Decided in Go by lifecycleTimestampFields so the client
	// never becomes a second definition of what a stamp means.
	Transition string
}

// buildActivityRows returns one row per parseable lifecycle stamp across every
// ticket, newest first. lifecycleTimestampFields (model.go) lists the stamps, so
// one added to the schema reaches this surface without an edit here.
//
// A stamp that does not parse is SKIPPED, never dated from the zero time: a
// made-up instant would read as real evidence.
func buildActivityRows(tickets []*RequestTicket) []ActivityRow {
	rows := make([]ActivityRow, 0, len(tickets))
	for _, ticket := range tickets {
		if ticket == nil {
			continue
		}
		for _, field := range lifecycleTimestampFields(ticket) {
			parsedInstant, parsedOk := parseTimestamp(field.RawValue)
			if !parsedOk {
				continue
			}
			rows = append(rows, ActivityRow{
				RequestId:  ticket.RequestId,
				StampField: field.FieldName,
				StampTime:  parsedInstant,
				Transition: field.Transition,
			})
		}
	}
	sort.Slice(rows, func(first, second int) bool {
		if !rows[first].StampTime.Equal(rows[second].StampTime) {
			return rows[first].StampTime.After(rows[second].StampTime)
		}
		// Ties are broken in the comparator, never left to the sort's stability:
		// otherwise the input order decides, and the order silently changes the
		// next time the tree walk returns tickets in a different sequence.
		if rows[first].RequestId != rows[second].RequestId {
			return rows[first].RequestId > rows[second].RequestId
		}
		// The REQ id cannot separate two stamps of ONE ticket written at one
		// instant, which is the common case rather than the exotic one: the work
		// loop writes completed_at and status_changed_at together. The stamp
		// field is the last key. It sorts ascending because a field name carries
		// no notion of newer or older — the direction is arbitrary and only the
		// determinism matters, unlike the id above, where the larger number is
		// the newer REQ.
		return rows[first].StampField < rows[second].StampField
	})
	return rows
}
