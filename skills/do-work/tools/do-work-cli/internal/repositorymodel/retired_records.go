package repositorymodel

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// RetiredRecords holds the numeric IDs in the retired records file.
type RetiredRecords struct {
	requestNumbers     map[int]bool
	userRequestNumbers map[int]bool
}

var retiredRecordPattern = regexp.MustCompile(`^- (REQ|UR)-([0-9]+)(?:[ \t]|$)`)
var retiredIDPattern = regexp.MustCompile(`^(REQ|UR)-([0-9]+)$`)

// ParseRetiredRecords reads only IDs from retired.md. A record line starts with
// "- " at column 0, immediately followed by an uppercase REQ- or UR- and
// one or more ASCII digits, then a space, a tab, or the end of the line. Leading
// zeros do not change the number, and values that do not fit an int are skipped.
// A trailing '\r' is stripped. All other lines are ignored, including batch
// headings, prose, nested bullets, and mentions outside the first token. Code
// fences do not affect parsing.
func ParseRetiredRecords(text string) RetiredRecords {
	records := RetiredRecords{
		requestNumbers:     make(map[int]bool),
		userRequestNumbers: make(map[int]bool),
	}
	for line := range strings.SplitSeq(text, "\n") {
		match := retiredRecordPattern.FindStringSubmatch(strings.TrimSuffix(line, "\r"))
		if match == nil {
			continue
		}
		number, err := strconv.Atoi(match[2])
		if err != nil {
			continue
		}
		if match[1] == "REQ" {
			records.requestNumbers[number] = true
		} else {
			records.userRequestNumbers[number] = true
		}
	}
	return records
}

// HasRequest reports whether the REQ number has a retired record.
func (records RetiredRecords) HasRequest(number int) bool {
	return records.requestNumbers[number]
}

// HasUserRequest reports whether the UR number has a retired record.
func (records RetiredRecords) HasUserRequest(number int) bool {
	return records.userRequestNumbers[number]
}

// HasID reports whether the whole REQ or UR id names a retired record.
func (records RetiredRecords) HasID(id string) bool {
	match := retiredIDPattern.FindStringSubmatch(strings.TrimSpace(id))
	if match == nil {
		return false
	}
	number, err := strconv.Atoi(match[2])
	if err != nil {
		return false
	}
	if match[1] == "REQ" {
		return records.HasRequest(number)
	}
	return records.HasUserRequest(number)
}

// HighestRequestNumber returns the highest retired REQ number, or zero when empty.
func (records RetiredRecords) HighestRequestNumber() int {
	highest := 0
	for number := range records.requestNumbers {
		highest = max(highest, number)
	}
	return highest
}

// HighestUserRequestNumber returns the highest retired UR number, or zero when empty.
func (records RetiredRecords) HighestUserRequestNumber() int {
	highest := 0
	for number := range records.userRequestNumbers {
		highest = max(highest, number)
	}
	return highest
}

// IsRetiredID recognizes an id in a readable retired list and is consulted only when no on-disk record exists.
func (snapshot *RepositorySnapshot) IsRetiredID(id string) bool {
	return snapshot != nil && snapshot.RetiredReadError == "" && snapshot.Retired.HasID(id)
}

// RetiredLookup is a RED-commit stub.
type RetiredLookup struct{ ID, Path, Commit string }

// Lookup is a RED-commit stub.
func (records RetiredRecords) Lookup(id string) (RetiredLookup, bool) { return RetiredLookup{}, false }

// IDKeys is a RED-commit stub.
func (records RetiredRecords) IDKeys() []string { return nil }

// FormatRetiredBatchHeading is a RED-commit stub.
func FormatRetiredBatchHeading(commit string, day time.Time) string { return "" }

// FormatRetiredRequestLine is a RED-commit stub.
func FormatRetiredRequestLine(id, title, path, whatSentence string) string { return "" }

// FormatRetiredUserRequestLine is a RED-commit stub.
func FormatRetiredUserRequestLine(id, title, folderPath string) string { return "" }
