package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// queue-kanban parses the do-work/ Markdown tree into a board model and renders
// it. The model + parser (LoadBoard) is the foundation; on top of it sit the
// board subcommands — `summary` (column counts), `open-work` (a per-ticket
// digest of what is in flight), `generate` (a self-contained static board), and
// `serve` (a live local board that re-walks the tree per
// request) — plus the read-only `request-commits` commit evidence for do-work
// trace, and `verify`, which checks the cross-file invariants otherwise checked
// by hand.
//
// Dispatch is a minimal hand-rolled subcommand switch over os.Args[1] — no
// external CLI library — with each subcommand owning its own flag.FlagSet:
//
//	queue-kanban summary      [--repo-root DIR] [--recent-window DUR]
//	queue-kanban open-work    [--repo-root DIR] [--format text|json]
//	queue-kanban generate     --out DIR [--repo-root DIR]
//	queue-kanban serve        [--port PORT] [--repo-root DIR] [--open]
//	queue-kanban verify       [--repo-root DIR]
//	queue-kanban request-commits [--repo-root DIR] REQ-NNN [REQ-NNN ...]
//
// Invoking the binary with no subcommand prints the model summary.
//
// Every subcommand rejects leftover tokens rather than ignoring them (see
// rejectLeftoverArguments).
//
// Only summary exposes --recent-window: the HTML board picks its visible
// Recently-done window client-side (the 24h/48h/7d toggle, default 24h), so a
// server-side window flag on generate/serve would be advertised but inert. The
// same reasoning keeps it off open-work, which shows only open work and so has no
// recently-done section for a window to size.
//
// Project-file writes, in full: the board's testing view (serve; see testing.go)
// writes the testing-track frontmatter fields plus do-work/testers.md.
// `generate --out` writes the static board the user asked for, which is build
// output, not a project write.
// Everything else here is read-only, and no subcommand ever writes CHANGELOG.md,
// which stays an owner-only, human-authored file.
func main() {
	subcommand := ""
	subcommandArgs := os.Args[1:]
	if len(subcommandArgs) > 0 && !isFlagArgument(subcommandArgs[0]) {
		subcommand = subcommandArgs[0]
		subcommandArgs = subcommandArgs[1:]
	}

	switch subcommand {
	case "", "summary":
		runSummaryCommand(subcommandArgs)
	case "open-work":
		runOpenWorkCommand(subcommandArgs)
	case "generate":
		runGenerateCommand(subcommandArgs)
	case "serve":
		runServeCommand(subcommandArgs)
	case "verify":
		runVerifyCommand(subcommandArgs)
	case "request-commits":
		os.Exit(runRequestCommitsCommand(subcommandArgs, os.Stdout, os.Stderr, runGitCommand))
	default:
		fmt.Fprintf(os.Stderr, "queue-kanban: unknown subcommand %q (want summary | generate | serve | verify | open-work | request-commits)\n", subcommand)
		os.Exit(2)
	}
}

// isFlagArgument reports whether an argument is a flag (leading "-") rather than
// a subcommand name, so `queue-kanban --recent-window …` still routes to summary.
func isFlagArgument(argument string) bool {
	return len(argument) > 0 && argument[0] == '-'
}

// defaultRecentWindow is the Recently-done horizon used to bucket the board
// model's RecentlyDone column. Summary lets the user override it via
// --recent-window; generate and serve always use this default because their
// visible window is chosen client-side in board.js.
const defaultRecentWindow = 7 * 24 * time.Hour

// runSummaryCommand prints the parsed board model's counts — the REQ-1207 smoke.
func runSummaryCommand(args []string) {
	flagSet := flag.NewFlagSet("summary", flag.ExitOnError)
	repoRootOverride := flagSet.String("repo-root", "", "repo root containing do-work/ (default: walk up from the working directory)")
	recentWindow := flagSet.Duration("recent-window", defaultRecentWindow, "window for the Recently-done column")
	_ = flagSet.Parse(args)
	exitOnLeftoverArguments("summary", flagSet.Args())

	board := loadBoardOrExit(*repoRootOverride, *recentWindow)
	writeBoardSummary(os.Stdout, board)
}

// writeBoardSummary renders the summary block. Split from runSummaryCommand so
// tests can assert the headless output — the summary is the one mode with no
// browser, so it must expose completion anomalies on its own.
func writeBoardSummary(outputWriter io.Writer, board *Board) {
	fmt.Fprintf(outputWriter, "queue-kanban board summary\n")
	fmt.Fprintf(outputWriter, "  total REQ tickets   : %d\n", len(board.AllRequests))
	fmt.Fprintf(outputWriter, "  user requests       : %d\n", len(board.UserRequests))
	fmt.Fprintf(outputWriter, "  pending             : %d\n", len(board.Columns.Pending))
	fmt.Fprintf(outputWriter, "    ready to work     : %d\n", len(board.Columns.PendingReady))
	fmt.Fprintf(outputWriter, "    waiting on deps   : %d\n", len(board.Columns.PendingWaiting))
	fmt.Fprintf(outputWriter, "    earmarked         : %d\n", len(board.Columns.PendingEarmarked))
	fmt.Fprintf(outputWriter, "  claimed             : %d\n", len(board.Columns.Claimed))
	fmt.Fprintf(outputWriter, "  needs-input/blocked : %d\n", len(board.Columns.NeedsInputOrBlocked))
	fmt.Fprintf(outputWriter, "  recently-done       : %d\n", len(board.Columns.RecentlyDone))
	fmt.Fprintf(outputWriter, "  completion anomalies : %d\n", len(board.Columns.CompletionAnomalies))
	for _, anomalousTicket := range board.Columns.CompletionAnomalies {
		fmt.Fprintf(outputWriter, "    ! %s — %s\n", anomalousTicket.RequestId, anomalousTicket.CompletionAnomalyReason)
	}
	fmt.Fprintf(outputWriter, "  calendar entries    : %d (one per REQ — queued, claimed, and resolved)\n", len(board.Calendar))
	dependencyEdgeCount := 0
	for _, ticket := range board.AllRequests {
		dependencyEdgeCount += len(ticket.DependsOn)
	}
	fmt.Fprintf(outputWriter, "  dependency edges    : %d\n", dependencyEdgeCount)
	if len(board.Warnings) > 0 {
		fmt.Fprintf(outputWriter, "  warnings            : %d\n", len(board.Warnings))
		for _, warningText := range board.Warnings {
			fmt.Fprintf(outputWriter, "    ! %s\n", warningText)
		}
	}
}

// runOpenWorkCommand prints the open-work digest — the fast terminal answer to
// "what is in flight?" (open count, claimed titles, needs-input statuses). The
// renderer lives in open_work.go; see its header for why this is a separate
// subcommand rather than more lines in summary.
func runOpenWorkCommand(args []string) {
	flagSet := flag.NewFlagSet("open-work", flag.ExitOnError)
	repoRootOverride := flagSet.String("repo-root", "", "repo root containing do-work/ (default: walk up from the working directory)")
	outputFormat := flagSet.String("format", "text", "text (the digest) or json (machine facts for do-work-cli run-status)")
	_ = flagSet.Parse(args)
	exitOnLeftoverArguments("open-work", flagSet.Args())
	if *outputFormat != "text" && *outputFormat != "json" {
		fmt.Fprintf(os.Stderr, "queue-kanban open-work: --format must be text or json, got %q\n", *outputFormat)
		os.Exit(2)
	}

	// defaultRecentWindow is passed because LoadBoard requires a window, not
	// because the digest has anything windowed to show.
	board := loadBoardOrExit(*repoRootOverride, defaultRecentWindow)
	if *outputFormat == "json" {
		if writeError := writeOpenWorkJSON(os.Stdout, board, runGitCommand); writeError != nil {
			fmt.Fprintln(os.Stderr, "queue-kanban:", writeError)
			os.Exit(1)
		}
		return
	}
	writeOpenWorkDigest(os.Stdout, board)
}

// runGenerateCommand writes the self-contained static board into --out.
func runGenerateCommand(args []string) {
	flagSet := flag.NewFlagSet("generate", flag.ExitOnError)
	outputDirectory := flagSet.String("out", "", "output directory for the self-contained static board (required)")
	repoRootOverride := flagSet.String("repo-root", "", "repo root containing do-work/ (default: walk up from the working directory)")
	_ = flagSet.Parse(args)
	exitOnLeftoverArguments("generate", flagSet.Args())

	if *outputDirectory == "" {
		fmt.Fprintln(os.Stderr, "queue-kanban generate: --out DIR is required")
		os.Exit(2)
	}

	board := loadBoardOrExit(*repoRootOverride, defaultRecentWindow)
	if generateError := generateStaticSite(*outputDirectory, board); generateError != nil {
		fmt.Fprintln(os.Stderr, "queue-kanban:", generateError)
		os.Exit(1)
	}
	fmt.Printf("queue-kanban: wrote static board to %s/ (index.html + board-data.js + lazy board-markdown.js, %d REQs, %d URs, %d calendar entries)\n",
		*outputDirectory, len(board.AllRequests), len(board.UserRequests), len(board.Calendar))
}

// loadBoardOrExit builds the board against the live tree or exits non-zero with a
// diagnostic — the shared front half of every subcommand.
func loadBoardOrExit(repoRootOverride string, recentWindow time.Duration) *Board {
	board, loadError := LoadBoard(repoRootOverride, time.Now(), recentWindow)
	if loadError != nil {
		fmt.Fprintln(os.Stderr, "queue-kanban:", loadError)
		os.Exit(1)
	}
	return board
}

// rejectLeftoverArguments turns unconsumed tokens into an error.
//
// The condition, not a list of today's subcommands: ANY subcommand that finishes
// parsing with tokens left over must fail rather than ignore them. A stray token
// placed first halts Parse, so every flag after it is discarded: a command whose
// `--repo-root` was discarded that way once wrote to the wrong repo and exited 0.
// Any subcommand added later inherits the rule by calling this.
func rejectLeftoverArguments(subcommandName string, leftoverArguments []string) error {
	if len(leftoverArguments) == 0 {
		return nil
	}
	return fmt.Errorf("unrecognized argument(s) for %s: %v", subcommandName, leftoverArguments)
}

// exitOnLeftoverArguments is rejectLeftoverArguments for the command wrappers,
// which report and exit rather than returning an error.
func exitOnLeftoverArguments(subcommandName string, leftoverArguments []string) {
	if leftoverError := rejectLeftoverArguments(subcommandName, leftoverArguments); leftoverError != nil {
		fmt.Fprintln(os.Stderr, "queue-kanban:", leftoverError)
		os.Exit(2)
	}
}

// runVerifyCommand prints the verify report and exits non-zero when it found
// anything. Read-only: it reports and routes, and repairs nothing — fixes belong
// to `do-work cleanup`, which asks before it acts.
func runVerifyCommand(args []string) {
	flagSet := flag.NewFlagSet("verify", flag.ExitOnError)
	repoRootOverride := flagSet.String("repo-root", "", "repo root containing do-work/ (default: walk up from the working directory)")
	_ = flagSet.Parse(args)
	exitOnLeftoverArguments("verify", flagSet.Args())

	report, verifyError := runVerifyProbes(*repoRootOverride, time.Now())
	if verifyError != nil {
		fmt.Fprintln(os.Stderr, "queue-kanban:", verifyError)
		os.Exit(1)
	}
	fmt.Print(renderVerifyReport(report))
	os.Exit(report.ExitCode())
}
