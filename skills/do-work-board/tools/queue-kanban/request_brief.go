package main

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// requestBriefMaxRunes keeps a card's summary, question or answer to a few lines.
// The drawer shows the whole text.
const requestBriefMaxRunes = 280

// generatedOpenQuestion is the first unanswered question of a REQ, as plain
// text. OpenCount says how many are unanswered, so a card never hides the rest.
type generatedOpenQuestion struct {
	QuestionText      string `json:"questionText"`
	RecommendedAnswer string `json:"recommendedAnswer,omitempty"`
	OpenCount         int    `json:"openCount"`
}

// recordBrief is what a view can say about a REQ or a UR without its whole body.
type recordBrief struct {
	SummaryText  string
	OpenQuestion *generatedOpenQuestion
}

// The section, in lower case, whose first paragraph is the summary of a record.
const (
	requestSummarySection     = "what"
	userRequestSummarySection = "summary"
)

// renderBodyWithBrief is renderMarkdownBodyToHtml plus the brief, from one parse:
// a queue holds hundreds of bodies and the live page reads them all again.
func renderBodyWithBrief(bodyMarkdown, summarySection string) (string, recordBrief, error) {
	if bodyMarkdown == "" {
		return "", recordBrief{}, nil
	}
	bodySource := []byte(insertQuestionOptionHardBreaks(bodyMarkdown))
	bodyRoot := markdownToHtmlRenderer.Parser().Parse(text.NewReader(bodySource))
	var htmlBuffer bytes.Buffer
	if renderError := markdownToHtmlRenderer.Renderer().Render(&htmlBuffer, bodySource, bodyRoot); renderError != nil {
		return "", recordBrief{}, renderError
	}
	return htmlBuffer.String(), readRecordBrief(bodySource, bodyRoot, summarySection), nil
}

// readRecordBrief walks the parsed Markdown, never the raw lines, so a heading
// or a checkbox inside a code fence is not taken for the real one.
func readRecordBrief(bodySource []byte, bodyRoot ast.Node, summarySection string) recordBrief {
	var brief recordBrief
	sectionTitle := ""
	for block := bodyRoot.FirstChild(); block != nil; block = block.NextSibling() {
		if heading, isHeading := block.(*ast.Heading); isHeading {
			if heading.Level <= 2 {
				sectionTitle = strings.ToLower(strings.Join(plainTextLines(bodySource, heading), " "))
			}
			continue
		}
		switch sectionTitle {
		case summarySection:
			if block.Kind() == ast.KindParagraph && brief.SummaryText == "" {
				brief.SummaryText = cutAtWordEnd(strings.Join(plainTextLines(bodySource, block), " "))
			}
		case "open questions":
			for item := block.FirstChild(); block.Kind() == ast.KindList && item != nil; item = item.NextSibling() {
				if !isUntickedCheckboxItem(item) {
					continue
				}
				if brief.OpenQuestion == nil {
					brief.OpenQuestion = readOpenQuestion(bodySource, item)
				}
				brief.OpenQuestion.OpenCount++
			}
		}
	}
	return brief
}

// isUntickedCheckboxItem accepts `- [ ]` only. `- [~]` (left to the builder) is
// no checkbox to the parser, so it is skipped like an answered `- [x]`.
func isUntickedCheckboxItem(item ast.Node) bool {
	if item.FirstChild() == nil {
		return false
	}
	checkBox, isCheckBox := item.FirstChild().FirstChild().(*extensionast.TaskCheckBox)
	return isCheckBox && !checkBox.IsChecked
}

func readOpenQuestion(bodySource []byte, item ast.Node) *generatedOpenQuestion {
	question := &generatedOpenQuestion{}
	var questionLines []string
	questionEnded := false
	for _, line := range plainTextLines(bodySource, item) {
		optionPrefix := ""
		for _, candidatePrefix := range questionOptionLinePrefixes {
			if strings.HasPrefix(line, candidatePrefix) {
				optionPrefix = candidatePrefix
			}
		}
		questionEnded = questionEnded || optionPrefix != ""
		if !questionEnded {
			questionLines = append(questionLines, line)
		}
		if optionPrefix == "Recommended:" && question.RecommendedAnswer == "" {
			question.RecommendedAnswer = cutAtWordEnd(strings.TrimSpace(strings.TrimPrefix(line, optionPrefix)))
		}
	}
	question.QuestionText = cutAtWordEnd(strings.Join(questionLines, " "))
	return question
}

var (
	htmlLineEnd = regexp.MustCompile(`</?(?:p|ul|ol|li|br|blockquote|pre)\b[^>]*>`)
	htmlTag     = regexp.MustCompile(`<[^>]*>`)
)

// plainTextLines is a node's rendered text without marks, one entry for each
// paragraph, list item or hard break. It reads the drawer's own renderer, which
// already resolves escapes, entities and links. Raw HTML never gets through it.
func plainTextLines(bodySource []byte, node ast.Node) []string {
	var renderedHtml bytes.Buffer
	if renderError := markdownToHtmlRenderer.Renderer().Render(&renderedHtml, bodySource, node); renderError != nil {
		return nil
	}
	oneLineHtml := strings.ReplaceAll(renderedHtml.String(), "\n", " ")
	var textLines []string
	for _, htmlLine := range strings.Split(htmlLineEnd.ReplaceAllString(oneLineHtml, "\n"), "\n") {
		plainLine := html.UnescapeString(htmlTag.ReplaceAllString(htmlLine, ""))
		if plainLine = strings.Join(strings.Fields(plainLine), " "); plainLine != "" {
			textLines = append(textLines, plainLine)
		}
	}
	return textLines
}

func cutAtWordEnd(fullText string) string {
	if utf8.RuneCountInString(fullText) <= requestBriefMaxRunes {
		return fullText
	}
	shortText := string([]rune(fullText)[:requestBriefMaxRunes])
	if lastSpace := strings.LastIndex(shortText, " "); lastSpace > 0 {
		shortText = shortText[:lastSpace]
	}
	return strings.TrimRight(shortText, " ,;:.-") + "…"
}
