package requestmodel

import "strings"

// CanonicalSectionOrder is the one order of lifecycle sections in a REQ body.
// `advance` refuses a section that appears before an earlier one is written,
// and `req append-section` inserts by it, so both read this list. Sections not
// named here (Why, Constraints, Timing, Decisions and the rest) are free text
// and never order anything.
var CanonicalSectionOrder = []string{
	"What", "Red-Green Proof", "AI Execution State (P-A-U Loop)", "Triage", "Plan",
	"Exploration", "Scope", "Pre-Flight", "Implementation Summary", "Qualification",
	"Testing", "Review", "Lessons Learned", "Orientation",
}

// FreeTextSections are the other sections the work instructions tell an agent to
// append to an active REQ. They follow the lifecycle section being worked on and
// order nothing, so `req append-section` writes them at the end of what is there.
var FreeTextSections = []string{
	"Open Questions", "Required Lessons — Dropped for Budget", "Decisions", "Remediation", "Discovered Tasks",
	"Heavy Verification Plan", "Heavy Verification Result", "Blocked",
}

// SectionsAfter returns the canonical section names that follow sectionName,
// or nothing when sectionName is last or not canonical.
func SectionsAfter(sectionName string) []string {
	for index, candidate := range CanonicalSectionOrder {
		if candidate == sectionName {
			return append([]string(nil), CanonicalSectionOrder[index+1:]...)
		}
	}
	return nil
}

// VisibleSection identifies an unquoted level-two section in original body bytes.
// End excludes an unclosed fenced/comment region so destructive writers retain it.
// HeadingIndent counts the zero to three spaces before the heading's "##". Every
// generated writer emits its heading at column 0, so a writer that removes,
// replaces, or counts a section by name must skip one with a nonzero indent: an
// indented heading is a section boundary, but its bytes are the user's text.
type VisibleSection struct {
	Name          string
	Start         int
	End           int
	HeadingIndent int
}

// VisibleSections discovers sections without normalizing line endings or offsets.
// It shares the timing writer's conservative dialect-fence rule: enclosing runs
// of punctuation hide their contents, while headings and thematic breaks do not.
// A heading or fence counts only after CommonMark's block indent (see
// blockIndentContent). On a line that starts outside a comment, a fence opener is
// decided before any comment scan, because the rest of that line is its info
// string, and a "<!--" inside an inline code span on the same line is literal.
func VisibleSections(body []byte) []VisibleSection {
	lines := strings.SplitAfter(string(body), "\n")
	sections := []VisibleSection{}
	openCharacter, openLength, hiddenStart := byte(0), 0, -1
	inComment := false
	offset := 0
	for _, rawLine := range lines {
		start := offset
		offset += len(rawLine)
		line := strings.TrimSuffix(rawLine, "\n")
		character, length := leadingPunctuationRun(line)
		if openLength > 0 {
			if character == openCharacter && length >= openLength {
				openCharacter, openLength, hiddenStart = 0, 0, -1
			}
			continue
		}
		startedInComment := inComment
		if !startedInComment && length >= 3 && isEnclosingFenceCharacter(character) {
			openCharacter, openLength, hiddenStart = character, length, start
			continue
		}
		remainder := line
		for {
			if inComment {
				end := strings.Index(remainder, "-->")
				if end < 0 {
					break
				}
				remainder = remainder[end+3:]
				inComment, hiddenStart = false, -1
			}
			begin := commentOpenerIndex(remainder)
			if begin < 0 {
				break
			}
			inComment, hiddenStart = true, start
			remainder = remainder[begin+4:]
		}
		if startedInComment {
			continue
		}
		// Inline comments do not hide a heading's visible prefix. Keep its raw
		// name so boundary recognition does not broaden generated-section ownership.
		content, isBlockStart := blockIndentContent(line)
		if !isBlockStart {
			continue
		}
		if name, found := strings.CutPrefix(content, "## "); found {
			name = strings.TrimRight(name, " \t\r")
			if name == "" {
				continue
			}
			if len(sections) > 0 {
				sections[len(sections)-1].End = start
			}
			sections = append(sections, VisibleSection{Name: name, Start: start, End: len(body), HeadingIndent: len(line) - len(content)})
		}
	}
	if hiddenStart >= 0 && len(sections) > 0 {
		sections[len(sections)-1].End = hiddenStart
	}
	return sections
}

// FindSection returns the first visible section with this name whose heading starts at column 0.
// An indented heading ends the section above it but is the user's text.
func FindSection(body []byte, sectionName string) (VisibleSection, bool) {
	for _, section := range VisibleSections(body) {
		if section.Name == sectionName && section.HeadingIndent == 0 {
			return section, true
		}
	}
	return VisibleSection{}, false
}

// leadingPunctuationRun returns the ASCII punctuation mark a line opens with and
// how many times it repeats. The mark counts only inside CommonMark's block
// indent (see blockIndentContent); deeper indentation is code, so it opens or
// closes no fence.
func leadingPunctuationRun(line string) (byte, int) {
	content, isBlockStart := blockIndentContent(strings.TrimRight(line, " \t\r"))
	if !isBlockStart || content == "" || !IsMarkdownBlockPunctuation(content[0]) {
		return 0, 0
	}
	runLength := 0
	for runLength < len(content) && content[runLength] == content[0] {
		runLength++
	}
	return content[0], runLength
}

// blockIndentContent strips CommonMark's block indent: zero to three spaces.
// A tab anywhere in the indentation, or a fourth space, makes the line indented
// code, so it reports false and nothing on it can open a heading or a fence. The
// indent is measured before anything is trimmed, because the indent itself is
// the structure being tested.
func blockIndentContent(line string) (string, bool) {
	spaces := 0
	for spaces < len(line) && line[spaces] == ' ' {
		spaces++
	}
	if spaces > 3 || spaces < len(line) && line[spaces] == '\t' {
		return "", false
	}
	return line[spaces:], true
}

// commentOpenerIndex finds the first "<!--" outside an inline code span. A run of
// n backticks opens a span that closes at the next run of exactly n backticks on
// the same text, and everything between is literal. A run with no closer is
// literal text itself, so a "<!--" after it still opens a comment. It returns -1
// when no opener is visible.
func commentOpenerIndex(text string) int {
	for index := 0; index < len(text); {
		if strings.HasPrefix(text[index:], "<!--") {
			return index
		}
		if text[index] != '`' {
			index++
			continue
		}
		runLength := backtickRunLength(text, index)
		index += runLength
		for search := index; search < len(text); {
			if text[search] != '`' {
				search++
				continue
			}
			closeLength := backtickRunLength(text, search)
			if closeLength == runLength {
				index = search + closeLength
				break
			}
			search += closeLength
		}
	}
	return -1
}

func backtickRunLength(text string, start int) int {
	end := start
	for end < len(text) && text[end] == '`' {
		end++
	}
	return end - start
}

// IsMarkdownBlockPunctuation is CommonMark's own ASCII punctuation class, taken
// wholesale rather than narrowed to the marks today's fence syntax happens to
// use. The narrower set would be an enumeration to revisit whenever a dialect
// adds a construct, which is exactly how a fence-blind classifier reopens.
func IsMarkdownBlockPunctuation(value byte) bool {
	return value >= '!' && value <= '/' ||
		value >= ':' && value <= '@' ||
		value >= '[' && value <= '`' ||
		value >= '{' && value <= '~'
}

// isEnclosingFenceCharacter excludes the marks CommonMark defines as line
// constructs that never enclose anything: thematic breaks use "-", "_" and "*",
// setext underlines use "-" and "=", and "#" opens an ATX heading. Treating
// those as fences would let the unpaired "---" a request carries above its
// source line swallow the rest of the document, or an ordinary "### " heading
// swallow the request's own Timing section, so that section could never be
// found again. The exclusion is by construct, not by run length: no run of "#"
// encloses anything, since seven or more open nothing at all.
func isEnclosingFenceCharacter(value byte) bool {
	if value == 0 || !IsMarkdownBlockPunctuation(value) {
		return false
	}
	return value != '-' && value != '_' && value != '*' && value != '=' && value != '#'
}
