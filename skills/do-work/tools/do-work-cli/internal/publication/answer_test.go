package publication

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestRemediationF3TerminalFollowUpUsesExistingArchivedUR(t *testing.T) {
	root := t.TempDir()
	request := []byte("---\nid: REQ-2\nstatus: pending-answers\nuser_request: UR-1\nbuilder_decided: true\n---\n## Open Questions\n\n- [ ] Keep default?\n")
	writeFixture(t, root, "do-work/queue/REQ-2-follow-up.md", request, 0o644)
	writeFixture(t, root, "do-work/archive/UR-1/input.md", []byte("already archived\n"), 0o644)
	plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{
		RequestPath: "do-work/queue/REQ-2-follow-up.md", ExpectedStatus: "pending-answers", Mode: "clarify",
		Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Keep default?", Outcome: "confirmed", Summary: "keep default"}},
	}}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
	if plan.Refusal != nil {
		t.Fatalf("archived-UR fallback refused: %#v", plan.Refusal)
	}
	if len(plan.Mutations) != 1 || plan.Mutations[0].DestinationPath != "do-work/archive/UR-1/REQ-2-follow-up.md" {
		t.Fatalf("mutations = %#v", plan.Mutations)
	}
}

// The command writes the stakeholder history lines itself. Doctor accepts the archived REQ only
// because of the words "No changes needed", and blocked_by leads later readers to the report.
func TestRemediationF4StakeholderPartialAndTerminalPublishRequiredHistory(t *testing.T) {
	const requestHead = "---\nid: REQ-1\nstatus: blocked\nstakeholder: 'Dana (design)'\nblocked_by: old-report.md\nblocked_at: 2026-08-01T00:00:00Z\n---\n## Questions\n\n"
	const requestTail = "\n## Reports\n- [2026-08-01] ai-reports/REQ-1/old.md — 2 open questions at generation\n\n## Blocked\n- [2026-08-01] blocked on \"answers from Dana (design)\" — minted by REQ-0's archive step\n"
	buildRound := func(t *testing.T, request string, edit func(*AnswerManifest)) PublicationPlan {
		t.Helper()
		root := t.TempDir()
		writeFixture(t, root, "do-work/queue/REQ-1-test.md", []byte(request), 0o644)
		writeFixture(t, root, "payload/report", []byte("fresh report\n"), 0o644)
		answer := &AnswerManifest{
			RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "blocked", Mode: "stakeholder",
			Answers: []QuestionAnswer{{QuestionID: "Q-01", Outcome: "answered", Summary: "blue"}},
		}
		if edit != nil {
			edit(answer)
		}
		return BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: answer}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
	}
	requestContents := func(t *testing.T, plan PublicationPlan) string {
		t.Helper()
		if plan.Refusal != nil {
			t.Fatalf("refusal = %#v", plan.Refusal)
		}
		for _, mutation := range plan.Mutations {
			if mutation.Path == "do-work/queue/REQ-1-test.md" {
				return string(mutation.Contents)
			}
		}
		t.Fatalf("request is not in the plan: %#v", plan.Mutations)
		return ""
	}
	freshReport := func(answer *AnswerManifest) {
		answer.Report = &PublishedFile{Path: "ai-reports/REQ-1/fresh.md", Payload: PayloadFile{SourcePath: "payload/report"}}
	}
	oneQuestion := requestHead + "- [ ] **Q-01** — Color?\n"
	twoQuestions := oneQuestion + "- [ ] **Q-02** — Size?\n"

	t.Run("partial answer links the fresh report", func(t *testing.T) {
		contents := requestContents(t, buildRound(t, twoQuestions+requestTail, freshReport))
		for _, want := range []string{
			"status: blocked\n", "blocked_by: ai-reports/REQ-1/fresh.md\n",
			"2 open questions at generation\n- [2026-09-01] ai-reports/REQ-1/fresh.md — 1 open question at generation\n\n## Blocked",
		} {
			if !strings.Contains(contents, want) {
				t.Errorf("request lacks %q:\n%s", want, contents)
			}
		}
	})

	t.Run("terminal answer closes the request", func(t *testing.T) {
		plan := buildRound(t, oneQuestion+requestTail, func(answer *AnswerManifest) { answer.StakeholderNote = "Dana confirmed by phone." })
		contents := requestContents(t, plan)
		if plan.Mutations[0].DestinationPath != "do-work/archive/REQ-1-test.md" {
			t.Errorf("archive move missing: %#v", plan.Mutations)
		}
		for _, want := range []string{
			"status: completed\n", "completed_at: 2026-09-01T01:02:03Z\n",
			"\n- [2026-09-01] blocked on \"answers from Dana (design)\" — resolved: all questions answered. Dana confirmed by phone.\n",
			"\n## Implementation\n\n**No changes needed.** Stakeholder answers collected and routed; overrides became change REQs.\n",
		} {
			if !strings.Contains(contents, want) {
				t.Errorf("request lacks %q:\n%s", want, contents)
			}
		}
		if strings.Contains(contents, "blocked_by:") || strings.Contains(contents, "blocked_at:") {
			t.Errorf("blocked fields survive:\n%s", contents)
		}
	})

	t.Run("a heading named inside the note is not a section", func(t *testing.T) {
		contents := requestContents(t, buildRound(t, oneQuestion+requestTail, func(answer *AnswerManifest) {
			answer.StakeholderNote = "Dana approved the ## Implementation section."
		}))
		for _, want := range []string{
			"all questions answered. Dana approved the ## Implementation section.\n\n## ",
			"\n## Implementation\n\n**No changes needed.** ",
		} {
			if !strings.Contains(contents, want) {
				t.Errorf("request lacks %q:\n%s", want, contents)
			}
		}
	})

	// A manifest written for 0.365.0 carries the copied sentences as payload files. It must keep
	// working for one release, and must not lose a remark in those files without a word.
	t.Run("old evidence is ignored and the result says so", func(t *testing.T) {
		manifest, decodeError := DecodeManifest(strings.NewReader(`{"operation":"answer","answer":{
			"request_path":"do-work/queue/REQ-1-test.md","expected_status":"blocked","mode":"stakeholder",
			"answers":[{"question_id":"Q-01","outcome":"answered","summary":"blue"}],
			"stakeholder_terminal":{"blocked_history":{"source_path":"payload/gone"},"implementation":{"source_path":"payload/gone"}},
			"archive_path":"do-work/archive/REQ-1-test.md"}}`), OperationAnswer)
		if decodeError != nil {
			t.Fatal(decodeError)
		}
		plan := buildRound(t, oneQuestion+requestTail, func(answer *AnswerManifest) { *answer = *manifest.Answer })
		if !strings.Contains(requestContents(t, plan), "\n## Implementation\n\n**No changes needed.** ") {
			t.Error("the command did not write the closing line itself")
		}
		if want := "was ignored, put a remark in stakeholder_note"; !strings.Contains(plan.AnswerDisposition, want) {
			t.Errorf("disposition = %q, want %q", plan.AnswerDisposition, want)
		}
		if plain := buildRound(t, oneQuestion+requestTail, nil); strings.Contains(plain.AnswerDisposition, "ignored") {
			t.Errorf("a new manifest is told about old evidence: %q", plain.AnswerDisposition)
		}
	})

	t.Run("sections are created when absent", func(t *testing.T) {
		contents := requestContents(t, buildRound(t, oneQuestion, nil))
		if !strings.Contains(contents, "\n\n## Blocked\n\n- [2026-09-01] blocked on \"answers from Dana (design)\" — resolved: all questions answered\n") {
			t.Errorf("Blocked section missing:\n%s", contents)
		}
	})

	refusals := []struct {
		name, request, wantCode string
		edit                    func(*AnswerManifest)
	}{
		{"no stakeholder field", strings.Replace(oneQuestion, "stakeholder: 'Dana (design)'\n", "", 1), "ANSWER-STAKEHOLDER-MISSING", nil},
		{"partial answer without a report", twoQuestions, "ANSWER-STAKEHOLDER-REPORT-MISSING", nil},
		{"note of two lines", oneQuestion, "ANSWER-STAKEHOLDER-NOTE-INVALID", func(answer *AnswerManifest) { answer.StakeholderNote = "one\n## two" }},
	}
	for _, test := range refusals {
		t.Run(test.name, func(t *testing.T) {
			plan := buildRound(t, test.request, test.edit)
			if plan.Refusal == nil || plan.Refusal.Code != test.wantCode || len(plan.Mutations) != 0 {
				t.Fatalf("refusal = %#v, mutations = %#v", plan.Refusal, plan.Mutations)
			}
		})
	}
}

func TestRemediationF5DelimiterSummaryRequiresMatchingRawPayload(t *testing.T) {
	root := t.TempDir()
	request := []byte("---\nid: REQ-1\nstatus: pending-answers\n---\n## Open Questions\n\n- [ ] Choice?\n")
	writeFixture(t, root, "do-work/queue/REQ-1-test.md", request, 0o644)
	plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Choice?", Outcome: "answered", Summary: "## injected heading"}}}}, time.Now())
	if plan.Refusal == nil || plan.Refusal.Code != "ANSWER-RAW-PAYLOAD-REQUIRED" {
		t.Fatalf("delimiter-shaped inline summary accepted: %#v", plan)
	}
	writeFixture(t, root, "payload/delimiter-answer", []byte("## injected heading"), 0o644)
	plan = BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Choice?", Outcome: "answered", Summary: "## injected heading", RawAnswer: &PayloadFile{SourcePath: "payload/delimiter-answer"}}}}}, time.Now())
	if plan.Refusal != nil {
		t.Fatalf("matching raw delimiter answer refused: %#v", plan.Refusal)
	}
	if bytes.Contains(plan.Mutations[0].Contents, []byte("→ ## injected heading")) || !bytes.Contains(plan.Mutations[0].Contents, []byte("> ## injected heading")) {
		t.Fatalf("delimiter answer not safely contained: %s", plan.Mutations[0].Contents)
	}
}

func TestRemediationF6OverrideUsesStructuredCaptureManifest(t *testing.T) {
	fixture := `{"operation":"answer","answer":{"request_path":"do-work/queue/REQ-1.md","expected_status":"blocked","mode":"stakeholder","answers":[{"question_id":"Q-01","outcome":"answered","summary":"override"}],"override_capture":{"user_request_id":"UR-2","user_request":{"path":"do-work/user-requests/UR-2/input.md","payload":{"source_path":"payload/ur"}},"raw_input":{"source_path":"payload/raw"},"requests":[{"id":"REQ-2","user_request_id":"UR-2","file":{"path":"do-work/queue/REQ-2-change.md","payload":{"source_path":"payload/req"}},"reservation_path":"do-work/.req-reservations/REQ-002"}]}}}`
	if _, err := DecodeManifest(strings.NewReader(fixture), OperationAnswer); err != nil {
		t.Fatalf("structured override capture rejected: %v", err)
	}
}

func TestRemediationF6StructuredOverridePlansAndRollsBackWithAnswer(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init", "-q")
	request := []byte("---\nid: REQ-1\nstatus: blocked\nstakeholder: Dana\n---\n## Open Questions\n\n- [ ] **Q-01** — Override?\n")
	writeFixture(t, root, "do-work/queue/REQ-1-test.md", request, 0o644)
	writeFixture(t, root, "seed", []byte("seed\n"), 0o644)
	runGitFixture(t, root, "add", ".")
	runGitFixture(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-qm", "seed")
	raw := []byte("stakeholder changed scope")
	writeFixture(t, root, "payload/raw", raw, 0o644)
	urPayload := append(canonicalURFixture("UR-2", []string{"REQ-2"}), containedOutsideBytes(raw, "\n")...)
	urPayload = append(urPayload, '\n')
	writeFixture(t, root, "payload/ur", urPayload, 0o644)
	writeFixture(t, root, "payload/req", canonicalREQFixture("REQ-2", "UR-2"), 0o644)
	override := &CaptureManifest{UserRequestID: "UR-2", UserRequest: PublishedFile{Path: "do-work/user-requests/UR-2/input.md", Payload: PayloadFile{SourcePath: "payload/ur"}}, RawInput: &PayloadFile{SourcePath: "payload/raw"}, Requests: []CaptureRequest{{ID: "REQ-2", UserRequestID: "UR-2", File: PublishedFile{Path: "do-work/queue/REQ-2-change.md", Payload: PayloadFile{SourcePath: "payload/req"}}, ReservationPath: "do-work/.req-reservations/REQ-002"}}}
	answer := &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "blocked", Mode: "stakeholder", Answers: []QuestionAnswer{{QuestionID: "Q-01", Outcome: "answered", Summary: "override"}}, OverrideCapture: override}
	noncanonicalOverride := *override
	noncanonicalOverride.Requests = append([]CaptureRequest(nil), override.Requests...)
	noncanonicalOverride.Requests[0].ReservationPath = "do-work/.req-reservations/REQ-000002"
	noncanonicalAnswer := *answer
	noncanonicalAnswer.OverrideCapture = &noncanonicalOverride
	noncanonicalPlan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &noncanonicalAnswer}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
	if noncanonicalPlan.Refusal == nil || noncanonicalPlan.Refusal.Code != "ANSWER-OVERRIDE-CAPTURE-CAPTURE-RESERVATION-MISMATCH" {
		t.Fatalf("noncanonical override reservation accepted: %#v", noncanonicalPlan.Refusal)
	}
	plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: answer}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
	if plan.Refusal != nil {
		t.Fatal(plan.Refusal)
	}
	previous := beforePublicationMutation
	beforePublicationMutation = func(index int, _ PlannedMutation) error {
		if index == len(plan.Mutations)-1 {
			return errors.New("override rollback seam")
		}
		return nil
	}
	t.Cleanup(func() { beforePublicationMutation = previous })
	result := ApplyPlan(t.Context(), plan, false, false)
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("rollback result = %#v", result)
	}
	got, err := os.ReadFile(filepath.Join(root, "do-work/queue/REQ-1-test.md"))
	if err != nil || !bytes.Equal(got, request) {
		t.Fatalf("answer target not restored: %v %q", err, got)
	}
	for _, path := range []string{"do-work/archive/REQ-1-test.md", "do-work/queue/REQ-2-change.md", "do-work/user-requests/UR-2/input.md", "do-work/.req-reservations/REQ-002"} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(path))); !os.IsNotExist(err) {
			t.Fatalf("override path survived rollback %s: %v", path, err)
		}
	}
}

func TestBuildAnswerPlanUsesWholeRecordDispositionAndContainsRawBytes(t *testing.T) {
	root := t.TempDir()
	request := []byte("---\nid: REQ-1\nstatus: pending-answers\nbuilder_decided: true\n---\n## Open Questions\n\n- [ ] First choice?\n- [ ] Second choice?\n")
	writeFixture(t, root, "do-work/queue/REQ-1-test.md", request, 0o644)
	writeFixture(t, root, "payload/answer", []byte("line one\n## not a heading\n````"), 0o600)
	manifest := Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] First choice?", Outcome: "confirmed", Summary: "keep it", RawAnswer: &PayloadFile{SourcePath: "payload/answer"}}}}}
	plan := BuildAnswerPlan(root, manifest, time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC))
	if plan.Refusal != nil {
		t.Fatalf("refusal = %#v", plan.Refusal)
	}
	if len(plan.Mutations) != 1 || !bytes.Contains(plan.Mutations[0].Contents, []byte("status: pending-answers")) || !bytes.Contains(plan.Mutations[0].Contents, []byte("> ## not a heading")) {
		t.Fatalf("mutation = %#v", plan.Mutations)
	}
}

func TestBuildAnswerPlanTerminalClosureInventoriesAssets(t *testing.T) {
	root := t.TempDir()
	request := []byte("---\nid: REQ-1\nstatus: blocked\nstakeholder: Dana\nuser_request: UR-1\n---\n- [ ] **Q-01** — Color?\n")
	writeFixture(t, root, "do-work/queue/REQ-1-test.md", request, 0o644)
	writeFixture(t, root, "do-work/user-requests/UR-1/input.md", []byte("input"), 0o644)
	writeFixture(t, root, "do-work/user-requests/UR-1/assets/pic.bin", []byte{1, 2, 3}, 0o600)
	manifest := Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "blocked", Mode: "stakeholder", Answers: []QuestionAnswer{{QuestionID: "Q-01", Outcome: "answered", Summary: "blue"}}}}
	plan := BuildAnswerPlan(root, manifest, time.Now())
	if plan.Refusal != nil {
		t.Fatalf("refusal = %#v", plan.Refusal)
	}
	foundAsset := false
	for _, mutation := range plan.Mutations {
		if mutation.Path == "do-work/user-requests/UR-1/assets/pic.bin" {
			foundAsset = true
		}
	}
	if !foundAsset {
		t.Fatalf("asset absent from mutations: %#v", plan.Mutations)
	}
	if _, err := os.Stat(filepath.Join(root, "do-work/user-requests/UR-1/assets/pic.bin")); err != nil {
		t.Fatal(err)
	}
}

func TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord(t *testing.T) {
	tests := []struct {
		name       string
		builder    bool
		prefix     string
		questions  string
		answers    []QuestionAnswer
		wantStatus string
		archive    bool
	}{
		{"open wins", true, "", "- [ ] First?\n- [ ] Second?\n", []QuestionAnswer{{ExpectedLine: "- [ ] First?", Outcome: "discarded", Summary: "not needed"}}, "pending-answers", false},
		{"all discarded", false, "", "- [ ] First?\n", []QuestionAnswer{{ExpectedLine: "- [ ] First?", Outcome: "discarded", Summary: "not needed"}}, "cancelled", true},
		{"builder confirmed", true, "", "- [ ] First?\n", []QuestionAnswer{{ExpectedLine: "- [ ] First?", Outcome: "confirmed", Summary: "use default"}}, "completed", true},
		{"ordinary answered", false, "", "- [ ] First?\n", []QuestionAnswer{{ExpectedLine: "- [ ] First?", Outcome: "answered", Summary: "choose blue"}}, "pending", false},
		{"heading mentioned in earlier section", false, "## What\n\nStill to decide, see ## Open Questions and ## Answer Notes.\n\n", "- [ ] First?\n- [ ] Second?\n", []QuestionAnswer{{ExpectedLine: "- [ ] First?", Outcome: "answered", Summary: "choose blue"}}, "pending-answers", false},
		{"heading mentioned in earlier section second answer releases", false, "## What\n\nStill to decide, see ## Open Questions and ## Answer Notes.\n\n", "- [x] First? → choose blue\n- [ ] Second?\n", []QuestionAnswer{{ExpectedLine: "- [ ] Second?", Outcome: "answered", Summary: "large"}}, "pending", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			builder := ""
			if test.builder {
				builder = "builder_decided: true\n"
			}
			request := []byte("---\nid: REQ-1\nstatus: pending-answers\n" + builder + "---\n" + test.prefix + "## Open Questions\n\n" + test.questions)
			writeFixture(t, root, "do-work/queue/REQ-1-test.md", request, 0o644)
			answer := &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: test.answers}
			plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: answer}, time.Date(2026, 8, 31, 1, 2, 3, 0, time.UTC))
			if plan.Refusal != nil {
				t.Fatalf("refusal=%#v", plan.Refusal)
			}
			if archived := plan.Mutations[0].DestinationPath == "do-work/archive/REQ-1-test.md"; archived != test.archive {
				t.Fatalf("mutation=%#v, want archived = %t", plan.Mutations[0], test.archive)
			}
			contents := plan.Mutations[0].Contents
			if !bytes.Contains(contents, []byte("status: "+test.wantStatus)) {
				t.Fatalf("contents=%s", contents)
			}
			if !bytes.Contains(contents, []byte("\n## Answer Notes\n")) {
				t.Fatal("dated note section missing")
			}
		})
	}
}

// TestAnswerRefusesHeavyTestingMode pins REQ-570: the heavy-testing answer mode
// is gone, so a manifest still naming it is refused as an unknown mode rather
// than reaching any heavy-specific validation.
func TestAnswerRefusesHeavyTestingMode(t *testing.T) {
	root := t.TempDir()
	requestPath := "do-work/queue/REQ-7-heavy.md"
	question := "- [ ] Run heavy tests; did they exit 0?"
	writeFixture(t, root, requestPath, []byte("---\nid: REQ-7\nstatus: pending-answers\ncommit: 0123456789abcdef\n---\n## Open Questions\n\n"+question+"\n"), 0o644)
	answer := &AnswerManifest{
		RequestPath: requestPath, ExpectedStatus: "pending-answers", Mode: "heavy-testing",
		Answers: []QuestionAnswer{{ExpectedLine: question, Outcome: "confirmed", Summary: "green"}},
	}
	plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: answer}, time.Now())
	if plan.Refusal == nil || plan.Refusal.Code != "ANSWER-MODE-INVALID" {
		t.Fatalf("retired heavy-testing mode refusal = %#v", plan.Refusal)
	}
}

func TestBuildAnswerPlanRefusesArchivedReply(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "do-work/archive/REQ-1-test.md", []byte("---\nid: REQ-1\nstatus: completed\n---\n- [ ] Old?\n"), 0o644)
	plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/archive/REQ-1-test.md", ExpectedStatus: "completed", Mode: "stakeholder", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Old?", Outcome: "answered", Summary: "late"}}}}, time.Now())
	if plan.Refusal == nil || plan.Refusal.Code != "ANSWER-ARCHIVED-READ-ONLY" {
		t.Fatalf("refusal=%#v", plan.Refusal)
	}
}

// TestSummaryContainmentDecidesByMarkdownStructureCondition pins the condition, not a prefix
// list: a one-line summary needs canonical containment exactly when a Markdown reader could
// take it for the document's own structure. Each row names the structural class it stands
// for — the strings are fixtures for that class, never the definition of the accepted set.
func TestSummaryContainmentDecidesByMarkdownStructureCondition(t *testing.T) {
	structuralClasses := []struct {
		class   string
		summary string
	}{
		{"ATX heading", "## injected heading"},
		{"setext heading underline, equals run", "==="},
		{"setext heading underline, single equals", "="},
		{"thematic break, hyphens", "---"},
		{"thematic break, asterisks", "***"},
		{"thematic break, underscores", "___"},
		{"thematic break, spaced asterisks", "* * *"},
		{"thematic break, spaced hyphens", "- - -"},
		{"thematic break, long hyphen run", "-----"},
		{"frontmatter fence, TOML form", "+++"},
		{"fenced code, backticks", "```go"},
		{"fenced code, tildes", "~~~"},
		{"block quote", "> quoted answer"},
		{"bullet list marker, hyphen", "- first option"},
		{"bare bullet list marker, hyphen", "-"},
		{"bare bullet list marker, asterisk", "*"},
		{"bare bullet list marker, plus", "+"},
		{"task list checkbox", "- [ ] a question the board would adopt"},
		{"ordered list marker, period", "1. first option"},
		{"bare ordered list marker, period", "1."},
		{"bare ordered list marker, paren", "1)"},
		{"ordered list marker, multi-digit", "1234."},
		{"HTML block", "<div>"},
		{"link reference definition", "[label]: https://example.test"},
		{"footnote definition", "[^1]: a footnote"},
		{"table row", "| option | cost |"},
		{"table delimiter row", "|---|---|"},
		{"indented code block, spaces", "    four spaces of code"},
		{"indented block, tab", "\ttab-indented"},
		{"directive or admonition fence", ":::note"},
		{"math block fence", "$$"},
	}
	proseClasses := []struct {
		class   string
		summary string
	}{
		{"plain prose", "keep the default"},
		{"prose with an internal hyphen", "use the x-height metric"},
		{"prose opening with a digit", "42 requests remain"},
		{"prose opening with a digit and a later period", "3 files changed. ship it"},
		{"prose carrying a delimiter mid-line", "use --- as the separator"},
		{"prose carrying backticks mid-line", "run `go test` first"},
		{"prose whose first word carries a special character", "don't fence it in"},
		{"non-ASCII prose", "Überschrift bleibt"},
	}
	for _, structural := range structuralClasses {
		t.Run("structural/"+structural.class, func(t *testing.T) {
			if !summaryRequiresContainment(structural.summary) {
				t.Fatalf("%s accepted inline: %q", structural.class, structural.summary)
			}
		})
	}
	for _, prose := range proseClasses {
		t.Run("prose/"+prose.class, func(t *testing.T) {
			if summaryRequiresContainment(prose.summary) {
				t.Fatalf("%s forced into containment: %q", prose.class, prose.summary)
			}
		})
	}
}

// TestBuildAnswerPlanCarriesStructuralSummaryContainedAndProseInline proves the condition at
// the caller seam for a class the earlier prefix list missed, and that neither branch loses a
// byte: the structural summary lands contained and verbatim, the prose summary lands inline.
func TestBuildAnswerPlanCarriesStructuralSummaryContainedAndProseInline(t *testing.T) {
	t.Run("thematic break refuses an inline summary", func(t *testing.T) {
		root := t.TempDir()
		writeFixture(t, root, "do-work/queue/REQ-1-test.md", []byte("---\nid: REQ-1\nstatus: pending-answers\n---\n## Open Questions\n\n- [ ] Choice?\n"), 0o644)
		plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Choice?", Outcome: "answered", Summary: "***"}}}}, time.Now())
		if plan.Refusal == nil || plan.Refusal.Code != "ANSWER-RAW-PAYLOAD-REQUIRED" {
			t.Fatalf("thematic-break summary accepted inline: %#v", plan.Refusal)
		}
	})

	t.Run("thematic break lands contained and lossless", func(t *testing.T) {
		root := t.TempDir()
		writeFixture(t, root, "do-work/queue/REQ-1-test.md", []byte("---\nid: REQ-1\nstatus: pending-answers\n---\n## Open Questions\n\n- [ ] Choice?\n"), 0o644)
		writeFixture(t, root, "payload/thematic-break", []byte("***"), 0o644)
		plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Choice?", Outcome: "answered", Summary: "***", RawAnswer: &PayloadFile{SourcePath: "payload/thematic-break"}}}}}, time.Now())
		if plan.Refusal != nil {
			t.Fatalf("matching raw payload refused: %#v", plan.Refusal)
		}
		contents := plan.Mutations[0].Contents
		if !bytes.Contains(contents, []byte("→ See contained answer note")) {
			t.Fatalf("structural summary not replaced by the contained label: %s", contents)
		}
		if bytes.Contains(contents, []byte("→ ***")) || !bytes.Contains(contents, []byte("> ***")) {
			t.Fatalf("thematic break not safely contained: %s", contents)
		}
	})

	t.Run("prose stays inline and verbatim", func(t *testing.T) {
		root := t.TempDir()
		writeFixture(t, root, "do-work/queue/REQ-1-test.md", []byte("---\nid: REQ-1\nstatus: pending-answers\n---\n## Open Questions\n\n- [ ] Choice?\n"), 0o644)
		summary := "use the x-height metric, not --- as a separator"
		plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{RequestPath: "do-work/queue/REQ-1-test.md", ExpectedStatus: "pending-answers", Mode: "clarify", Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Choice?", Outcome: "answered", Summary: summary}}}}, time.Now())
		if plan.Refusal != nil {
			t.Fatalf("plain prose summary refused: %#v", plan.Refusal)
		}
		if !bytes.Contains(plan.Mutations[0].Contents, []byte("→ "+summary)) {
			t.Fatalf("prose summary not written inline verbatim: %s", plan.Mutations[0].Contents)
		}
	})
}

// clarifyRequestFixturePath is the queue path every resolved-disposition case below answers
// against; the cases differ only in what an earlier round left on the question lines.
const clarifyRequestFixturePath = "do-work/queue/REQ-1-test.md"

func writeClarifyFixture(t *testing.T, root string, builderDecided bool, questionSection string) {
	t.Helper()
	builderMarker := ""
	if builderDecided {
		builderMarker = "builder_decided: true\n"
	}
	writeFixture(t, root, clarifyRequestFixturePath, []byte("---\nid: REQ-1\nstatus: pending-answers\n"+builderMarker+"---\n## Open Questions\n\n"+questionSection), 0o644)
}

// buildClarifyRound answers one clarify round against the current fixture bytes. Chaining two
// rounds through the writer keeps the earlier round's resolved line exactly as production
// composes it instead of a hand-authored imitation of it.
func buildClarifyRound(t *testing.T, root string, answers ...QuestionAnswer) PublicationPlan {
	t.Helper()
	plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{
		RequestPath: clarifyRequestFixturePath, ExpectedStatus: "pending-answers", Mode: "clarify", Answers: answers,
	}}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
	if plan.Refusal != nil {
		t.Fatalf("clarify round refused: %#v", plan.Refusal)
	}
	return plan
}

// rewriteFixtureWithCarriageReturns republishes the current fixture with CRLF line endings, so
// a case can exercise the format whose trailing carriage return the readers trim.
func rewriteFixtureWithCarriageReturns(t *testing.T, root string) {
	t.Helper()
	current, readError := os.ReadFile(filepath.Join(root, filepath.FromSlash(clarifyRequestFixturePath)))
	if readError != nil {
		t.Fatalf("fixture unreadable: %v", readError)
	}
	writeFixture(t, root, clarifyRequestFixturePath, bytes.ReplaceAll(current, []byte("\n"), []byte("\r\n")), 0o644)
}

// requireClarifyStatus checks the status a round would publish together with the two effects
// that status decides: a terminal status stamps completed_at and moves the REQ into the
// archive, a non-terminal one leaves it in the queue with no completion timestamp.
func requireClarifyStatus(t *testing.T, plan PublicationPlan, wantStatus string) {
	t.Helper()
	mutation := plan.Mutations[0]
	// A CRLF document publishes CRLF frontmatter, so the status line is matched against
	// line-ending-normalized bytes; every other assertion here is ending-independent.
	normalized := bytes.ReplaceAll(mutation.Contents, []byte("\r\n"), []byte("\n"))
	if !bytes.Contains(normalized, []byte("status: "+wantStatus+"\n")) {
		t.Fatalf("want status %q, published document = %s", wantStatus, mutation.Contents)
	}
	terminal := wantStatus == "cancelled" || wantStatus == "completed"
	if terminal != bytes.Contains(mutation.Contents, []byte("completed_at:")) {
		t.Fatalf("completed_at presence does not match status %q: %s", wantStatus, mutation.Contents)
	}
	if terminal != (mutation.Kind == MutationMove) || terminal != strings.HasPrefix(mutation.DestinationPath, "do-work/archive/") {
		t.Fatalf("archive disposition does not match status %q: %#v", wantStatus, mutation)
	}
}

// TestBuildAnswerPlanRefusesDispositionForgedByAnswerText is REQ-528's lock-in. An answer
// summary is user text and lands immediately after the " → " separator the writer appended, so
// a summary reading "keep it → Discarded: not really" puts the marker bytes on a line whose
// question was answered, not discarded. Matching the marker anywhere on the line turns that
// text into a terminal status and archives the REQ; only the writer's own position counts.
func TestBuildAnswerPlanRefusesDispositionForgedByAnswerText(t *testing.T) {
	t.Run("discarded marker in an answer summary does not cancel the REQ", func(t *testing.T) {
		root := t.TempDir()
		writeClarifyFixture(t, root, false, "- [ ] Keep the flag?\n- [ ] Drop the table?\n")
		firstRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Keep the flag?", Outcome: "answered", Summary: "keep it → Discarded: not really"})
		writeFixture(t, root, clarifyRequestFixturePath, firstRound.Mutations[0].Contents, 0o644)
		secondRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Drop the table?", Outcome: "discarded", Summary: "not needed"})
		requireClarifyStatus(t, secondRound, "pending")
	})

	t.Run("confirmed marker in an answer summary does not complete the REQ", func(t *testing.T) {
		root := t.TempDir()
		writeClarifyFixture(t, root, true, "- [ ] Keep the flag?\n- [ ] Drop the table?\n")
		firstRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Keep the flag?", Outcome: "answered", Summary: "keep it → Confirmed: not really"})
		writeFixture(t, root, clarifyRequestFixturePath, firstRound.Mutations[0].Contents, 0o644)
		secondRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Drop the table?", Outcome: "confirmed", Summary: "use the default"})
		requireClarifyStatus(t, secondRound, "pending")
	})
}

// TestBuildAnswerPlanKeepsGenuineMultiRoundDispositionsTerminal is the other half of the same
// contract: a genuinely uniform disposition spread over two rounds must still reach its
// terminal status, so the position fix cannot be a blanket refusal of prior-round lines.
func TestBuildAnswerPlanKeepsGenuineMultiRoundDispositionsTerminal(t *testing.T) {
	t.Run("every question discarded across two rounds still cancels", func(t *testing.T) {
		root := t.TempDir()
		writeClarifyFixture(t, root, false, "- [ ] Keep the flag?\n- [ ] Drop the table?\n")
		firstRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Keep the flag?", Outcome: "discarded", Summary: "the flag is gone"})
		writeFixture(t, root, clarifyRequestFixturePath, firstRound.Mutations[0].Contents, 0o644)
		secondRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Drop the table?", Outcome: "discarded", Summary: "not needed"})
		requireClarifyStatus(t, secondRound, "cancelled")
	})

	t.Run("every question confirmed across two rounds still completes", func(t *testing.T) {
		root := t.TempDir()
		writeClarifyFixture(t, root, true, "- [ ] Keep the flag?\n- [ ] Drop the table?\n")
		firstRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Keep the flag?", Outcome: "confirmed", Summary: "keep it"})
		writeFixture(t, root, clarifyRequestFixturePath, firstRound.Mutations[0].Contents, 0o644)
		secondRound := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Drop the table?", Outcome: "confirmed", Summary: "use the default"})
		requireClarifyStatus(t, secondRound, "completed")
	})
}

// TestBuildAnswerPlanJudgesPriorRoundResolvedLinesAtTheWriterPosition covers the lines this
// invocation did not write. A question resolved in an earlier round is already "- [x]" in the
// body, and clarify's own contract has humans editing these files, so the line can carry
// anything. Each row supplies one prior line and discards the one remaining question, which
// makes the published status the whole verdict for that line.
func TestBuildAnswerPlanJudgesPriorRoundResolvedLinesAtTheWriterPosition(t *testing.T) {
	tests := []struct {
		name       string
		priorLine  string
		wantStatus string
		carriage   bool
	}{
		{"disposition at the writer position is the real one", "- [x] Keep the flag? → Discarded: not needed", "cancelled", false},
		{"summary merely mentioning the marker is not a disposition", "- [x] Keep the flag? → keep it → Discarded: not really", "pending", false},
		{"answered line carries no disposition at all", "- [x] Keep the flag? → keep it", "pending", false},
		{"resolved line carrying no separator leaves no position to read", "- [x] Keep the flag?", "pending", false},
		{"question text carrying the separator leaves no identifiable position", "- [x] Cancel → Discarded: yes? → Discarded: not needed", "pending", false},
		{"CRLF document still reads the disposition at the writer position", "- [x] Keep the flag? → Discarded: not needed", "cancelled", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeClarifyFixture(t, root, false, test.priorLine+"\n- [ ] Drop the table?\n")
			if test.carriage {
				rewriteFixtureWithCarriageReturns(t, root)
			}
			round := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Drop the table?", Outcome: "discarded", Summary: "not needed"})
			requireClarifyStatus(t, round, test.wantStatus)
		})
	}
}

// TestBuildAnswerPlanRefusesAnAnsweredSummaryOpeningWithADispositionLabel closes the half of
// REQ-528 the position anchor cannot reach. An answered summary lands at exactly the position
// the writer would place "Confirmed: " or "Discarded: ", and the published line records nothing
// about which of the two wrote those bytes — so a summary that opens with a disposition label
// is a disposition as far as every later reader is concerned, and a following round that
// discards the last open question cancels and archives the REQ. Position anchoring cannot
// separate them; only the write side can, by refusing the collision it would create.
func TestBuildAnswerPlanRefusesAnAnsweredSummaryOpeningWithADispositionLabel(t *testing.T) {
	for _, labelPrefix := range []string{discardedLabelPrefix, confirmedLabelPrefix} {
		t.Run("answered summary opening with "+strconv.Quote(labelPrefix), func(t *testing.T) {
			root := t.TempDir()
			writeClarifyFixture(t, root, true, "- [ ] Keep the flag?\n- [ ] Drop the table?\n")
			plan := BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, Answer: &AnswerManifest{
				RequestPath: clarifyRequestFixturePath, ExpectedStatus: "pending-answers", Mode: "clarify",
				Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Keep the flag?", Outcome: "answered", Summary: labelPrefix + "not really"}},
			}}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
			if plan.Refusal == nil || plan.Refusal.Code != "ANSWER-SUMMARY-INVALID" {
				t.Fatalf("forgeable answered summary accepted: refusal=%#v", plan.Refusal)
			}
			if !strings.Contains(plan.Refusal.Reason, strconv.Quote(labelPrefix)) {
				t.Fatalf("refusal reason does not name the label it rejected: %q", plan.Refusal.Reason)
			}
			if len(plan.Mutations) != 0 {
				t.Fatalf("refused plan still carries mutations: %#v", plan.Mutations)
			}
		})
	}

	// The guard is keyed on the one combination that can forge a verdict, not on the words: with
	// the outcome carrying the disposition, the writer's own label already occupies the position
	// and the summary behind it cannot change what any reader attributes to the line.
	t.Run("the same label inside a discarded summary stays legal and still cancels", func(t *testing.T) {
		root := t.TempDir()
		writeClarifyFixture(t, root, false, "- [ ] Keep the flag?\n")
		round := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Keep the flag?", Outcome: "discarded", Summary: confirmedLabelPrefix + "keep the flag"})
		if !bytes.Contains(round.Mutations[0].Contents, []byte(resolvedQuestionSeparator+discardedLabelPrefix+confirmedLabelPrefix+"keep the flag")) {
			t.Fatalf("discarded summary not written verbatim behind the writer's label: %s", round.Mutations[0].Contents)
		}
		requireClarifyStatus(t, round, "cancelled")
	})
}

// A user who discards every question expects a cancelled request. When an earlier answer holds
// the "A → B" style, its line cannot be read as a discard and the request goes back to the queue.
// The result must say so, or work nobody wants is built without notice.
func TestAnswerReportsTheDerivedStatusAndPlace(t *testing.T) {
	for _, test := range []struct{ name, priorSummary, want string }{
		{"readable discard", "not needed", "REQ-1 is cancelled at do-work/archive/REQ-1-test.md"},
		{"unreadable discard", "superseded by A → B", "REQ-1 is pending at do-work/queue/REQ-1-test.md"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := initializedGitRepository(t)
			writeClarifyFixture(t, root, false, "- [x] Keep the flag?"+resolvedQuestionSeparator+discardedLabelPrefix+test.priorSummary+"\n- [ ] Drop the table?\n")
			runGitFixture(t, root, "add", ".")
			runGitFixture(t, root, "commit", "-qm", "request")
			plan := buildClarifyRound(t, root, QuestionAnswer{ExpectedLine: "- [ ] Drop the table?", Outcome: "discarded", Summary: "not needed"})
			result := ApplyPlan(t.Context(), plan, false, false)
			if result.Outcome != resultmodel.OutcomeSuccess || !slices.Contains(result.Findings[0].Evidence, "publication transaction applied; "+test.want) {
				t.Fatalf("result = %#v, want evidence %q", result.Findings, test.want)
			}
		})
	}
}

const clarifyClosureRequestPath = "do-work/queue/REQ-2-follow-up.md"

// seedClarifyClosureLinkFixture commits a clarify REQ-2 whose answer finishes it and closes
// its active UR-1, plus a tracked docs/notes.md that links both records. It returns the root
// and the seed commit.
func seedClarifyClosureLinkFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	runGitFixture(t, root, "init", "-q")
	runGitFixture(t, root, "config", "user.name", "Test")
	runGitFixture(t, root, "config", "user.email", "test@example.com")
	writeFixture(t, root, clarifyClosureRequestPath, []byte("---\nid: REQ-2\nstatus: pending-answers\nuser_request: UR-1\nbuilder_decided: true\n---\n## Open Questions\n\n- [ ] Keep default?\n"), 0o644)
	writeFixture(t, root, "do-work/user-requests/UR-1/input.md", []byte("---\nid: UR-1\n---\nraw input\n"), 0o644)
	notes := "# Notes\n\n- [UR-1](../do-work/user-requests/UR-1/input.md)\n- [REQ-2](../do-work/queue/REQ-2-follow-up.md#open-questions)\n"
	writeFixture(t, root, "docs/notes.md", []byte(notes), 0o644)
	runGitFixture(t, root, "add", ".")
	runGitFixture(t, root, "commit", "-qm", "seed")
	return root, runGitOutputFixture(t, root, "rev-parse", "HEAD")
}

func clarifyClosureAnswerPlan(root string) PublicationPlan {
	return BuildAnswerPlan(root, Manifest{Operation: OperationAnswer, CommitMessage: "answer REQ-2", Answer: &AnswerManifest{
		RequestPath: clarifyClosureRequestPath, ExpectedStatus: "pending-answers", Mode: "clarify",
		Answers: []QuestionAnswer{{ExpectedLine: "- [ ] Keep default?", Outcome: "confirmed", Summary: "keep default"}},
	}}, time.Date(2026, 9, 1, 1, 2, 3, 0, time.UTC))
}

// Pins REQ-785 review F1: a clarify answer that archived the last REQ and closed its UR
// moved both records without the link rewriter, so a tracked document outside do-work/
// kept dead links to do-work/queue/ and do-work/user-requests/.
func TestClarifyAnswerClosingURRewritesLinksToMovedRecords(t *testing.T) {
	root, seedCommit := seedClarifyClosureLinkFixture(t)
	plan := clarifyClosureAnswerPlan(root)
	if plan.Refusal != nil {
		t.Fatalf("plan refusal = %#v", plan.Refusal)
	}
	foundReplace := false
	for _, mutation := range plan.Mutations {
		if mutation.Path == "docs/notes.md" && mutation.Kind == MutationReplace {
			foundReplace = true
		}
	}
	if !foundReplace {
		t.Fatalf("answer plan holds no replace mutation for docs/notes.md: %#v", plan.Mutations)
	}
	result := ApplyPlan(t.Context(), plan, false, true)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("apply result = %#v", result)
	}
	if want := "publication transaction applied; REQ-2 is completed at do-work/archive/UR-1/REQ-2-follow-up.md; UR-1 is closed"; !slices.Contains(result.Findings[0].Evidence, want) {
		t.Errorf("evidence = %q, want %q", result.Findings[0].Evidence, want)
	}
	if parent := runGitOutputFixture(t, root, "rev-parse", "HEAD^"); parent != seedCommit {
		t.Fatalf("answer made more than one commit: HEAD^ = %s, seed = %s", parent, seedCommit)
	}
	committed := " " + strings.Join(strings.Fields(runGitOutputFixture(t, root, "show", "--name-only", "--format=", "HEAD")), " ") + " "
	for _, path := range []string{"do-work/archive/UR-1/REQ-2-follow-up.md", "do-work/archive/UR-1/input.md", "docs/notes.md"} {
		if !strings.Contains(committed, " "+path+" ") {
			t.Errorf("answer commit does not carry %s; it carries%s", path, committed)
		}
	}
	notes, err := os.ReadFile(filepath.Join(root, "docs/notes.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "# Notes\n\n- [UR-1](../do-work/archive/UR-1/input.md)\n- [REQ-2](../do-work/archive/UR-1/REQ-2-follow-up.md#open-questions)\n"; string(notes) != want {
		t.Errorf("notes = %q, want %q", notes, want)
	}
}

// Control for the clarify rewrite: a linking document with uncommitted edits cannot be
// rewritten safely, so the answer refuses LINK-REWRITE-BLOCKED naming it and changes
// nothing, instead of shipping the move with a dead link.
func TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty(t *testing.T) {
	root, seedCommit := seedClarifyClosureLinkFixture(t)
	notesPath := filepath.Join(root, "docs/notes.md")
	committedNotes, err := os.ReadFile(notesPath)
	if err != nil {
		t.Fatal(err)
	}
	dirtyNotes := append(committedNotes, "- An uncommitted note.\n"...)
	if err := os.WriteFile(notesPath, dirtyNotes, 0o644); err != nil {
		t.Fatal(err)
	}
	result := ApplyPlan(t.Context(), clarifyClosureAnswerPlan(root), false, true)
	if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) == 0 || result.Findings[0].Code != "LINK-REWRITE-BLOCKED" {
		t.Fatalf("dirty linking document result = %#v", result)
	}
	if !slices.Contains(result.Findings[0].AffectedPaths, "docs/notes.md") {
		t.Fatalf("refusal names %v, want docs/notes.md", result.Findings[0].AffectedPaths)
	}
	evidence := strings.Join(result.Findings[0].Evidence, "\n")
	if strings.Contains(evidence, "transition") {
		t.Fatalf("refusal evidence %q names \"transition\", a command the caller does not have", evidence)
	}
	if head := runGitOutputFixture(t, root, "rev-parse", "HEAD"); head != seedCommit {
		t.Fatalf("refused answer moved HEAD to %s", head)
	}
	for _, path := range []string{clarifyClosureRequestPath, "do-work/user-requests/UR-1/input.md"} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(path))); err != nil {
			t.Errorf("refused answer moved %s: %v", path, err)
		}
	}
	if got, err := os.ReadFile(notesPath); err != nil || !bytes.Equal(got, dirtyNotes) {
		t.Fatalf("refused answer changed the dirty document: %v %q", err, got)
	}
}
