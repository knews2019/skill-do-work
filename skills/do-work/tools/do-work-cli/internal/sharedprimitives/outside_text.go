package sharedprimitives

import (
	"fmt"
	"strings"
)

// ValidateOutsideText refuses control bytes other than line feed and tab, a carriage return
// included, in text a person or another program supplied for a record.
func ValidateOutsideText(value string) error {
	for _, character := range []byte(value) {
		if character == 0x7f || character < 0x20 && character != '\n' && character != '\t' {
			return fmt.Errorf("outside text contains unsupported control byte 0x%02x", character)
		}
	}
	return nil
}

// QuoteOutsideLines puts lines in a quoted code fence that is longer than any run of backticks
// inside them, so outside text can never act as Markdown of the record. The caller splits the
// text, and with that decides about line ends and a last empty line. The result has no final
// line end.
func QuoteOutsideLines(lines []string, lineEnding string) string {
	longestRun := 0
	for _, line := range lines {
		currentRun := 0
		for _, character := range []byte(line) {
			if character != '`' {
				currentRun = 0
				continue
			}
			currentRun++
			longestRun = max(longestRun, currentRun)
		}
	}
	fence := strings.Repeat("`", max(3, longestRun+1))
	var quoted strings.Builder
	quoted.WriteString("> " + fence + lineEnding)
	for _, line := range lines {
		quoted.WriteString("> " + line + lineEnding)
	}
	quoted.WriteString("> " + fence)
	return quoted.String()
}
