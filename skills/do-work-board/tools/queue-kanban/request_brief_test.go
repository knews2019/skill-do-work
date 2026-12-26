package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// requestBriefPayload reads the two brief fields back out of the shipped JSON,
// so a field that is renamed or dropped on the wire fails here.
type requestBriefPayload struct {
	SummaryText  string `json:"summaryText"`
	OpenQuestion *struct {
		QuestionText      string `json:"questionText"`
		RecommendedAnswer string `json:"recommendedAnswer"`
		OpenCount         int    `json:"openCount"`
	} `json:"openQuestion"`
}

func requestBriefPayloadFor(t *testing.T, bodyMarkdown string) (requestBriefPayload, string) {
	t.Helper()
	board := &Board{
		GeneratedAt: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
		AllRequests: []*RequestTicket{{RequestId: "REQ-1", Title: "Brief", Status: "pending-answers", BodyMarkdown: bodyMarkdown}},
	}
	boardData, buildError := buildGeneratedBoardData(board)
	if buildError != nil {
		t.Fatal(buildError)
	}
	requestJson, encodeError := json.Marshal(boardData.Requests["REQ-1"])
	if encodeError != nil {
		t.Fatal(encodeError)
	}
	var brief requestBriefPayload
	if decodeError := json.Unmarshal(requestJson, &brief); decodeError != nil {
		t.Fatal(decodeError)
	}
	return brief, string(requestJson)
}

// Pins: a card printed Markdown marks, a later paragraph, or half a word.
func TestRequestBriefSummaryIsTheFirstWhatParagraphAsPlainText(t *testing.T) {
	longParagraph := strings.Repeat("wording ", 60)
	for caseName, briefCase := range map[string]struct{ body, want string }{
		"marks and soft wraps": {
			"# Title\n\nIntro.\n\n## What\n\nKeep `a<b>` **bold**, [a link](https://x.test) &amp; 2 \\* 3\nwrapped.\n\nSecond paragraph.\n\n## Why\n\nNo.\n",
			"Keep a<b> bold, a link & 2 * 3 wrapped.",
		},
		"list before the paragraph": {"## What\n\n- item\n\nThe paragraph.\n", "The paragraph."},
		"no What section":           {"# Title\n\nOnly an intro.\n", ""},
		"empty What section":        {"## What\n\n## Why\n\nA reason.\n", ""},
		"heading only in a fence":   {"```\n## What\n\nExample.\n```\n", ""},
	} {
		brief, _ := requestBriefPayloadFor(t, briefCase.body)
		if brief.SummaryText != briefCase.want {
			t.Errorf("%s: summary = %q, want %q", caseName, brief.SummaryText, briefCase.want)
		}
	}

	brief, _ := requestBriefPayloadFor(t, "## What\n\n"+longParagraph+"\n")
	if !strings.HasSuffix(brief.SummaryText, "wording…") || len(brief.SummaryText) > 300 {
		t.Errorf("long summary was not cut at a word end: %q", brief.SummaryText)
	}
}

// Pins: the card asked the user a question that was answered, deferred, or only
// an example in a code fence, or it hid that more questions wait.
func TestRequestBriefQuestionIsTheFirstOpenOne(t *testing.T) {
	brief, _ := requestBriefPayloadFor(t, "Text that names `## Open Questions` first.\n\n"+
		"```\n## Open Questions\n- [ ] Fenced example?\n```\n\n"+
		"- [ ] A plan step, not a question\n\n"+
		"## Open Questions\n\n"+
		"- [x] Answered? → Yes\n  Recommended: yes\n"+
		"- [~] Deferred? → Builder decides\n"+
		"- [ ] Which **colour** wins\n  on the board?\n  Recommended: the `blue` one,\n  because it reads best\n  Value: calm\n  Also: red\n"+
		"- [ ] Second?\n\n"+
		"## AI Execution State\n\n- [ ] **[PLAN]:** not a question\n")
	if brief.OpenQuestion == nil {
		t.Fatal("the open question is missing from the payload")
	}
	if got, want := brief.OpenQuestion.QuestionText, "Which colour wins on the board?"; got != want {
		t.Errorf("question = %q, want %q", got, want)
	}
	if got, want := brief.OpenQuestion.RecommendedAnswer, "the blue one, because it reads best"; got != want {
		t.Errorf("recommended answer = %q, want %q", got, want)
	}
	if brief.OpenQuestion.OpenCount != 2 {
		t.Errorf("open question count = %d, want 2", brief.OpenQuestion.OpenCount)
	}
}

// Pins: a record without a summary or a question got an empty value to draw.
func TestRequestBriefLeavesMissingPartsOut(t *testing.T) {
	_, requestJson := requestBriefPayloadFor(t, "# Title\n\n## Open Questions\n\n- [x] Done? → Yes\n")
	for _, absentField := range []string{"summaryText", "openQuestion"} {
		if strings.Contains(requestJson, absentField) {
			t.Errorf("payload carries %s for a record that has none: %s", absentField, requestJson)
		}
	}
}

// Pins: a track showed Markdown marks as the goal of a user request, or an empty
// line for one without a summary.
func TestUserRequestGoalIsTheFirstSummaryParagraph(t *testing.T) {
	for caseName, goalCase := range map[string]struct{ body, want string }{
		"first paragraph":     {"# Title\n\n## Summary\n\nKeep **both**\nin [view](https://x.test).\n\nMore.\n\n## Extracted Requests\n\nNo.\n", `"goalText":"Keep both in view."`},
		"no Summary section":  {"# Title\n\n## What\n\nNot a goal.\n", ""},
		"heading in a fence":  {"```\n## Summary\n\nExample.\n```\n", ""},
		"no body":             {"", ""},
		"cut like a card one": {"## Summary\n\n" + strings.Repeat("wording ", 60) + "\n", `wording…"`},
	} {
		boardData, buildError := buildGeneratedBoardData(&Board{
			GeneratedAt:  time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
			UserRequests: []*UserRequestTicket{{UserRequestId: "UR-1", Title: "Goal", BodyMarkdown: goalCase.body}},
		})
		if buildError != nil {
			t.Fatal(buildError)
		}
		userRequestJson, encodeError := json.Marshal(boardData.UserRequests["UR-1"])
		if encodeError != nil {
			t.Fatal(encodeError)
		}
		if goalCase.want == "" && strings.Contains(string(userRequestJson), "goalText") {
			t.Errorf("%s: payload carries a goal that the record does not have: %s", caseName, userRequestJson)
		}
		if !strings.Contains(string(userRequestJson), goalCase.want) {
			t.Errorf("%s: payload lacks %s: %s", caseName, goalCase.want, userRequestJson)
		}
	}
}
