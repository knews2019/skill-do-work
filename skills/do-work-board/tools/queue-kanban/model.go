package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var readTicketFile = os.ReadFile

// CompletionTimeSource records how a RequestTicket's completion instant was
// resolved, so a consumer can tell an authoritative frontmatter timestamp from a
// best-effort git or filesystem fallback.
type CompletionTimeSource string

const (
	// CompletionFromFrontmatter means the completed_at frontmatter value was used.
	CompletionFromFrontmatter CompletionTimeSource = "frontmatter"
	// CompletionFromGitLog means the commit hash's git committer date was used.
	CompletionFromGitLog CompletionTimeSource = "git"
	// CompletionUnresolved means no completion instant could be determined.
	// (File mtime is deliberately NOT a source: a clone, checkout, or tarball
	// extraction resets every mtime to "now", which stamped months-old REQs as
	// completed today and buried the real recent work.)
	CompletionUnresolved CompletionTimeSource = "unresolved"
)

// undatedCalendarDayKey buckets REQs that should carry a day but whose instant
// could not be resolved. They stay visible on the calendar (never silently
// dropped) but carry no fabricated date.
const undatedCalendarDayKey = "undated"

// queuedCalendarDayKey buckets REQs that have not started, so they have no day
// to be placed on rather than a missing one. The band renders above the newest
// dated day — the calendar reads newest-first, so "not yet" belongs at the top.
const queuedCalendarDayKey = "queued"

// futureTimestampSkewAllowance is how far past the board's `now` a frontmatter
// timestamp may parse before it is flagged as future-dated. Two minutes absorbs
// ordinary clock skew between machines; anything beyond it is bookkeeping
// damage, and futureStampCauseClause names the two ways it happens (the
// Timestamp rule in actions/work-reference.md requires the current UTC instant).
// Mirrored by futureInstantSkewAllowanceMs in web/board-core.js — keep the two
// in lock-step.
const futureTimestampSkewAllowance = 2 * time.Minute

// futureStampCauseClause is the shared diagnosis for a stamp that cannot be
// real, spliced into every message that reports one. Both causes are observed,
// and naming only the timezone one tells a reader who guessed the stamp that
// their clock is misconfigured — a bug they will not find, because an
// extrapolated stamp is not a timezone problem. The remedy is the same either
// way — rewrite with the current UTC instant — so each call site keeps its own
// fix instruction and shares only the diagnosis.
//
// Both causes are named before the parenthetical, deliberately: an elaboration
// placed between them lets a skimmer stop early and read a one-cause sentence,
// which is a milder form of the defect this constant exists to fix.
//
// One constant because three renderers say it — the generate-time data warning,
// the reversed-span completion-anomaly reason, and verify's future-`claimed_at`
// finding — and three hand-maintained copies is how a fourth cause gets added to
// one of them and not the others. Mirrored verbatim by futureStampCauseText in
// web/board-core.js, which the client's two tooltips render — keep the two in
// lock-step; nothing in the build compares them, so
// TestFutureStampCauseClauseMatchesTheShippedClient and the badge/stopwatch
// behavior probes are the guard. That copy is why this REQ existed: the Go half
// gained a cause and the JS half did not.
//
// Doctor's TIMESTAMP-FUTURE finding owns command-side timestamp diagnosis and
// consumes typed timestamp evidence independently. It does not copy this board
// explanation into an action file, so the two renderer constants above are the
// only wording pair that must remain byte-identical.
const futureStampCauseClause = "local wall-clock time written with a Z suffix, " +
	"or a fabricated value (guessed or extrapolated instead of read from the clock)"

// RequestTicket is one parsed REQ-*.md file: its frontmatter fields (with status
// normalized and commit-hash variants collapsed), the raw Markdown body kept for
// later HTML rendering, where it was found in the tree, and how its completion
// instant was resolved.
type RequestTicket struct {
	RequestId         string // canonical "REQ-NNNN" (frontmatter id, else derived from the filename)
	Title             string
	Status            string // normalized status (complete/done/finished/closed → completed)
	OriginalStatus    string // verbatim frontmatter status before normalization
	OriginalDomain    string // verbatim frontmatter domain before normalization ("" when absent)
	OriginalRoute     string // verbatim frontmatter route before normalization ("" when absent)
	Error             string // verbatim failure summary; display only
	ErrorType         string // normalized error_type; display only
	OriginalErrorType string // verbatim error_type before normalization ("" when absent)
	// Set when a PRESENT schema-backed display value is outside its canonical
	// enum. Each ticket keeps rendering the field's documented read result while
	// collectSchemaFieldWarnings raises the matching data warning. The value
	// resolves; the footprint is not optional (Schema Read Contract item 3,
	// "Never silently drop").
	DomainUnrecognized    bool
	RouteUnrecognized     bool
	ErrorTypeUnrecognized bool

	// Set by bucketColumns when the normalized status falls outside the Schema
	// Read Contract vocabulary (actions/work-reference.md). The ticket is parked
	// in Needs input / Blocked and the frontend highlights it as invalid with a
	// fix prompt — never silently dropped.
	StatusUnrecognized bool

	CreatedAt   string // raw frontmatter timestamp text, "" when absent
	ClaimedAt   string
	CompletedAt string // raw frontmatter completed_at text, "" when absent

	// Optional observed work-pipeline milestones. Missing or unparseable values
	// are ignored by the phase-breakdown reader; they never fabricate a phase or
	// alter the claimed_at -> completed_at calibration span.
	PlanningAt        string
	DispatchAt        string
	BuilderHandbackAt string
	IntegrationAt     string
	ReviewAt          string
	RemediationAt     string
	ReReviewAt        string
	ReleaseAt         string

	// status_changed_at — stamped by actions on any status flip that has no
	// dedicated *_at stamp of its own (answered → pending, unblock → pending,
	// manual resets; see actions/work-reference.md).
	// Display-only: the state timer prefers it over created_at/file-mtime for
	// pending-tier cards; no column logic reads it.
	StatusChangedAt string // raw frontmatter timestamp text, "" when absent

	CommitHash      string // resolved from commit / commit_hash / green_commit / commit_green / impl_commit
	CommitHashField string // the frontmatter key CommitHash came from, "" when absent
	UserRequestId   string // "UR-NNN" upward pointer (the reliable REQ→UR link), "" when absent
	ReviewGenerated bool   // exact review_generated: true marker; verify-only, with no display or scheduling role
	Sweep           bool   // exact sweep: true marker — a consolidation sweep carrying an ## Instances checklist (Fold-First Rule, actions/capture-reference.md); display-only card chip + drawer row, no column logic
	// Instance counts parsed from the body's ## Instances checklist when Sweep
	// is set: unticked `- [ ]` vs ticked `- [x]` lines up to the next ## heading.
	// Display-only — the work pipeline reads the file itself, never these.
	SweepInstancesOpen int
	SweepInstancesDone int
	Domain             string

	// Testing-track placeholders written by the board's testing view (see
	// testing.go). Orthogonal to Status: the work pipeline never reads them and
	// the board never writes Status.
	TestingStatus         string // normalized testing status ("" = not tested yet)
	OriginalTestingStatus string // verbatim frontmatter testing_status before normalization
	// Set when a non-empty testing_status normalizes to nothing in the canonical
	// vocabulary — the ticket renders as not-yet-tested with an invalid flag and
	// a data warning, never silently.
	TestingStatusUnrecognized bool
	TestedBy                  string // tester profile name, "" when absent
	TestingUpdatedAt          string // raw frontmatter timestamp text, "" when absent
	TestingFeedback           string // feedback text (present while testing_status is returned)

	DependsOn []string // canonical dependency REQ ids (depends_on wins over legacy dependencies)
	// blocked_by names the external condition a `status: blocked` REQ waits on
	// (e.g. "LM Studio running locally"). Free text is the modern shape and
	// parses as a one-element list; a legacy id-LIST value renders joined for
	// display only — it is NOT a dependency edge (dependency gating is DependsOn).
	BlockedBy    []string // external-condition text (or legacy ids), kept distinct from DependsOn
	BlockedAt    string   // raw frontmatter timestamp text for the blocked flip, "" when absent
	BlockedCheck string   // optional shell probe command (display only; the pipeline, not the board, runs it), "" when absent
	Related      []string // soft relations (not dependency edges)
	// write_set names the repo-relative paths/globs the REQ expects to write.
	// Read verbatim, never normalized, and never used for column logic; it is a
	// display-only field at any builder count (under fan-out dispatch it is
	// advisory input to a human's pick and the merge is the non-interference
	// proof, so nothing schedules on it) feeding only the overlaps badge below.
	WriteSet []string

	// assigned_to names the session a pending REQ is earmarked for — the advisory
	// cooperative claim marker. Read VERBATIM: no case folding and no alias map,
	// because there is no canonical vocabulary of session names to normalize
	// against. coerceScalarToString does trim surrounding whitespace, which is the
	// same treatment every field in this class gets (write_set and prime_files go
	// through it per element) and is deliberate — padding survives only explicit
	// YAML quoting, means nothing in a name, and preserving it would make
	// " cloud-alpha " a different session from "cloud-alpha". On the board it is
	// a badge, a drawer row, and one placement rule: a pending REQ with no unmet
	// dependency and a non-empty value sits in Pending → Earmarked instead of
	// Ready, so Ready keeps meaning "the run takes it next". The board never
	// orders across groups, schedules, or gates on it; the one reader that acts
	// on it is the work pipeline's default scan, which skips and reports an
	// assigned REQ as a courtesy and is overridden by explicit targeting
	// (actions/work.md Step 1). Keep this parser in lock-step with the
	// Schema Read Contract in actions/work-reference.md — a change to either lands
	// in the same commit as the other. "" when absent, which reads as unassigned.
	AssignedTo string

	// Derived by bucketColumns, in the same switch arm that picks the column, so
	// the column and the sentence explaining it cannot drift apart. Plain words
	// restating actions/board.md (Needs input · Blocked, Waiting on
	// dependencies) and the Earmarked badge tooltip. Empty for terminal tickets.
	// Read by `open-work --format json` (do-work-cli run-status quotes it).
	PlacementReason string

	// Derived by annotateWriteSetOverlap after bucketing — never read from
	// frontmatter. Other pending/claimed REQ ids whose write_set intersects this
	// one's, in id order. Display only (badge + drawer row): it makes contention
	// visible before a run, and nothing on the board branches on it.
	WriteSetOverlaps []string

	// Derived by annotateDependencyState after every ticket is parsed — never
	// read from frontmatter.
	UnmetDependencies []string // DependsOn entries that are not source-ready (a dangling id counts as unmet)
	Dependents        []string // REQ ids whose depends_on names this ticket, in id order — the reverse edge

	Route string
	Batch string

	// impact — whether anyone would ever notice the work (impact-critical |
	// impact-user-visible | impact-rule-change | impact-negligible), judged by
	// the two questions in actions/review-work.md Step 10. Written by capture
	// and by automatic follow-up creation from the finding's recorded token —
	// the token IS the field value. Absent or unrecognized reads as the contract
	// default impact-user-visible, deliberately never impact-negligible, so
	// absence is not mistakable for the user's stop signal. DISPLAY ONLY — a
	// card chip (rendered for every value except the default) and a drawer row;
	// the board never buckets, orders, or schedules on it. Keep this parser in
	// lock-step with the Schema Read Contract in actions/work-reference.md — a
	// change to either lands in the same commit as the other.
	Impact             string
	OriginalImpact     string // verbatim frontmatter impact before normalization ("" when absent)
	ImpactUnrecognized bool

	// priority is the user's authored ordering inside each Pending group (Ready,
	// Waiting, Earmarked). It never changes dependency readiness or status.
	Priority             string
	OriginalPriority     string
	PriorityUnrecognized bool

	// effort_estimate — the triage bit separating small mechanical fixes from
	// real work (effort-mechanical | effort-substantive). A judgment about SIZE,
	// made by whoever writes the REQ and never derived from the impact verdict;
	// capture, review follow-up creation, and Discovered Tasks creation judge it
	// on every new REQ by the same three-way standard. Absent or unrecognized
	// reads as the contract default effort-substantive, and the read-only
	// `trivial`/`normal` aliases carry
	// every REQ written before the rename. DISPLAY ONLY at any builder count —
	// a card chip (rendered only when effort-mechanical) and a drawer row; the
	// board never buckets, orders, or schedules on it. Keep this parser in
	// lock-step with the Schema Read Contract in actions/work-reference.md — a
	// change to either lands in the same commit as the other.
	EffortEstimate             string
	OriginalEffortEstimate     string // verbatim frontmatter effort_estimate before normalization ("" when absent)
	EffortEstimateUnrecognized bool

	// The informational forecast from the nested `estimate:` block —
	// p50_active_minutes, roughly a 50% chance of finishing within that many
	// ACTIVE agent minutes. READ ONLY, and read by exactly one consumer: the
	// board's UR progress summary states each unfinished member's remaining
	// active time from it. Nothing schedules, gates, orders, or buckets on it,
	// and the Timeline deliberately keeps using its own projection median (see
	// timelineChainStart) rather than this value. The block is nested, so it
	// survives only the STRICT frontmatter parse; the salvage path is flat by
	// design and drops it, which is why presence is a separate flag — absence
	// there means "could not be read", never zero minutes.
	// Keep this parser in lock-step with the `estimate:` block in
	// actions/work-reference.md — a change to either lands in the same commit
	// as the other.
	HasEstimateP50ActiveMinutes bool
	EstimateP50ActiveMinutes    float64

	// FrontmatterMarkdown is the ORIGINAL fence bytes — everything up to and
	// including the closing `---` and its newline — sliced at the body offset
	// splitFrontmatter reports rather than re-serialized from the parsed
	// fields. Re-serializing would lose
	// key order, comments, trailing spaces and CRLF endings, and the board's Copy
	// payload has to round-trip back into a valid file on disk. Empty when the file
	// has no frontmatter; never fabricated.
	FrontmatterMarkdown string
	BodyMarkdown        string // raw Markdown body after the closing frontmatter fence

	FilePath    string // absolute path on disk
	TreeSection string // "queue" | "working" | "archive"

	// The REQ file's mtime at parse time (zero when stat fails). ONLY a
	// last-resort fallback for the live state timer of pending-tier cards —
	// mtime stays prohibited for completion dating (see resolveCompletionTime:
	// clones/checkouts reset it), and it must never outrank a dedicated stamp
	// like claimed_at (the pipeline appends sections to the file all through a
	// claim, so mtime would reset the claim stopwatch on every write).
	FileModifiedAt time.Time

	CompletionTime       time.Time            // resolved completion instant (zero when unresolved)
	CompletionTimeSource CompletionTimeSource // how CompletionTime was resolved

	// Set by buildBoard (via detectCompletionAnomaly) for terminal-resolved
	// tickets whose completion bookkeeping is broken: no completion instant at
	// all, a completed_at that fails parseTimestamp, or a consulted commit-hash
	// field git cannot resolve. Anomalous tickets surface in the dedicated
	// CompletionAnomalies column — never sorted or counted as if completed
	// "now" (no fabricated instant), and never silently dropped.
	CompletionAnomaly       bool
	CompletionAnomalyReason string // names the broken field(s); "" when no anomaly

	// Derived by detectFutureTimestampFields against the board's `now` — never
	// read from frontmatter. Each entry is "<field> <raw value>" for a stamp
	// that parses to later than now + futureTimestampSkewAllowance — the
	// signature of a stamp that was not read from the clock (see
	// futureStampCauseClause). The frontend badges the card, and a board
	// warning names the fix; nil when every stamp is sane.
	FutureTimestampFields []string
}

// UserRequestTicket is one parsed UR input.md plus the REQ ids grouped under it.
// The grouping is built from each REQ's user_request upward pointer (the reliable
// link), so RequestIds is populated even for a UR whose input.md is missing — in
// which case InputFilePresent is false and the node is synthesized.
type UserRequestTicket struct {
	UserRequestId string
	Title         string
	CreatedAt     string
	// Same contract as RequestTicket.FrontmatterMarkdown — original fence bytes,
	// never re-serialized. URs are a separate parse path and need it too, because
	// the drawer copies them the same way.
	FrontmatterMarkdown string
	BodyMarkdown        string
	FilePath            string
	InputFilePresent    bool
	RequestIds          []string // REQ ids that point here via user_request, in id order
}

// DependencyEdge is one resolved depends_on relationship: FromRequestId depends
// on ToRequestId. Resolved reports whether ToRequestId matched a parsed ticket
// (a dependency may point at an id not present in the current tree).
type DependencyEdge struct {
	FromRequestId string
	ToRequestId   string
	Resolved      bool
}

// DependencyGraph holds every depends_on edge plus forward and reverse adjacency
// lookups keyed by REQ id.
type DependencyGraph struct {
	Edges      []DependencyEdge
	DependsOn  map[string][]string // RequestId → ids it depends on
	Dependents map[string][]string // RequestId → ids that depend on it
}

// CalendarEntryKind is why a CalendarEntry sits where it sits: which instant
// placed it on the timeline. The kind drives the band ordering buildCalendar
// emits; the chip's colour comes from Status, not from this.
type CalendarEntryKind string

const (
	// CalendarCompletionEntry is a terminal REQ placed on the day it resolved —
	// completed*, cancelled, or failed.
	CalendarCompletionEntry CalendarEntryKind = "completion"
	// CalendarClaimEntry is a claimed REQ placed on the day it was claimed. Its
	// day is therefore a start, not an end, and an old one is a staleness signal.
	CalendarClaimEntry CalendarEntryKind = "claim"
	// CalendarQueuedEntry is a REQ that has not started, so it has no defensible
	// day at all: pending, pending-answers, the blocked family, and anything
	// whose status survived normalization unrecognized.
	CalendarQueuedEntry CalendarEntryKind = "queued"
)

// CalendarEntry places one REQ on the calendar timeline, recording the instant
// that placed it, how that instant was resolved, and a UTC day bucket key.
// Every parsed REQ earns exactly one entry — the calendar is the whole queue,
// not just its finished half.
type CalendarEntry struct {
	RequestId  string
	Kind       CalendarEntryKind
	Status     string    // normalized status; what the client colours the chip by
	EntryTime  time.Time // completion instant, claim instant, or zero
	TimeSource CompletionTimeSource
	DayKey     string // "2006-01-02" UTC bucket, or the queued/undated sentinels
}

// QueueNote is one line of do-work/notes.md — a lightweight, dated next-step
// hint written by `do-work-toolbox note`. A note is deliberately NOT a REQ: it has no
// frontmatter, no status, and no id, so it never enters a column, the calendar,
// or the dependency graph. The board surfaces notes the way `do-work roadmap`
// does — verbatim, in append order, above the queue.
type QueueNote struct {
	NoteDate string // "YYYY-MM-DD" from the standard `- [date] text` prefix, "" when the line carries none
	NoteText string // the note text with its bullet and date prefix stripped
}

// BoardColumns holds the active-work buckets. Completed REQs older than the
// recent window are NOT represented here — they live in Board.Calendar.
type BoardColumns struct {
	Pending             []*RequestTicket // status pending and blocked with an unmet dependency (the union of PendingReady, PendingWaiting and PendingEarmarked)
	PendingReady        []*RequestTicket // status pending, unassigned, with every depends_on target source-ready — the run's default scan takes it
	PendingWaiting      []*RequestTicket // pending or blocked with at least one unmet dependency, assigned or not — not yet actionable
	PendingEarmarked    []*RequestTicket // status pending with no unmet dependency and a non-empty assigned_to — the run's default scan skips it
	Claimed             []*RequestTicket // status claimed
	NeedsInputOrBlocked []*RequestTicket // operator-actionable pending-answers / blocked-with-no-unmet-deps / blocked-* / failed
	RecentlyDone        []*RequestTicket // completed*/cancelled whose completion instant is within the window

	// Terminal-resolved tickets flagged CompletionAnomaly. Surfaced in EVERY
	// mode regardless of the recent window and no matter how old — the missing
	// completed_at is a bookkeeping bug the user wants to see and fix. A
	// ticket dated via git despite a broken field appears here AND (window
	// permitting) in RecentlyDone.
	CompletionAnomalies []*RequestTicket
}

// Board is the complete parsed model of the do-work queue: every ticket, the
// active board columns, the UR grouping, the dependency graph, and the
// completion calendar. It is the stable contract the generate/serve stages
// consume.
type Board struct {
	GeneratedAt  time.Time     // the `now` the board was built against
	RecentWindow time.Duration // window used to populate Columns.RecentlyDone
	ProjectName  string        // base name of the repo root (the parent project this board belongs to)
	RepoRoot     string        // absolute repo root the tree was walked from (existence checks for file-path mentions)

	AllRequests  []*RequestTicket          // every parsed REQ, in id order
	RequestsById map[string]*RequestTicket // RequestId → ticket (first occurrence wins)

	UserRequests     []*UserRequestTicket          // every UR (parsed or synthesized), in id order
	UserRequestsById map[string]*UserRequestTicket // UserRequestId → ticket

	Retired          retiredRecords
	RetiredReadError string

	Columns         BoardColumns
	DependencyGraph DependencyGraph
	Calendar        []CalendarEntry // terminally resolved REQs sorted most-recent-first (undated entries last)
	Notes           []QueueNote     // do-work/notes.md lines in append order (nil when the file is absent or empty)

	TestingProfiles []string // do-work/testers.md bullet lines in file order (nil when the file is absent or empty)

	StrayRequestFiles []strayRequestFile // walker-owned REQ paths outside queue/working/archive; never parsed as cards
	Warnings          []string           // data-shape warnings (e.g. duplicate ids, unrecognized statuses, future-dated stamps) — surfaced, never silently dropped
	// FutureTimestampWarningCount is the length of the trailing block of Warnings
	// that detectFutureTimestamps wrote against GeneratedAt. A live cache hit
	// replaces exactly that block when it re-derives the flags against a new instant.
	FutureTimestampWarningCount int
}

func (board *Board) isRetiredId(requestOrUserRequestId string) bool {
	return board.RetiredReadError == "" && board.Retired.HasID(requestOrUserRequestId)
}

// gitCommitDateLookup resolves a commit hash to its committer date. It is an
// injection point: the live path uses lookupGitCommitDate; tests pass a stub so
// completion resolution is deterministic and does not shell out to git.
type gitCommitDateLookup func(repoRoot string, commitHash string) (time.Time, bool)

// LoadBoard is the entry point the rest of the tool builds on. It resolves the
// repo root (walking up from the working directory when repoRootOverride is
// empty), walks the do-work tree, parses every REQ and UR, and assembles the
// board model. `now` anchors the recently-done window; recentWindow sizes it.
func LoadBoard(repoRootOverride string, now time.Time, recentWindow time.Duration) (*Board, error) {
	repoRoot, resolveError := resolveRepoRootOrDefault(repoRootOverride)
	if resolveError != nil {
		return nil, resolveError
	}
	return buildBoard(repoRoot, now, recentWindow, lookupGitCommitDate)
}

// buildBoard is the testable core of LoadBoard with the git lookup injected.
func buildBoard(repoRoot string, now time.Time, recentWindow time.Duration, gitLookup gitCommitDateLookup) (*Board, error) {
	retriedRead := false
retryRead:
	discovered, enumerateError := enumerateDoWorkTree(repoRoot)
	if enumerateError != nil {
		return nil, enumerateError
	}

	board := &Board{
		GeneratedAt:       now,
		RecentWindow:      recentWindow,
		ProjectName:       deriveProjectName(repoRoot),
		RepoRoot:          repoRoot,
		RequestsById:      map[string]*RequestTicket{},
		UserRequestsById:  map[string]*UserRequestTicket{},
		StrayRequestFiles: discovered.StrayRequestFiles,
	}

	var parsedTickets []*RequestTicket
	for _, reference := range discovered.RequestFiles {
		ticket, parseError := parseRequestTicket(reference.AbsolutePath, reference.TreeSection)
		if parseError != nil {
			if errors.Is(parseError, fs.ErrNotExist) && !retriedRead {
				retriedRead = true
				goto retryRead // a listed ticket moved; rebuild the whole board once
			}
			continue // best-effort: skip a corrupt or unreadable REQ file
		}
		parsedTickets = append(parsedTickets, ticket)
	}

	// Keep exactly one ticket per REQ id (with a warning per duplicate) BEFORE
	// building any view, so the columns, calendar, UR groups, and the id-keyed
	// JSON map all render the same copy instead of contradicting each other.
	board.AllRequests, board.Warnings = dedupeTicketsByRequestId(parsedTickets)

	// Flag any REQ file found outside queue/working/archive. Such a file has no
	// card — bucketing only ever sees discovered.RequestFiles — so without this
	// warning a misplaced REQ (e.g. archived to do-work/user-requests/UR-NNN/
	// instead of do-work/archive/) goes silently invisible on the board.
	for _, stray := range board.StrayRequestFiles {
		requestIdLabel := strings.TrimSuffix(filepath.Base(stray.RelativePath), ".md")
		board.Warnings = append(board.Warnings, fmt.Sprintf(
			"%s file at do-work/%s is outside the scanned sections (queue/, working/, archive/) — it has no card and is invisible on the board; move it into do-work/archive/ (if resolved) or do-work/queue/ (if still pending) to surface it",
			requestIdLabel, filepath.ToSlash(stray.RelativePath)))
	}

	for _, ticket := range board.AllRequests {
		// Deliberately still the terminal-RESOLVED set, not the wider terminal one:
		// CompletionTime feeds a "Completed" row in the detail drawer
		// (web/board-detail.js) and the completed instant on a card, and a `failed`
		// REQ did not complete. The calendar dates a failure from completed_at
		// itself — see buildCalendar.
		if isTerminalResolvedStatus(ticket.Status) {
			completionTime, completionSource := resolveCompletionTime(ticket, repoRoot, gitLookup)
			ticket.CompletionTime = completionTime
			ticket.CompletionTimeSource = completionSource
			ticket.CompletionAnomaly, ticket.CompletionAnomalyReason = detectCompletionAnomaly(ticket)
		} else {
			ticket.CompletionTimeSource = CompletionUnresolved
		}
		board.RequestsById[ticket.RequestId] = ticket
	}
	sortRequestTickets(board.AllRequests)

	for _, userRequestPath := range discovered.UserRequestFiles {
		userRequestTicket, parseError := parseUserRequestTicket(userRequestPath)
		if parseError != nil {
			if errors.Is(parseError, fs.ErrNotExist) && !retriedRead {
				retriedRead = true
				goto retryRead
			}
			continue // best-effort: skip a corrupt or unreadable UR file
		}
		if _, exists := board.UserRequestsById[userRequestTicket.UserRequestId]; exists {
			continue // first input.md for a UR wins
		}
		board.UserRequestsById[userRequestTicket.UserRequestId] = userRequestTicket
		board.UserRequests = append(board.UserRequests, userRequestTicket)
	}

	retired, retiredReadError := readRetiredRecords(repoRoot)
	if retiredReadError != nil {
		board.RetiredReadError = retiredReadError.Error()
		board.Warnings = append(board.Warnings, fmt.Sprintf(
			"Cannot read do-work/archive/retired.md. Retired IDs count as missing until the file can be read (%v)", retiredReadError))
	} else {
		board.Retired = retired
	}

	linkRequestsToUserRequests(board)

	sortUserRequestTickets(board.UserRequests)
	for _, userRequestTicket := range board.UserRequests {
		sortRequestIdList(userRequestTicket.RequestIds)
	}

	board.DependencyGraph = buildDependencyGraph(board.AllRequests, board.RequestsById)

	// Dependency state must be annotated BEFORE bucketing: the Pending column is
	// split into ready vs waiting by each ticket's UnmetDependencies.
	board.Warnings = append(board.Warnings, annotateDependencyState(board)...)

	columns, columnWarnings := bucketColumns(board.AllRequests, now, recentWindow)
	board.Columns = columns
	board.Warnings = append(board.Warnings, columnWarnings...)

	// Deliberately AFTER bucketing: the write-set overlap annotation is display
	// only, so nothing that places a card in a column may read it.
	annotateWriteSetOverlap(board.AllRequests)

	board.Warnings = append(board.Warnings, collectTestingWarnings(board.AllRequests)...)
	board.Warnings = append(board.Warnings, collectSchemaFieldWarnings(board.AllRequests)...)
	board.Calendar = buildCalendar(board.AllRequests)
	board.Notes = loadQueueNotes(discovered.NotesFilePath)
	board.TestingProfiles = loadTestingProfiles(discovered.TestersFilePath)

	// Deliberately LAST: the future-stamp warnings are the trailing block of
	// Warnings, so a live cache hit (serve.go) can replace exactly that block
	// when the clock moves without any file changing.
	futureFieldsByRequestId, futureWarnings := detectFutureTimestamps(board.AllRequests, now)
	for _, ticket := range board.AllRequests {
		ticket.FutureTimestampFields = futureFieldsByRequestId[ticket.RequestId]
	}
	board.Warnings = append(board.Warnings, futureWarnings...)
	board.FutureTimestampWarningCount = len(futureWarnings)

	return board, nil
}

// loadQueueNotes reads do-work/notes.md into one QueueNote per note BULLET,
// preserving append order (the user curates the file by hand; `do-work-toolbox note` only
// appends, so file order IS chronological order). It is best-effort: an absent or
// unreadable file yields no notes rather than failing the board build.
//
// Only bullet lines are notes. Real notes.md files in the wild carry a `#`
// heading, a wrapped prose preamble, and HTML-comment blocks recording pruned
// entries — an earlier "every non-blank line is a note" read rendered all of
// that as boilerplate notes. HTML comments are stripped BEFORE the bullet test,
// because a pruned-entries comment block is itself full of bullets that must
// not resurface on the board.
func loadQueueNotes(notesFilePath string) []QueueNote {
	if notesFilePath == "" {
		return nil
	}
	contentBytes, readError := os.ReadFile(notesFilePath)
	if readError != nil {
		return nil
	}

	var notes []QueueNote
	insideHtmlComment := false
	for _, rawLine := range strings.Split(string(contentBytes), "\n") {
		var visibleText string
		visibleText, insideHtmlComment = stripHtmlComments(rawLine, insideHtmlComment)

		trimmedLine := strings.TrimSpace(visibleText)
		if trimmedLine == "" {
			continue
		}
		note, isNote := parseQueueNoteLine(trimmedLine)
		if !isNote {
			continue
		}
		notes = append(notes, note)
	}
	return notes
}

// stripHtmlComments removes every `<!-- ... -->` span from one line, given
// whether the previous line left an unterminated comment open. It returns the
// visible remainder and the comment state for the next line. A comment that
// opens and closes several times on one line is handled by the loop; a comment
// that never closes swallows the rest of the file, which is what the Markdown
// renderer would do too.
func stripHtmlComments(rawLine string, insideHtmlComment bool) (string, bool) {
	const commentOpenMarker = "<!--"
	const commentCloseMarker = "-->"

	var visibleBuilder strings.Builder
	remainingText := rawLine
	for remainingText != "" {
		if insideHtmlComment {
			closeIndex := strings.Index(remainingText, commentCloseMarker)
			if closeIndex < 0 {
				return visibleBuilder.String(), true // comment continues past this line
			}
			remainingText = remainingText[closeIndex+len(commentCloseMarker):]
			insideHtmlComment = false
			continue
		}
		openIndex := strings.Index(remainingText, commentOpenMarker)
		if openIndex < 0 {
			visibleBuilder.WriteString(remainingText)
			break
		}
		visibleBuilder.WriteString(remainingText[:openIndex])
		remainingText = remainingText[openIndex+len(commentOpenMarker):]
		insideHtmlComment = true
	}
	return visibleBuilder.String(), insideHtmlComment
}

// parseQueueNoteLine splits one notes.md line into its optional date prefix and
// its text, reporting whether the line is a note at all. The canonical shape
// written by `do-work-toolbox note` is `- [YYYY-MM-DD] text`; the bullet is what marks a
// line as a note, so a heading, a preamble sentence, a horizontal rule, or a
// frontmatter fence is skipped rather than rendered. The DATE is still optional —
// a hand-typed bullet whose date prefix drifted keeps its text.
func parseQueueNoteLine(trimmedLine string) (QueueNote, bool) {
	noteText := ""
	foundBullet := false
	for _, bulletPrefix := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(trimmedLine, bulletPrefix) {
			noteText = strings.TrimSpace(strings.TrimPrefix(trimmedLine, bulletPrefix))
			foundBullet = true
			break
		}
	}
	if !foundBullet || noteText == "" {
		return QueueNote{}, false
	}

	noteDate := ""
	if strings.HasPrefix(noteText, "[") {
		closingBracketIndex := strings.Index(noteText, "]")
		if closingBracketIndex > 1 {
			candidateDate := noteText[1:closingBracketIndex]
			if isBareDateText(candidateDate) {
				noteDate = candidateDate
				noteText = strings.TrimSpace(noteText[closingBracketIndex+1:])
			}
		}
	}
	return QueueNote{NoteDate: noteDate, NoteText: noteText}, true
}

// isBareDateText reports whether text is exactly a `YYYY-MM-DD` calendar date.
// The length check is what keeps parseTimestamp's other accepted layouts (and a
// Markdown task-list marker like `[ ]` or `[x]`) from being mistaken for a note date.
func isBareDateText(text string) bool {
	if len(text) != len("2006-01-02") {
		return false
	}
	_, parsedOk := parseTimestamp(text)
	return parsedOk
}

// treeSectionPrecedence orders tree sections for duplicate-id resolution: the
// active copy (queue, then working) wins over the archive copy — it is the copy
// the work pipeline would act on, and it is the copy cleanup marks
// `blocked-archive-collision`, which lands the collision in the visible
// Needs-input/Blocked column.
func treeSectionPrecedence(treeSection string) int {
	switch treeSection {
	case "queue":
		return 0
	case "working":
		return 1
	case "archive":
		return 2
	default:
		return 3
	}
}

// dedupeTicketsByRequestId keeps one ticket per REQ id (queue > working >
// archive precedence) and reports every duplicate as a warning naming both
// file paths. Without this, an id present in two tree sections rendered in two
// views while the id-keyed JSON map could only carry one copy's content.
func dedupeTicketsByRequestId(parsedTickets []*RequestTicket) ([]*RequestTicket, []string) {
	winnersByRequestId := map[string]*RequestTicket{}
	var orderedWinners []*RequestTicket
	var duplicateWarnings []string

	for _, ticket := range parsedTickets {
		existing, exists := winnersByRequestId[ticket.RequestId]
		if !exists {
			winnersByRequestId[ticket.RequestId] = ticket
			orderedWinners = append(orderedWinners, ticket)
			continue
		}
		keptTicket, ignoredTicket := existing, ticket
		if treeSectionPrecedence(ticket.TreeSection) < treeSectionPrecedence(existing.TreeSection) {
			keptTicket, ignoredTicket = ticket, existing
		}
		if keptTicket != existing {
			winnersByRequestId[ticket.RequestId] = keptTicket
			for winnerIndex, winner := range orderedWinners {
				if winner == existing {
					orderedWinners[winnerIndex] = keptTicket
					break
				}
			}
		}
		duplicateWarnings = append(duplicateWarnings, fmt.Sprintf(
			"duplicate REQ id %s: showing the %s copy (%s); ignoring the %s copy (%s)",
			ticket.RequestId, keptTicket.TreeSection, keptTicket.FilePath,
			ignoredTicket.TreeSection, ignoredTicket.FilePath))
	}
	return orderedWinners, duplicateWarnings
}

// parseRequestTicket reads and parses a single REQ-*.md file into a ticket.
// Completion-time resolution is left to the caller (it needs the repo root and
// the git lookup).
func parseRequestTicket(filePath string, treeSection string) (*RequestTicket, error) {
	contentBytes, readError := readTicketFile(filePath)
	if readError != nil {
		return nil, readError
	}

	rawFileText := string(contentBytes)
	yamlText, bodyText, bodyStartOffset, hasFrontmatter := splitFrontmatter(rawFileText)
	// Sliced at the splitter-reported body offset, not reconstructed from
	// yamlText — see RequestTicket.FrontmatterMarkdown on why the original
	// bytes matter, and splitFrontmatter on why length subtraction miscounts
	// on CRLF files.
	frontmatterMarkdown := ""
	if hasFrontmatter {
		frontmatterMarkdown = rawFileText[:bodyStartOffset]
	}
	fields := map[string]any{}
	if hasFrontmatter {
		parsedFields, parseError := parseFrontmatterFields(yamlText)
		if parseError == nil {
			fields = parsedFields
		}
	}

	requestId := coerceScalarToString(fields["id"])
	if requestId == "" {
		requestId = deriveRequestIdFromFilename(filePath)
	}
	originalStatus := coerceScalarToString(fields["status"])
	commitHashValue, commitHashField := resolveCommitHash(fields)
	originalTestingStatus := coerceScalarToString(fields["testing_status"])
	normalizedTestingStatus := normalizeTestingStatus(originalTestingStatus)
	testingStatusUnrecognized := false
	if originalTestingStatus != "" && !isKnownTestingStatus(normalizedTestingStatus) {
		// Outside the canonical vocabulary: render as not-yet-tested with an
		// invalid flag (collectTestingWarnings raises the matching data warning).
		normalizedTestingStatus = ""
		testingStatusUnrecognized = true
	}
	// domain was read verbatim until REQ-111, so `domain: back-end` reached the
	// card unchanged. Normalize only a PRESENT value: resolveSchemaField maps an
	// absent field to the contract's default, which is correct for a reader that
	// must pick a crew file (work.md Step 6) and wrong here — board-cards.js and
	// board-filters.js gate on `if (request.domain)`, so
	// defaulting absence to "general" would give every domain-less card a badge
	// and a filter entry it never had. An absent field is not a contract
	// violation either, so it is never flagged.
	//
	// The recognized flag is KEPT (REQ-117). REQ-111 discarded it, reasoning that
	// the board had no warning channel for domain — which was wrong: board.Warnings
	// is that channel, and the sibling field testing_status has used it since it
	// shipped. Discarding the flag made a typo'd domain *less* visible than it was
	// before REQ-111, when the wrong value at least reached the card verbatim.
	originalDomain := coerceScalarToString(fields["domain"])
	normalizedDomain := ""
	domainUnrecognized := false
	if strings.TrimSpace(originalDomain) != "" {
		var domainRecognized bool
		normalizedDomain, domainRecognized = resolveSchemaField("domain", originalDomain)
		domainUnrecognized = !domainRecognized
	}
	// route was left reading verbatim by REQ-111, which wired only `domain` — so a
	// lowercase letter reached the badge and the drawer row in a field the contract
	// spells uppercase. Same present-value-only guard as domain: board-cards.js
	// and board-detail.js both gate on `if (request.route)`.
	//
	// normalizeSchemaField, NOT resolveSchemaField: route's documented default is
	// the empty string ("treat as needing re-triage"), so resolving would turn an
	// unrecognized letter into absence and destroy the evidence re-triage reads.
	// Case-folding without substituting is exactly what this function does.
	originalRoute := coerceScalarToString(fields["route"])
	normalizedRoute := ""
	routeUnrecognized := false
	if strings.TrimSpace(originalRoute) != "" {
		normalizedRoute = normalizeSchemaField("route", originalRoute)
		routeUnrecognized = !isKnownSchemaFieldValue("route", normalizedRoute)
	}
	// effort_estimate follows the domain pattern: present-value-only guard, so
	// absence stays "" and board-cards.js's gates don't chip a card that never carried
	// the field (absent reads as `effort-substantive` semantically, and
	// `effort-substantive` renders no chip anyway). resolveSchemaField substitutes
	// the contract default for an unrecognized PRESENT value; the flag raises the
	// data warning — the value resolves, the footprint is not optional.
	originalEffortEstimate := coerceScalarToString(fields["effort_estimate"])
	normalizedEffortEstimate := ""
	effortEstimateUnrecognized := false
	if strings.TrimSpace(originalEffortEstimate) != "" {
		var effortEstimateRecognized bool
		normalizedEffortEstimate, effortEstimateRecognized = resolveSchemaField("effort_estimate", originalEffortEstimate)
		effortEstimateUnrecognized = !effortEstimateRecognized
	}
	// The nested informational forecast, beside the effort bit it is deliberately
	// NOT part of: effort_estimate is a two-value triage bit, this is the
	// estimation system. Presence and value ship as a pair — see
	// RequestTicket.EstimateP50ActiveMinutes on why absence cannot be a zero.
	estimateP50ActiveMinutes, hasEstimateP50ActiveMinutes := coerceNestedScalarToFloat(fields["estimate"], "p50_active_minutes")
	// impact carries the identical present-value-only shape. The absence branch
	// is the load-bearing half: a REQ that never declared the field must leave ""
	// here so the chip never fires on it, even though the contract default is
	// impact-user-visible for every reader that asks what an absent field means.
	originalImpact := coerceScalarToString(fields["impact"])
	normalizedImpact := ""
	impactUnrecognized := false
	if strings.TrimSpace(originalImpact) != "" {
		var impactRecognized bool
		normalizedImpact, impactRecognized = resolveSchemaField("impact", originalImpact)
		impactUnrecognized = !impactRecognized
	}
	originalPriority := coerceScalarToString(fields["priority"])
	normalizedPriority, priorityRecognized := resolveSchemaField("priority", originalPriority)
	priorityUnrecognized := strings.TrimSpace(originalPriority) != "" && !priorityRecognized
	// Failure details are display-only. `error` has no vocabulary and therefore
	// stays verbatim. `error_type` follows the present-value-only schema rule:
	// resolve a declared value (including the default for an invalid value), but
	// never fabricate `code` when the field was absent.
	originalErrorType := coerceScalarToString(fields["error_type"])
	normalizedErrorType := ""
	errorTypeUnrecognized := false
	if strings.TrimSpace(originalErrorType) != "" {
		var errorTypeRecognized bool
		normalizedErrorType, errorTypeRecognized = resolveSchemaField("error_type", originalErrorType)
		errorTypeUnrecognized = !errorTypeRecognized
	}

	ticket := &RequestTicket{
		RequestId:                  requestId,
		Title:                      coerceScalarToString(fields["title"]),
		Status:                     normalizeStatus(originalStatus),
		OriginalStatus:             originalStatus,
		Error:                      coerceScalarToString(fields["error"]),
		ErrorType:                  normalizedErrorType,
		OriginalErrorType:          originalErrorType,
		ErrorTypeUnrecognized:      errorTypeUnrecognized,
		CreatedAt:                  coerceScalarToString(fields["created_at"]),
		ClaimedAt:                  coerceScalarToString(fields["claimed_at"]),
		CompletedAt:                coerceScalarToString(fields["completed_at"]),
		PlanningAt:                 coerceScalarToString(fields["planning_at"]),
		DispatchAt:                 coerceScalarToString(fields["dispatch_at"]),
		BuilderHandbackAt:          coerceScalarToString(fields["builder_handback_at"]),
		IntegrationAt:              coerceScalarToString(fields["integration_at"]),
		ReviewAt:                   coerceScalarToString(fields["review_at"]),
		RemediationAt:              coerceScalarToString(fields["remediation_at"]),
		ReReviewAt:                 coerceScalarToString(fields["re_review_at"]),
		ReleaseAt:                  coerceScalarToString(fields["release_at"]),
		StatusChangedAt:            coerceScalarToString(fields["status_changed_at"]),
		CommitHash:                 commitHashValue,
		CommitHashField:            commitHashField,
		UserRequestId:              coerceScalarToString(fields["user_request"]),
		ReviewGenerated:            coerceScalarToString(fields["review_generated"]) == "true",
		Sweep:                      coerceScalarToString(fields["sweep"]) == "true",
		Domain:                     normalizedDomain,
		OriginalDomain:             originalDomain,
		DomainUnrecognized:         domainUnrecognized,
		TestingStatus:              normalizedTestingStatus,
		OriginalTestingStatus:      originalTestingStatus,
		TestingStatusUnrecognized:  testingStatusUnrecognized,
		TestedBy:                   coerceScalarToString(fields["tested_by"]),
		TestingUpdatedAt:           coerceScalarToString(fields["testing_updated_at"]),
		TestingFeedback:            coerceScalarToString(fields["testing_feedback"]),
		DependsOn:                  resolveDependsOn(fields),
		BlockedBy:                  coerceToStringList(fields["blocked_by"]),
		BlockedAt:                  coerceScalarToString(fields["blocked_at"]),
		BlockedCheck:               coerceScalarToString(fields["blocked_check"]),
		Related:                    coerceToStringList(fields["related"]),
		WriteSet:                   coerceToStringList(fields["write_set"]),
		AssignedTo:                 coerceScalarToString(fields["assigned_to"]),
		Route:                      normalizedRoute,
		OriginalRoute:              originalRoute,
		RouteUnrecognized:          routeUnrecognized,
		Impact:                     normalizedImpact,
		OriginalImpact:             originalImpact,
		ImpactUnrecognized:         impactUnrecognized,
		Priority:                   normalizedPriority,
		OriginalPriority:           originalPriority,
		PriorityUnrecognized:       priorityUnrecognized,
		EffortEstimate:             normalizedEffortEstimate,
		OriginalEffortEstimate:     originalEffortEstimate,
		EffortEstimateUnrecognized: effortEstimateUnrecognized,

		HasEstimateP50ActiveMinutes: hasEstimateP50ActiveMinutes,
		EstimateP50ActiveMinutes:    estimateP50ActiveMinutes,
		Batch:                       coerceScalarToString(fields["batch"]),
		FrontmatterMarkdown:         frontmatterMarkdown,
		BodyMarkdown:                bodyText,
		FilePath:                    filePath,
		TreeSection:                 treeSection,
	}
	if ticket.Sweep {
		ticket.SweepInstancesOpen, ticket.SweepInstancesDone = countSweepInstances(bodyText)
	}
	if fileInfo, statError := os.Stat(filePath); statError == nil {
		ticket.FileModifiedAt = fileInfo.ModTime()
	}
	return ticket, nil
}

// countSweepInstances counts unticked and ticked checklist lines inside the
// body's "## Instances" section, stopping at the next "## " heading. Only the
// first such section is read; a sweep without one counts zero/zero. The counts
// are display-only (card chip + drawer row) — the work pipeline reads the
// checklist itself, never these numbers.
func countSweepInstances(bodyMarkdown string) (openCount int, doneCount int) {
	insideInstances := false
	for _, rawLine := range strings.Split(bodyMarkdown, "\n") {
		trimmedLine := strings.TrimSpace(rawLine)
		if strings.HasPrefix(trimmedLine, "## ") {
			if insideInstances {
				break
			}
			insideInstances = strings.EqualFold(trimmedLine, "## Instances")
			continue
		}
		if !insideInstances {
			continue
		}
		switch {
		case strings.HasPrefix(trimmedLine, "- [ ]"):
			openCount++
		case strings.HasPrefix(trimmedLine, "- [x]"), strings.HasPrefix(trimmedLine, "- [X]"):
			doneCount++
		}
	}
	return openCount, doneCount
}

// parseUserRequestTicket reads and parses a single UR input.md into a ticket.
func parseUserRequestTicket(filePath string) (*UserRequestTicket, error) {
	contentBytes, readError := readTicketFile(filePath)
	if readError != nil {
		return nil, readError
	}

	rawFileText := string(contentBytes)
	yamlText, bodyText, bodyStartOffset, hasFrontmatter := splitFrontmatter(rawFileText)
	// Same offset slicing as parseRequestTicket — the UR drawer copies its
	// file the same way, so it needs the same original bytes.
	frontmatterMarkdown := ""
	if hasFrontmatter {
		frontmatterMarkdown = rawFileText[:bodyStartOffset]
	}
	fields := map[string]any{}
	if hasFrontmatter {
		parsedFields, parseError := parseFrontmatterFields(yamlText)
		if parseError == nil {
			fields = parsedFields
		}
	}

	userRequestId := coerceScalarToString(fields["id"])
	if userRequestId == "" {
		userRequestId = deriveUserRequestIdFromPath(filePath)
	}

	return &UserRequestTicket{
		UserRequestId:       userRequestId,
		Title:               coerceScalarToString(fields["title"]),
		CreatedAt:           coerceScalarToString(fields["created_at"]),
		FrontmatterMarkdown: frontmatterMarkdown,
		BodyMarkdown:        bodyText,
		FilePath:            filePath,
		InputFilePresent:    true,
	}, nil
}

// linkRequestsToUserRequests groups every REQ under the UR it points at,
// synthesizing a minimal UR node (InputFilePresent=false) when a REQ references
// a UR whose input.md was not found.
func linkRequestsToUserRequests(board *Board) {
	for _, ticket := range board.AllRequests {
		if ticket.UserRequestId == "" {
			continue
		}
		userRequestTicket := board.UserRequestsById[ticket.UserRequestId]
		if userRequestTicket == nil {
			userRequestTicket = &UserRequestTicket{
				UserRequestId:    ticket.UserRequestId,
				InputFilePresent: false,
			}
			board.UserRequestsById[ticket.UserRequestId] = userRequestTicket
			board.UserRequests = append(board.UserRequests, userRequestTicket)
		}
		userRequestTicket.RequestIds = append(userRequestTicket.RequestIds, ticket.RequestId)
	}
}

// normalizeStatus collapses the legacy completion synonyms to "completed" and
// the won't-do synonyms to "cancelled" (both alias maps mirror the Schema Read
// Contract in actions/work-reference.md), lower-casing/trimming the rest.
// "completed-with-issues" is intentionally left as is — it is the other exact
// terminal-success state isCompletedStatus accepts.
func normalizeStatus(rawStatus string) string {
	normalized := strings.ToLower(strings.TrimSpace(rawStatus))
	switch normalized {
	case "complete", "done", "finished", "closed":
		return "completed"
	case "canceled", "abandoned", "wont-do", "wontfix":
		return "cancelled"
	default:
		return normalized
	}
}

// isCompletedStatus reports whether a normalized status is a terminal-success
// state — exactly "completed" or "completed-with-issues", the Terminal-success
// status set from actions/work-reference.md's Schema Read Contract. The exact
// match is deliberate: a prefix match would let a typo like
// "completed-wth-issues" bypass bucketColumns' unrecognized-status warning and
// silently enter the calendar / Recently done column.
func isCompletedStatus(normalizedStatus string) bool {
	return normalizedStatus == "completed" || normalizedStatus == "completed-with-issues"
}

// isDependencySourceReadyStatus reports whether a dependency has landed source
// its dependents may build against: terminal success, or a claimed request
// holding the implementation commit it recorded before a heavy-lane hold. It is
// the board's half of the Dependency-source-ready status set in
// actions/work-reference.md, kept in lock-step with DependencySourceReady in
// the core CLI's schemanormalization package. Scheduling authority only — the
// held request stays claimed, and completed-work readers keep using
// isCompletedStatus. A withdrawn commit leaves the `commit:` key with no
// value, so the re-claimed request loses source readiness again until
// remediation records a new one.
func isDependencySourceReadyStatus(normalizedStatus, commitHash string) bool {
	return isCompletedStatus(normalizedStatus) || (normalizedStatus == "claimed" && strings.TrimSpace(commitHash) != "")
}

// isCancelledStatus reports whether a normalized status is the terminal
// won't-do state written by the abandon action (do-work abandon). Cancelled is
// terminal but NOT successful — it shares the Recently-done column and the
// calendar with completed work, while success-only readers keep excluding it
// via isCompletedStatus.
func isCancelledStatus(normalizedStatus string) bool {
	return normalizedStatus == "cancelled"
}

// isTerminalResolvedStatus reports whether a normalized status is terminally
// resolved — the Terminal-resolved status set from actions/work-reference.md's
// Schema Read Contract: the terminal-success pair plus "cancelled". This set
// gates completion-time resolution, Recently-done bucketing, and the calendar.
func isTerminalResolvedStatus(normalizedStatus string) bool {
	return isCompletedStatus(normalizedStatus) || isCancelledStatus(normalizedStatus)
}

// isStoppedStatus reports whether a REQ's work has ENDED, for any reason.
//
// Wider than isTerminalResolvedStatus by exactly one status: `failed`. A failure
// stopped, but it did not COMPLETE — which is why buildBoard deliberately leaves
// its CompletionTime unresolved and buildCalendar dates it from completed_at
// itself.
//
// The two predicates answer two different questions and conflating them cost the
// Timeline a regression: "does this REQ have a completion instant to show" is
// isTerminalResolvedStatus, and "is this REQ still running" is this one. Reading
// the first for the second made every failed REQ draw an open bar to the now-line
// even though its completed_at was sitting right there.
//
// The blocked and needs-input statuses are deliberately NOT here. They are
// unfinished work still in the queue, and their spans are genuinely open.
func isStoppedStatus(normalizedStatus string) bool {
	return isTerminalResolvedStatus(normalizedStatus) || normalizedStatus == "failed"
}

// isNeedsInputOrBlockedStatus reports whether a normalized status belongs in the
// Needs-input / Blocked column: the statuses where a person has to do something
// before the work loop can continue.
func isNeedsInputOrBlockedStatus(normalizedStatus string) bool {
	switch normalizedStatus {
	case "pending-answers",
		"blocked",
		"blocked-archive-collision",
		"blocked-dependency-cycle",
		"failed":
		return true
	default:
		return false
	}
}

// schemaFieldContract is one row of the Schema Read Contract in
// actions/work-reference.md: the canonical enum, the alias map that feeds it,
// the documented default when a value survives normalization unrecognized, and
// whether the canonical form is upper-case (only `route` is).
//
// A table rather than seven near-identical functions for two reasons. The rows
// are structurally identical — alias map, enum, default — so seven copies would
// be seven places for the contract to drift out of sync with its own home. And
// the field name arrives as runtime data at the consumer this REQ's sibling adds
// (a CLI flag naming the field), which a hardcoded function per field cannot
// serve without a switch that re-derives this table anyway.
// The two schema vocabularies the board reads for a REQ's worth and its size.
// Every value is prefixed, so one plain-text search finds every use of a token
// and never the other axis — actions/work-reference.md's Request File Schema is
// the source of truth for both. These are named rather than inlined because
// timeline.go buckets its forward projection on the effort values, and a bare
// literal there is a rename that compiles and is silently wrong.
const (
	effortMechanical  = "effort-mechanical"
	effortSubstantive = "effort-substantive"

	impactCritical    = "impact-critical"
	impactUserVisible = "impact-user-visible"
	impactRuleChange  = "impact-rule-change"
	impactNegligible  = "impact-negligible"

	requestPriorityNow   = "now"
	requestPriorityNext  = "next"
	requestPriorityLater = "later"
)

type schemaFieldContract struct {
	canonicalValues []string
	aliases         map[string]string
	defaultValue    string
	upperCase       bool
}

// schemaReadContractFields holds the enum/boolean fields that had no
// normalizer before REQ-111 (plus later schema additions such as
// effort_estimate). `status` and `testing_status` are deliberately
// absent: they already own normalizeStatus / normalizeTestingStatus, and
// forking their alias maps in here would create the second definition this
// table exists to prevent. normalizeSchemaField dispatches those two to their
// existing functions.
//
// Every row mirrors actions/work-reference.md's Schema Read Contract table,
// which is the source of truth — when the two disagree, the contract wins and
// this table is the stale copy. Keep them changing in the same commit.
var schemaReadContractFields = map[string]schemaFieldContract{
	"domain": {
		canonicalValues: []string{"frontend", "backend", "ui-design", "general", "security", "testing", "cms"},
		aliases: map[string]string{
			"back-end": "backend", "back_end": "backend",
			"front-end": "frontend", "front_end": "frontend",
			"ui_design":          "ui-design",
			"sec":                "security",
			"test":               "testing",
			"content-management": "cms", "content_management": "cms",
		},
		defaultValue: "general",
	},
	"route": {
		canonicalValues: []string{"A", "B", "C"},
		aliases:         map[string]string{},
		// No default value: the contract says an unrecognized route means the
		// REQ needs re-triage, which is not a value this function can invent.
		defaultValue: "",
		upperCase:    true,
	},
	"caveman": {
		canonicalValues: []string{"false", "true", "lite", "full", "ultra"},
		aliases: map[string]string{
			"yes": "true", "on": "true",
			"light": "lite",
		},
		defaultValue: "false",
	},
	"maintenance": {
		canonicalValues: []string{"true", "false"},
		aliases: map[string]string{
			"yes": "true", "on": "true", "t": "true",
			"no": "false", "off": "false", "f": "false",
		},
		defaultValue: "false",
	},
	"tdd": {
		canonicalValues: []string{"true", "false"},
		aliases: map[string]string{
			"test_first": "true", "yes": "true", "on": "true", "t": "true",
			"no": "false", "off": "false", "f": "false",
		},
		defaultValue: "false",
	},
	"error_type": {
		canonicalValues: []string{"intent", "spec", "code", "environment"},
		// The contract identifies no common typo aliases for this field.
		aliases:      map[string]string{},
		defaultValue: "code",
	},
	"kb_status": {
		canonicalValues: []string{"promoted", "pending", "declined", "skipped"},
		aliases: map[string]string{
			"skip":     "skipped",
			"rejected": "declined",
		},
		defaultValue: "pending",
	},
	"impact": {
		// Whether anyone would ever notice the work — the axis effort_estimate
		// was never able to answer. New prefix-unique vocabulary, so no aliases.
		// The default is deliberately impact-user-visible and never
		// impact-negligible: absence must not be mistakable for the user's stop
		// signal, or a filter built on this field would skip every REQ written
		// before it existed.
		canonicalValues: []string{impactCritical, impactUserVisible, impactRuleChange, impactNegligible},
		aliases:         map[string]string{},
		defaultValue:    impactUserVisible,
	},
	"priority": {
		canonicalValues: []string{requestPriorityNow, requestPriorityNext, requestPriorityLater},
		aliases:         map[string]string{},
		defaultValue:    requestPriorityNext,
	},
	"effort_estimate": {
		// Deliberately a closed two-value enum — a triage bit about SIZE, not an
		// estimation system, and never derived from the impact verdict. Do not
		// grow it toward t-shirt sizes. `trivial`/`normal` are the pre-rename
		// spellings, kept as read-only aliases so the forty-odd archived REQs
		// carrying them stay valid unchanged; nothing writes them back.
		canonicalValues: []string{effortMechanical, effortSubstantive},
		aliases: map[string]string{
			"trivial": effortMechanical,
			"normal":  effortSubstantive,
		},
		defaultValue: effortSubstantive,
	},
	// status and testing_status carry a canonical VOCABULARY here but no alias
	// map: their aliases live in normalizeStatus / normalizeTestingStatus, which
	// normalizeSchemaField dispatches to, and duplicating them here would create
	// the second definition this table exists to prevent. The rows exist so
	// isKnownSchemaFieldValue and schemaFieldWarningText can answer for these two
	// fields — without them, a typo'd status had no canonical set to fail against
	// and produced no warning at all (the hole Codex's review of PR #130 found).
	//
	// Neither has a default: the contract declines to define one for `status`
	// ("skip the REQ with the warning text — never claim or archive an
	// unrecognized status silently"), and an off-vocabulary testing_status renders
	// as not-tested rather than as some substitute value. An empty defaultValue
	// means "no documented default", and callers print what was found instead of
	// fabricating one.
	"status": {
		canonicalValues: []string{
			"pending", "claimed", "completed", "completed-with-issues", "failed",
			"cancelled", "pending-answers", "blocked", "blocked-archive-collision",
			"blocked-dependency-cycle",
		},
		aliases:      map[string]string{},
		defaultValue: "",
	},
	"testing_status": {
		canonicalValues: []string{testingStatusInTesting, testingStatusTested, testingStatusReturned},
		aliases:         map[string]string{},
		defaultValue:    "",
	},
}

// normalizeSchemaField applies fieldName's alias map to rawValue and returns the
// canonical value. Like normalizeStatus, it does NOT substitute the default for
// an unrecognized value — it returns the case-folded, trimmed input so the
// caller can tell "recognized" from "not" and emit the contract's warning.
// resolveSchemaField is the composition most callers want.
//
// An unknown fieldName returns the trimmed input unchanged: this is a reader of
// a permissive frontmatter map, and refusing to handle a field nobody has
// contracted yet is not this function's call to make.
func normalizeSchemaField(fieldName string, rawValue string) string {
	switch fieldName {
	case "status":
		return normalizeStatus(rawValue)
	case "testing_status":
		return normalizeTestingStatus(rawValue)
	}
	fieldContract, hasContract := schemaReadContractFields[fieldName]
	if !hasContract {
		return strings.TrimSpace(rawValue)
	}
	normalized := strings.TrimSpace(rawValue)
	if fieldContract.upperCase {
		normalized = strings.ToUpper(normalized)
	} else {
		normalized = strings.ToLower(normalized)
	}
	if canonical, isAlias := fieldContract.aliases[normalized]; isAlias {
		return canonical
	}
	return normalized
}

// hasSchemaFieldContract reports whether the Schema Read Contract governs
// fieldName at all. It is the predicate callers need BEFORE asking
// isKnownSchemaFieldValue, which answers false both for a genuinely bad value and
// for a field that has no canonical vocabulary — two different facts that a single
// false cannot distinguish. The contract states the second case explicitly:
// fields with no canonical vocabulary (`prime_files`, `write_set`, `assigned_to`,
// any path list, and every field with no row here) are OUTSIDE the contract and
// read verbatim — no alias map, no case folding, and no warning.
//
// A lookup, never a hand-listed set of exempt names: the exempt set is "whatever
// has no row", so enumerating it would go stale the moment the contract grows one.
func hasSchemaFieldContract(fieldName string) bool {
	_, hasContract := schemaReadContractFields[fieldName]
	return hasContract
}

// isKnownSchemaFieldValue reports whether an already-normalized value is in
// fieldName's canonical enum. The empty string is never a member — absence is
// handled by resolveSchemaField, which treats a missing field as the default
// rather than as a violation.
func isKnownSchemaFieldValue(fieldName string, normalizedValue string) bool {
	fieldContract, hasContract := schemaReadContractFields[fieldName]
	if !hasContract {
		return false
	}
	for _, canonicalValue := range fieldContract.canonicalValues {
		if normalizedValue == canonicalValue {
			return true
		}
	}
	return false
}

// resolveSchemaField is the normalize-and-warn contract as one call: it returns
// the value a reader should use and whether the input was recognized. On an
// unrecognized value it returns the field's documented default with
// recognized=false, which is the caller's cue to emit
//
//	⚠ {field}: '{value}' not recognized — expected one of [{enum}]. Treating as '{default}'.
//
// An ABSENT field (empty rawValue) resolves to the default with
// recognized=true. That distinction is load-bearing: every one of these seven
// fields is optional, so treating absence as a violation would emit a warning
// for nearly every REQ in a real queue and train readers to ignore the channel
// the contract added it for.
func resolveSchemaField(fieldName string, rawValue string) (string, bool) {
	fieldContract, hasContract := schemaReadContractFields[fieldName]
	if !hasContract {
		return strings.TrimSpace(rawValue), false
	}
	if strings.TrimSpace(rawValue) == "" {
		return fieldContract.defaultValue, true
	}
	normalized := normalizeSchemaField(fieldName, rawValue)
	if isKnownSchemaFieldValue(fieldName, normalized) {
		return normalized, true
	}
	return fieldContract.defaultValue, false
}

// collectSchemaFieldWarnings emits one warning per ticket per contract field whose
// value is present but outside the canonical enum — the never-silently-drop leg of
// the contract, and the same shape collectTestingWarnings (testing.go) holds for
// testing_status. The wording always comes from schemaFieldWarningText so the
// contract's exact phrasing lives in one place; that is also why this is one
// collector over all fields rather than one function per field, which is how the
// second hand-typed copy of a warning gets introduced.
//
// Adding a field here means adding its unrecognized flag and Original* value at
// the read site; the two halves are useless apart.
func collectSchemaFieldWarnings(tickets []*RequestTicket) []string {
	var schemaFieldWarnings []string
	for _, ticket := range tickets {
		for _, unrecognizedField := range []struct {
			fieldName      string
			isUnrecognized bool
			originalValue  string
		}{
			{"domain", ticket.DomainUnrecognized, ticket.OriginalDomain},
			{"route", ticket.RouteUnrecognized, ticket.OriginalRoute},
			{"impact", ticket.ImpactUnrecognized, ticket.OriginalImpact},
			{"priority", ticket.PriorityUnrecognized, ticket.OriginalPriority},
			{"effort_estimate", ticket.EffortEstimateUnrecognized, ticket.OriginalEffortEstimate},
			{"error_type", ticket.ErrorTypeUnrecognized, ticket.OriginalErrorType},
		} {
			if unrecognizedField.isUnrecognized {
				schemaFieldWarnings = append(schemaFieldWarnings, fmt.Sprintf("%s %s",
					ticket.RequestId,
					schemaFieldWarningText(unrecognizedField.fieldName, unrecognizedField.originalValue)))
			}
		}
	}
	return schemaFieldWarnings
}

// schemaFieldWarningText renders the Schema Read Contract's own warning line for
// an unrecognized value. One formatter rather than one per caller: the contract
// specifies the exact wording, and a second hand-typed copy is how a warning
// stops being greppable.
func schemaFieldWarningText(fieldName string, rawValue string) string {
	fieldContract, hasContract := schemaReadContractFields[fieldName]
	if !hasContract {
		// Unreachable from this package's callers, which gate on
		// hasSchemaFieldContract — kept as a guard so a future caller that forgets
		// the gate gets a true statement instead of "expected one of []". The old
		// wording called the VALUE "not recognized", which contradicted the
		// contract's own classification of such a field: nothing is wrong with the
		// value, the contract simply does not govern the field (REQ-118).
		return fmt.Sprintf("⚠ %s is outside the Schema Read Contract — no canonical vocabulary, so '%s' is read verbatim and normalization does not apply.",
			fieldName, strings.TrimSpace(rawValue))
	}
	if fieldContract.defaultValue == "" {
		// `status`, `testing_status` and `route` have no documented default, so
		// "Treating as ''" would be both ugly and false — nothing is substituted.
		return fmt.Sprintf("⚠ %s: '%s' not recognized — expected one of [%s]. No default is defined; reporting it unchanged.",
			fieldName,
			strings.TrimSpace(rawValue),
			strings.Join(fieldContract.canonicalValues, ", "))
	}
	return fmt.Sprintf("⚠ %s: '%s' not recognized — expected one of [%s]. Treating as '%s'.",
		fieldName,
		strings.TrimSpace(rawValue),
		strings.Join(fieldContract.canonicalValues, ", "),
		fieldContract.defaultValue)
}

// resolveCommitHash returns the first non-empty commit hash among the canonical
// field and its accepted variants, in priority order, plus the frontmatter key
// it came from (so an anomaly report can name the exact broken field).
func resolveCommitHash(fields map[string]any) (string, string) {
	for _, key := range []string{"commit", "commit_hash", "green_commit", "commit_green", "impl_commit"} {
		if value := coerceScalarToString(fields[key]); value != "" {
			return value, key
		}
	}
	return "", ""
}

// resolveDependsOn returns the canonical dependency list: depends_on when
// present, otherwise the legacy dependencies field.
func resolveDependsOn(fields map[string]any) []string {
	dependsOn := coerceToStringList(fields["depends_on"])
	if len(dependsOn) == 0 {
		dependsOn = coerceToStringList(fields["dependencies"])
	}
	return dependsOn
}

// resolveCompletionTime applies the completion fallback chain: frontmatter
// completed_at → the commit hash's git committer date → unresolved. The git
// step is best-effort (a nil or failing lookup leaves the completion undated).
// File mtime is deliberately NOT a fallback — a fresh clone, branch checkout,
// or tarball extraction resets every mtime to "now", which stamped months-old
// REQs as completed today; undated completions land in the calendar's
// "undated" bucket instead.
func resolveCompletionTime(ticket *RequestTicket, repoRoot string, gitLookup gitCommitDateLookup) (time.Time, CompletionTimeSource) {
	if ticket.CompletedAt != "" {
		if parsed, ok := parseTimestamp(ticket.CompletedAt); ok {
			return parsed, CompletionFromFrontmatter
		}
	}
	if ticket.CommitHash != "" && gitLookup != nil {
		if committedAt, ok := gitLookup(repoRoot, ticket.CommitHash); ok {
			return committedAt, CompletionFromGitLog
		}
	}
	return time.Time{}, CompletionUnresolved
}

// detectCompletionAnomaly inspects a terminal-resolved ticket AFTER its
// completion instant was resolved and reports whether its completion
// bookkeeping is broken, with a reason naming the broken field(s):
//
//   - a completed_at value that exists but fails parseTimestamp — flagged even
//     when a commit hash rescued the date, because the field is still wrong on
//     disk;
//   - a commit-hash field that was consulted (completed_at absent or
//     unparseable) but that git could not resolve;
//   - neither field present at all — a done-flip that forgot to stamp.
//
// A ticket whose completed_at parsed is anomalous only when the parsed span is
// reversed — completed_at strictly earlier than a parseable claimed_at — since
// stamps written in order cannot produce a negative duration (one stamp is
// usually wrong in one of the two ways futureStampCauseClause names). The commit
// hash is still not consulted on that path, so it is not re-validated here —
// doing so would cost one git subprocess per archived ticket for no
// board-behavior change.
func detectCompletionAnomaly(ticket *RequestTicket) (bool, string) {
	if !isTerminalResolvedStatus(ticket.Status) {
		return false, ""
	}
	if ticket.CompletionTimeSource == CompletionFromFrontmatter {
		claimedInstant, claimedParsed := parseTimestamp(ticket.ClaimedAt)
		if !claimedParsed {
			return false, "" // absent/unparseable claimed_at is other checks' territory
		}
		completedInstant, completedParsed := parseTimestamp(ticket.CompletedAt)
		if completedParsed && completedInstant.Before(claimedInstant) {
			return true, fmt.Sprintf(
				"completed_at %q is earlier than claimed_at %q — a reversed span cannot be real; one stamp is usually %s; rewrite the wrong stamp with the true UTC instant",
				ticket.CompletedAt, ticket.ClaimedAt, futureStampCauseClause)
		}
		return false, ""
	}
	var brokenFieldReasons []string
	if ticket.CompletedAt != "" {
		// Non-empty but the source is not frontmatter ⇒ parseTimestamp rejected it.
		brokenFieldReasons = append(brokenFieldReasons, fmt.Sprintf(
			"completed_at %q does not parse as a timestamp", ticket.CompletedAt))
	}
	if ticket.CommitHash != "" && ticket.CompletionTimeSource != CompletionFromGitLog {
		commitFieldName := ticket.CommitHashField
		if commitFieldName == "" {
			commitFieldName = "commit"
		}
		// The lookup is best-effort and cannot distinguish its failure modes
		// here, so the reason must not blame the hash alone: "git could not
		// date it" covers an unknown hash AND a missing git binary / non-repo
		// tree (lookupGitCommitDate logs the missing-binary case once).
		brokenFieldReasons = append(brokenFieldReasons, fmt.Sprintf(
			"%s %q could not be dated — the hash is unknown to git, or git/the repository is unavailable", commitFieldName, ticket.CommitHash))
	}
	if len(brokenFieldReasons) > 0 {
		return true, strings.Join(brokenFieldReasons, "; ")
	}
	if ticket.CompletionTimeSource == CompletionUnresolved {
		return true, "terminal status but no completed_at and no resolvable commit hash"
	}
	return false, "" // dated via git with no broken sibling field
}

// lookupGitCommitDate resolves a commit hash to its committer date via
// `git -C <repoRoot> log -1 --format=%cI <hash>`. It is best-effort: a missing
// git binary, an unknown hash, or an unparseable date all return (zero, false).
// The hash comes from untrusted REQ frontmatter, so it is validated as plain
// hex before being placed in argv — an option-shaped value like "--all" or
// "--output=<path>" would otherwise be parsed by git as a flag (argument
// injection).
func lookupGitCommitDate(repoRoot string, commitHash string) (time.Time, bool) {
	trimmedHash := strings.TrimSpace(commitHash)
	if !isPlausibleCommitHash(trimmedHash) {
		return time.Time{}, false
	}
	if !gitBinaryAvailable() {
		return time.Time{}, false
	}
	command := exec.Command("git", "-C", repoRoot, "log", "-1", "--format=%cI", trimmedHash)
	output, runError := command.Output()
	if runError != nil {
		return time.Time{}, false
	}
	text := strings.TrimSpace(string(output))
	if text == "" {
		return time.Time{}, false
	}
	parsed, parseError := time.Parse(time.RFC3339, text)
	if parseError != nil {
		return time.Time{}, false
	}
	return parsed, true
}

// gitBinaryProbe caches a one-time PATH lookup for git, logging once when the
// binary is missing — so an operator running without git gets one clear line
// naming the real cause instead of a per-ticket anomaly that blames the hash,
// and the board skips one doomed subprocess per archived ticket.
var gitBinaryProbe struct {
	probeOnce sync.Once
	available bool
}

func gitBinaryAvailable() bool {
	gitBinaryProbe.probeOnce.Do(func() {
		_, lookupError := exec.LookPath("git")
		gitBinaryProbe.available = lookupError == nil
		if !gitBinaryProbe.available {
			log.Printf("queue-kanban: git binary not found on PATH — commit-hash completion dating is disabled")
		}
	})
	return gitBinaryProbe.available
}

// isPlausibleCommitHash reports whether text looks like an abbreviated or full
// git object hash: 4–64 hex digits (64 covers sha256-object repos). Anything
// else is rejected before it can reach a git argv.
func isPlausibleCommitHash(text string) bool {
	if len(text) < 4 || len(text) > 64 {
		return false
	}
	for _, character := range text {
		switch {
		case character >= '0' && character <= '9':
		case character >= 'a' && character <= 'f':
		case character >= 'A' && character <= 'F':
		default:
			return false
		}
	}
	return true
}

// detectFutureTimestamps runs detectFutureTimestampFields over every ticket
// against one instant without writing to any ticket, so a live cache hit can
// re-derive the flags from shared cached tickets. It returns the flagged fields
// by request id and one warning per flagged ticket, in ticket order.
func detectFutureTimestamps(tickets []*RequestTicket, now time.Time) (map[string][]string, []string) {
	futureFieldsByRequestId := map[string][]string{}
	var futureWarnings []string
	for _, ticket := range tickets {
		futureFields := detectFutureTimestampFields(ticket, now)
		if len(futureFields) == 0 {
			continue
		}
		futureFieldsByRequestId[ticket.RequestId] = futureFields
		futureWarnings = append(futureWarnings, fmt.Sprintf(
			"%s has future-dated timestamp(s): %s — later than the board's generation time (2min clock-skew allowance); likely %s; fix: rewrite with the current UTC instant — YYYY-MM-DDTHH:MM:SSZ, per the Timestamp rule in actions/work-reference.md",
			ticket.RequestId, strings.Join(futureFields, ", "), futureStampCauseClause))
	}
	return futureFieldsByRequestId, futureWarnings
}

// detectFutureTimestampFields checks every timestamp the frontmatter can carry
// against the board's `now` and returns a "<field> <raw value>" entry for each
// one that parses to later than now + futureTimestampSkewAllowance. A future
// stamp is bookkeeping damage worth surfacing wherever the ticket renders (see
// futureStampCauseClause for how it happens): elapsed-time math — queue wait,
// claim stopwatch — is silently wrong for as long as the stamp stands.
// Unparseable and absent values are not this check's concern — other paths
// (completion anomalies) own those.
func detectFutureTimestampFields(ticket *RequestTicket, now time.Time) []string {
	skewHorizon := now.Add(futureTimestampSkewAllowance)
	var futureFieldEntries []string
	for _, timestampField := range lifecycleTimestampFields(ticket) {
		parsedInstant, parsedOk := parseTimestamp(timestampField.RawValue)
		if parsedOk && parsedInstant.After(skewHorizon) {
			futureFieldEntries = append(futureFieldEntries,
				timestampField.FieldName+" "+strings.TrimSpace(timestampField.RawValue))
		}
	}
	return futureFieldEntries
}

// LifecycleTimestamp is one frontmatter timestamp a REQ can carry: the field it
// lives in, its raw text, and the transition that stamp records in words.
type LifecycleTimestamp struct {
	FieldName string
	RawValue  string
	// Transition is what happened at this instant, phrased for a reader rather
	// than named after the field. Some entries depend on the ticket's status —
	// completed_at on a cancelled REQ is a cancellation, not a completion — which
	// is why this is built per ticket rather than declared as a package-level
	// table.
	Transition string
}

// lifecycleTimestampFields is the ONE enumeration of every timestamp REQ
// frontmatter can carry, and the transition each one records. Both the
// future-stamp check (detectFutureTimestampFields, above) and the board's
// Activity aggregation (activity.go) read it, so a stamp added to the schema
// reaches both surfaces from a single edit. A second hand-maintained copy is
// exactly the drift this shape exists to prevent, so do not inline this list
// at a call site.
func lifecycleTimestampFields(ticket *RequestTicket) []LifecycleTimestamp {
	return []LifecycleTimestamp{
		{"created_at", ticket.CreatedAt, "captured"},
		{"claimed_at", ticket.ClaimedAt, "claimed"},
		{"completed_at", ticket.CompletedAt, completionTransitionForStatus(ticket.Status)},
		{"planning_at", ticket.PlanningAt, "planning finished"},
		{"dispatch_at", ticket.DispatchAt, "builder dispatched"},
		{"builder_handback_at", ticket.BuilderHandbackAt, "builder handed back"},
		{"integration_at", ticket.IntegrationAt, "work merged"},
		{"review_at", ticket.ReviewAt, "reviewed"},
		{"remediation_at", ticket.RemediationAt, "remediation merged"},
		{"re_review_at", ticket.ReReviewAt, "re-reviewed"},
		{"release_at", ticket.ReleaseAt, "released"},
		{"status_changed_at", ticket.StatusChangedAt, "status changed"},
		{"blocked_at", ticket.BlockedAt, "blocked"},
		{"testing_updated_at", ticket.TestingUpdatedAt, "testing notes updated"},
	}
}

// completionTransitionForStatus names what a completed_at instant records. The
// stamp is written on every terminal path, so the field alone cannot say
// whether the REQ finished, was cancelled, or failed.
func completionTransitionForStatus(status string) string {
	switch status {
	case "cancelled":
		return "cancelled"
	case "failed":
		return "failed"
	case "completed-with-issues":
		return "completed with issues"
	default:
		return "completed"
	}
}

// parseTimestamp parses the timestamp shapes seen across REQ frontmatter:
// RFC3339 with a Z or numeric offset, an offset-less datetime, and a bare date.
func parseTimestamp(text string) (time.Time, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if parsed, parseError := time.Parse(layout, trimmed); parseError == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// bucketColumns sorts every ticket into the active-work columns by normalized
// status. Dependency readiness (annotated by annotateDependencyState, which must
// have run first) additionally affects two display cases: pending splits into
// ready/waiting/earmarked (earmarked = no unmet dependency but a non-empty
// assigned_to, which the run's default scan skips), while a bare blocked ticket
// with an unmet dependency joins the waiting group until its upstream completes. The split is a view, not a status
// change — each ticket keeps its on-disk status throughout.
// Terminally resolved tickets (completed*/cancelled) only enter
// RecentlyDone when their completion instant falls inside the window; older
// resolutions are left for the calendar. A status outside the known vocabulary
// is never silently dropped (Schema Read Contract, actions/work-reference.md):
// the ticket lands in Needs-input/Blocked so it stays visible, plus a warning
// naming the unrecognized status. Completion anomalies get the same
// never-silent guarantee: a terminal ticket flagged CompletionAnomaly enters
// the always-visible CompletionAnomalies column (window-independent — an
// unresolved completion would otherwise vanish from the board entirely) plus a
// warning carrying the reason and the concrete fix.
func bucketColumns(tickets []*RequestTicket, now time.Time, recentWindow time.Duration) (BoardColumns, []string) {
	var columns BoardColumns
	var statusWarnings []string
	for _, ticket := range tickets {
		switch {
		case ticket.Status == "pending" || (ticket.Status == "blocked" && len(ticket.UnmetDependencies) > 0):
			columns.Pending = append(columns.Pending, ticket)
			switch {
			case ticket.Status != "pending" || len(ticket.UnmetDependencies) > 0:
				ticket.PlacementReason = "Waiting on dependencies: it stays under Pending until every depends_on target is source-ready (terminally successful, or claimed with a commit)."
				columns.PendingWaiting = append(columns.PendingWaiting, ticket)
			case ticket.AssignedTo != "":
				ticket.PlacementReason = fmt.Sprintf("Earmarked for %s: an advisory claim marker, not a lock. Another session's default run skips it; naming it explicitly overrides that.", ticket.AssignedTo)
				columns.PendingEarmarked = append(columns.PendingEarmarked, ticket)
			default:
				ticket.PlacementReason = "Ready to work: every dependency is source-ready and no session is earmarked, so the run's default scan can take it."
				columns.PendingReady = append(columns.PendingReady, ticket)
			}
		case ticket.Status == "claimed":
			ticket.PlacementReason = "Claimed: a run picked it up. The claim is a record, not a lock."
			columns.Claimed = append(columns.Claimed, ticket)
		case isNeedsInputOrBlockedStatus(ticket.Status):
			ticket.PlacementReason = "Needs input · Blocked: the operator-actionable inbox. Its question, external blocked condition or repair waits on a person."
			columns.NeedsInputOrBlocked = append(columns.NeedsInputOrBlocked, ticket)
		case isTerminalResolvedStatus(ticket.Status):
			if ticket.CompletionAnomaly {
				columns.CompletionAnomalies = append(columns.CompletionAnomalies, ticket)
				statusWarnings = append(statusWarnings, fmt.Sprintf(
					"%s (status %s) has a completion anomaly: %s — shown under Completion anomalies; the reason above names the broken frontmatter field(s) and what to write instead",
					ticket.RequestId, ticket.Status, ticket.CompletionAnomalyReason))
			}
		default:
			ticket.StatusUnrecognized = true
			ticket.PlacementReason = fmt.Sprintf("Needs input · Blocked: status %q is not in the Schema Read Contract, so it is parked here to stay visible.", ticket.OriginalStatus)
			columns.NeedsInputOrBlocked = append(columns.NeedsInputOrBlocked, ticket)
			statusWarnings = append(statusWarnings, fmt.Sprintf(
				"%s has unrecognized status %q — shown under Needs input / Blocked; fix: edit its status: to a Schema Read Contract value (actions/work-reference.md) or run do-work forensics",
				ticket.RequestId, ticket.OriginalStatus))
		}
	}
	columns.RecentlyDone = recentlyDoneTickets(tickets, now, recentWindow)
	for _, pendingGroup := range [][]*RequestTicket{columns.PendingReady, columns.PendingWaiting, columns.PendingEarmarked} {
		sort.SliceStable(pendingGroup, func(leftIndex, rightIndex int) bool {
			return requestPriorityRank(pendingGroup[leftIndex].Priority) < requestPriorityRank(pendingGroup[rightIndex].Priority)
		})
	}
	columns.Pending = append(append(append([]*RequestTicket(nil), columns.PendingReady...), columns.PendingWaiting...), columns.PendingEarmarked...)
	return columns, statusWarnings
}

// recentlyDoneTickets returns the terminally resolved tickets whose completion
// falls inside the window before now, newest first. It writes to no ticket, so
// a live cache hit can re-run it on shared cached tickets as the clock moves.
func recentlyDoneTickets(tickets []*RequestTicket, now time.Time, recentWindow time.Duration) []*RequestTicket {
	var recentlyDone []*RequestTicket
	for _, ticket := range tickets {
		if isTerminalResolvedStatus(ticket.Status) && isWithinRecentWindow(ticket.CompletionTime, now, recentWindow) {
			recentlyDone = append(recentlyDone, ticket)
		}
	}
	sort.SliceStable(recentlyDone, func(i, j int) bool {
		return recentlyDone[i].CompletionTime.After(recentlyDone[j].CompletionTime)
	})
	return recentlyDone
}

func requestPriorityRank(requestPriority string) int {
	switch requestPriority {
	case requestPriorityNow:
		return 0
	case requestPriorityLater:
		return 2
	default:
		return 1
	}
}

// isWithinRecentWindow reports whether a completion instant is non-zero and falls
// within recentWindow before now (future instants are included to tolerate clock
// skew between the recording machine and the board host).
func isWithinRecentWindow(completionTime time.Time, now time.Time, recentWindow time.Duration) bool {
	if completionTime.IsZero() {
		return false
	}
	return completionTime.After(now.Add(-recentWindow))
}

// buildDependencyGraph builds the depends_on edge list and forward/reverse
// adjacency maps. An edge is Resolved when its target id is a parsed ticket.
func buildDependencyGraph(tickets []*RequestTicket, requestsById map[string]*RequestTicket) DependencyGraph {
	graph := DependencyGraph{
		DependsOn:  map[string][]string{},
		Dependents: map[string][]string{},
	}
	for _, ticket := range tickets {
		for _, dependencyId := range ticket.DependsOn {
			_, resolved := requestsById[dependencyId]
			graph.Edges = append(graph.Edges, DependencyEdge{
				FromRequestId: ticket.RequestId,
				ToRequestId:   dependencyId,
				Resolved:      resolved,
			})
			graph.DependsOn[ticket.RequestId] = append(graph.DependsOn[ticket.RequestId], dependencyId)
			graph.Dependents[dependencyId] = append(graph.Dependents[dependencyId], ticket.RequestId)
		}
	}
	return graph
}

// annotateDependencyState walks every depends_on edge once and fills in the two
// derived views the board renders from: each ticket's UnmetDependencies (the
// forward edge — what still has to land) and each ticket's Dependents (the
// reverse edge — what unblocks when this lands). It returns one warning per
// dangling dependency.
//
// A dependency is MET when its target is source-ready, which the Schema Read
// Contract in actions/work-reference.md (§ Dependency-source-ready status set)
// defines as terminal SUCCESS — the `completed` / `completed-with-issues` pair
// — or a `claimed` target carrying a nonblank `commit:`. That second arm is a
// request held for heavy lanes after review: its implementation has landed and
// passed the fast gate, so the work loop's Step 1 selection scan will offer its
// dependents. The board reads the same rule, or it reports Waiting for a card
// the loop is about to run. It does NOT make the held request completed — the
// dependency keeps its own claimed status and its own column.
// Three consequences follow from that contract and are deliberate here:
//
//   - `claimed` WITHOUT a commit is unmet. The hold's authority is the recorded
//     implementation commit, and a re-claim strips a prior attempt's `commit:`,
//     so a withdrawn attempt stops satisfying its dependents again.
//
//   - `cancelled` does NOT satisfy a dependency. The dependent presumably needed
//     the cancelled REQ's output, so it stays waiting until the user re-points
//     depends_on or abandons it too — it must never quietly read as ready.
//
//   - A dangling id counts as UNMET and is surfaced as a warning unless it
//     has a retired record. A retired id meets the dependency without a ticket
//     or a reverse edge.
func annotateDependencyState(board *Board) []string {
	var danglingDependencyWarnings []string

	for _, ticket := range board.AllRequests {
		alreadySeenDependencyIds := map[string]bool{}
		for _, dependencyId := range ticket.DependsOn {
			if alreadySeenDependencyIds[dependencyId] {
				continue // a repeated depends_on entry must not double-count as a dependent
			}
			alreadySeenDependencyIds[dependencyId] = true

			dependencyTicket, dependencyExists := board.RequestsById[dependencyId]
			if !dependencyExists {
				if board.isRetiredId(dependencyId) {
					continue
				}
				ticket.UnmetDependencies = append(ticket.UnmetDependencies, dependencyId)
				danglingDependencyWarnings = append(danglingDependencyWarnings, fmt.Sprintf(
					"%s depends on %s, which is not in the do-work tree — treated as unmet",
					ticket.RequestId, dependencyId))
				continue
			}
			dependencyTicket.Dependents = append(dependencyTicket.Dependents, ticket.RequestId)
			if !isDependencySourceReadyStatus(dependencyTicket.Status, dependencyTicket.CommitHash) {
				ticket.UnmetDependencies = append(ticket.UnmetDependencies, dependencyId)
			}
		}
	}

	for _, ticket := range board.AllRequests {
		sortRequestIdList(ticket.Dependents)
	}
	return danglingDependencyWarnings
}

// isWriteSetOverlapCandidateStatus reports whether a normalized status belongs to
// the tier the overlap annotation compares. Only `pending` and `claimed` qualify:
// those are the REQs still to be worked, so a declared-file-contention badge on
// them is a useful heads-up for a human reading the board.
// Terminal and needs-input tiers are excluded because their work is settled, so a
// contention badge on them would carry no signal.
func isWriteSetOverlapCandidateStatus(normalizedStatus string) bool {
	return normalizedStatus == "pending" || normalizedStatus == "claimed"
}

// writeSetPatternsIntersect reports whether two write_set entries could name the
// same file. Three cases count as an intersection: identical text, and either
// entry matching the other as a glob (path.Match, so `src/auth/*.ts` catches
// `src/auth/session.ts` in whichever order the pair is compared). path.Match is
// used rather than filepath.Match because write_set entries are slash-separated
// repo-relative paths: path.Match is OS-independent, whereas filepath.Match's
// separator is `\` on Windows, where `*` would wrongly cross `/`.
//
// Glob dialect (path.Match): `*` matches within a single path segment and never
// crosses `/`; `**` is NOT recursive (path.Match has no superglob, so
// `src/**/x.ts` does not match `src/a/b/x.ts`); a malformed pattern returns
// ErrBadPattern and is treated here as no-match for that direction — but the
// literal-equality check above short-circuits before either path.Match call, so
// two entries carrying the SAME malformed text still intersect.
//
// Caveat, deliberately simple: TWO globs are compared as literals only. Deciding
// whether `src/**/a*.ts` and `src/auth/*.ts` can name a common file needs pattern
// intersection, which the stdlib has no primitive for — and the board's job here
// is to make likely contention visible for a human, not to schedule anything.
// This is display-only: a pair that shares files but renders no badge falls in
// one of several miss-classes — ILLUSTRATIVE, not a closed list: glob-vs-glob, a
// `**` pattern, a malformed pattern against anything but its own twin, and an
// entry naming a directory (`actions/` never matches `actions/board.md`, because
// path.Match is false both for `actions/` and for `actions` against it). Because
// nothing schedules on write_set at any builder count — the merge, not this
// field, is what proves two builders did not collide — a board false-negative
// loosens nothing; it is only a missed heads-up for a reader.
func writeSetPatternsIntersect(leftPattern string, rightPattern string) bool {
	if leftPattern == rightPattern {
		return true
	}
	if matched, matchError := path.Match(leftPattern, rightPattern); matchError == nil && matched {
		return true
	}
	if matched, matchError := path.Match(rightPattern, leftPattern); matchError == nil && matched {
		return true
	}
	return false
}

// writeSetsIntersect reports whether any entry of one write_set could name the
// same file as any entry of the other. An empty set never intersects: on the
// board, an absent write_set means UNKNOWN, and unknown must not render as
// conflict — a false badge would cry wolf on every card that never declared a
// set. (Nothing schedules on write_set at any builder count, so there is no
// scheduler that would need the opposite, "absent ⇒ overlaps everything ⇒
// serialize" reading.)
func writeSetsIntersect(leftWriteSet []string, rightWriteSet []string) bool {
	for _, leftPattern := range leftWriteSet {
		for _, rightPattern := range rightWriteSet {
			if writeSetPatternsIntersect(leftPattern, rightPattern) {
				return true
			}
		}
	}
	return false
}

// annotateWriteSetOverlap fills in each pending/claimed ticket's WriteSetOverlaps
// — the other pending/claimed REQ ids whose declared write_set could touch the
// same files. It follows annotateDependencyState's shape (compute the cross-card
// relationship once in Go, ship a derived id list, let the frontend render it) so
// the pairwise logic is covered by `go test` instead of living untested in
// board-cards.js and board-detail.js.
//
// This is a DISPLAY annotation. It shows declared file contention for a human
// reading the board; it never places a card in a column, never blocks anything,
// and nothing schedules on it at any builder count — under fan-out dispatch the
// declared set is advisory input to a human's pick and the merge is the
// non-interference proof (actions/fan-out-reference.md → Fan-Out Dispatch).
func annotateWriteSetOverlap(tickets []*RequestTicket) {
	var candidateTickets []*RequestTicket
	for _, ticket := range tickets {
		if isWriteSetOverlapCandidateStatus(ticket.Status) && len(ticket.WriteSet) > 0 {
			candidateTickets = append(candidateTickets, ticket)
		}
	}

	for leftIndex := 0; leftIndex < len(candidateTickets); leftIndex++ {
		for rightIndex := leftIndex + 1; rightIndex < len(candidateTickets); rightIndex++ {
			leftTicket := candidateTickets[leftIndex]
			rightTicket := candidateTickets[rightIndex]
			if leftTicket.RequestId == rightTicket.RequestId {
				continue // duplicate id across trees — a REQ never overlaps itself
			}
			if !writeSetsIntersect(leftTicket.WriteSet, rightTicket.WriteSet) {
				continue
			}
			leftTicket.WriteSetOverlaps = append(leftTicket.WriteSetOverlaps, rightTicket.RequestId)
			rightTicket.WriteSetOverlaps = append(rightTicket.WriteSetOverlaps, leftTicket.RequestId)
		}
	}

	for _, ticket := range candidateTickets {
		sortRequestIdList(ticket.WriteSetOverlaps)
	}
}

// buildCalendar indexes EVERY parsed ticket onto the timeline — exactly one
// entry each, so nothing in the queue is invisible in this view. Three
// placements, and the third is a default rather than a list so a status added
// upstream lands somewhere visible instead of vanishing:
//
//   - terminal-resolved (completed*, cancelled) → the day it resolved, via the
//     already-resolved CompletionTime (frontmatter, else the commit's git date).
//   - failed → the day it failed, read from completed_at HERE rather than from
//     ticket.CompletionTime. The resolution step upstream deliberately skips
//     `failed` so the drawer never shows a "Completed" row for work that did not
//     complete, and the git half of that chain would not fire anyway: a commit
//     hash is stamped on success. Before this, `failed` was terminal but not
//     terminal-RESOLVED, so it appeared on no day at all.
//   - claimed → the day it was CLAIMED, not a completion day it does not have.
//     A claim sitting on an old day is exactly the staleness signal worth seeing.
//   - anything else (pending, pending-answers, blocked*, unrecognized) → the
//     leading "queued" band. These have no defensible day at all, which is a
//     different fact from a day that failed to parse.
//
// A ticket in any of the first three rows whose instant will not resolve falls
// to the trailing "undated" bucket — kept, never silently dropped, and never
// given a fabricated date. That bucket means "should have a day, has none",
// which is why an unstamped claimed REQ lands there rather than among work that
// has not started.
//
// Entries come out in render order, because board-calendar.js groups days by
// walking contiguous DayKeys: queued band, then dated days newest-first, then
// undated. Within a day, claims lead terminal entries — open work reads before
// finished work — and each group runs by time descending.
func buildCalendar(tickets []*RequestTicket) []CalendarEntry {
	var entries []CalendarEntry
	for _, ticket := range tickets {
		entry := CalendarEntry{
			RequestId: ticket.RequestId,
			Status:    ticket.Status,
			// Seeded once here and overwritten only by a branch that actually
			// resolves an instant, so EntryTime and TimeSource cannot disagree
			// about whether one was found. Setting it per-branch instead is what
			// let a claim ship a real stamp labelled "unresolved".
			TimeSource: CompletionUnresolved,
		}
		switch {
		case isTerminalResolvedStatus(ticket.Status):
			entry.Kind = CalendarCompletionEntry
			entry.EntryTime = ticket.CompletionTime
			entry.TimeSource = ticket.CompletionTimeSource
		case ticket.Status == "failed":
			entry.Kind = CalendarCompletionEntry
			if failedAt, ok := parseTimestamp(ticket.CompletedAt); ok {
				entry.EntryTime = failedAt
				entry.TimeSource = CompletionFromFrontmatter
			}
		case ticket.Status == "claimed":
			entry.Kind = CalendarClaimEntry
			if claimedAt, ok := parseTimestamp(ticket.ClaimedAt); ok {
				entry.EntryTime = claimedAt
				entry.TimeSource = CompletionFromFrontmatter
			}
		default:
			entry.Kind = CalendarQueuedEntry
		}

		switch {
		case entry.Kind == CalendarQueuedEntry:
			entry.DayKey = queuedCalendarDayKey
		case entry.EntryTime.IsZero():
			entry.DayKey = undatedCalendarDayKey
		default:
			entry.DayKey = entry.EntryTime.UTC().Format("2006-01-02")
		}
		entries = append(entries, entry)
	}

	sort.SliceStable(entries, func(i, j int) bool {
		leftBand, rightBand := calendarBandRank(entries[i]), calendarBandRank(entries[j])
		if leftBand != rightBand {
			return leftBand < rightBand
		}
		if entries[i].DayKey != entries[j].DayKey {
			return entries[i].DayKey > entries[j].DayKey // newest day first
		}
		if entries[i].Kind != entries[j].Kind {
			return entries[i].Kind == CalendarClaimEntry
		}
		return entries[i].EntryTime.After(entries[j].EntryTime)
	})
	return entries
}

// calendarBandRank orders the calendar's three bands: the queued band leads,
// dated days follow newest-first, and undated entries trail. The client groups
// by walking contiguous day keys, so a band emitted out of order would render
// as two separate sections of the same band.
func calendarBandRank(entry CalendarEntry) int {
	switch entry.DayKey {
	case queuedCalendarDayKey:
		return 0
	case undatedCalendarDayKey:
		return 2
	default:
		return 1
	}
}

// deriveRequestIdFromFilename recovers the canonical REQ id from a filename like
// "REQ-1203-modal-shell.md" → "REQ-1203" when frontmatter has no id field.
func deriveRequestIdFromFilename(filePath string) string {
	baseName := strings.TrimSuffix(filepath.Base(filePath), ".md")
	parts := strings.Split(baseName, "-")
	if len(parts) >= 2 && strings.EqualFold(parts[0], "REQ") {
		return "REQ-" + parts[1]
	}
	return baseName
}

// deriveUserRequestIdFromPath recovers a UR id from the parent directory name of
// an input.md path (e.g. .../user-requests/UR-448/input.md → "UR-448").
func deriveUserRequestIdFromPath(filePath string) string {
	return filepath.Base(filepath.Dir(filePath))
}

// sortRequestTickets orders tickets by numeric REQ id (REQ-9 before REQ-100).
func sortRequestTickets(tickets []*RequestTicket) {
	sort.SliceStable(tickets, func(i, j int) bool {
		return requestIdLess(tickets[i].RequestId, tickets[j].RequestId)
	})
}

// sortUserRequestTickets orders URs by numeric UR id.
func sortUserRequestTickets(tickets []*UserRequestTicket) {
	sort.SliceStable(tickets, func(i, j int) bool {
		return identifierLess(tickets[i].UserRequestId, tickets[j].UserRequestId)
	})
}

// sortRequestIdList orders a slice of REQ ids in place by numeric id.
func sortRequestIdList(ids []string) {
	sort.SliceStable(ids, func(i, j int) bool {
		return requestIdLess(ids[i], ids[j])
	})
}

// requestIdLess compares two "REQ-NNNN" ids numerically, falling back to a plain
// string comparison when either lacks a numeric suffix.
func requestIdLess(left string, right string) bool {
	return identifierLess(left, right)
}

// identifierLess compares two "PREFIX-NNNN" identifiers by their numeric suffix
// when both expose one, otherwise lexically. It works for both REQ- and UR- ids.
func identifierLess(left string, right string) bool {
	leftNumber, leftOk := numericIdSuffix(left)
	rightNumber, rightOk := numericIdSuffix(right)
	if leftOk && rightOk && leftNumber != rightNumber {
		return leftNumber < rightNumber
	}
	if leftOk != rightOk {
		return leftOk
	}
	return left < right
}

// numericIdSuffix extracts the integer following the last hyphen of an id such
// as "REQ-1207" → 1207. It reports false when there is no parseable suffix.
func numericIdSuffix(identifier string) (int, bool) {
	hyphenIndex := strings.LastIndex(identifier, "-")
	if hyphenIndex < 0 || hyphenIndex == len(identifier)-1 {
		return 0, false
	}
	number, parseError := strconv.Atoi(identifier[hyphenIndex+1:])
	if parseError != nil {
		return 0, false
	}
	return number, true
}

// coerceScalarToString turns a YAML scalar of any concrete type into a trimmed
// string, so frontmatter fields that are sometimes quoted, sometimes bare, and
// occasionally numeric all read back as strings. yaml.v3 decodes ISO-8601
// timestamp values (created_at / completed_at / claimed_at) into time.Time when
// the target is `any`; those are normalized back to RFC3339 (UTC) so the raw
// field text stays a real timestamp that parseTimestamp can re-read — not Go's
// default "2006-01-02 15:04:05 +0000 UTC" rendering.
func coerceScalarToString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case time.Time:
		return typed.UTC().Format(time.RFC3339)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", typed))
	}
}

// coerceNestedScalarToFloat reads one numeric scalar out of a nested frontmatter
// block — the `estimate:` map the strict parser returns whole. It is a lookup,
// not a parser: parseFrontmatterFields already hands the block back as a
// map[string]any whenever the record parses strictly.
//
// It returns ok=false for every way the value can be unusable — a nil or absent
// block, a scalar where a map belongs, a missing key, a non-numeric value, a
// non-finite one, and a value at or below zero (the schema floors
// p50_active_minutes at 5, so zero is not a forecast anyone wrote). The caller
// ships that verdict as a presence flag beside the value, because a reader that
// cannot tell "no estimate" from "zero minutes" states a confident zero for the
// records whose bookkeeping was worst.
func coerceNestedScalarToFloat(value any, nestedKey string) (float64, bool) {
	nestedBlock, isMap := value.(map[string]any)
	if !isMap {
		return 0, false
	}
	nestedValue, keyPresent := nestedBlock[nestedKey]
	if !keyPresent {
		return 0, false
	}
	var number float64
	switch typed := nestedValue.(type) {
	case int:
		number = float64(typed)
	case int64:
		number = float64(typed)
	case float64:
		number = typed
	default:
		return 0, false
	}
	if math.IsNaN(number) || math.IsInf(number, 0) || number <= 0 {
		return 0, false
	}
	return number, true
}

// coerceToStringList normalizes a YAML value into a string slice: a sequence maps
// element-wise, a bare scalar becomes a one-element slice, and nil/empty yields
// nil. Empty elements are dropped.
func coerceToStringList(value any) []string {
	switch typed := value.(type) {
	case nil:
		return nil
	case []any:
		list := make([]string, 0, len(typed))
		for _, element := range typed {
			text := coerceScalarToString(element)
			if text != "" {
				list = append(list, text)
			}
		}
		if len(list) == 0 {
			return nil
		}
		return list
	default:
		text := coerceScalarToString(typed)
		if text == "" {
			return nil
		}
		return []string{text}
	}
}
