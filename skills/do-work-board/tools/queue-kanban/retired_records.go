package main

import (
	"regexp"
	"strconv"
	"strings"
)

// retiredRecords holds the numeric IDs in the retired records file.
type retiredRecords struct {
	requestNumbers     map[int]bool
	userRequestNumbers map[int]bool
}

var retiredRecordPattern = regexp.MustCompile(`^- (REQ|UR)-([0-9]+)(?:[ \t]|$)`)
var retiredIDPattern = regexp.MustCompile(`^(REQ|UR)-([0-9]+)$`)

// parseRetiredRecords follows the grammar in
// ../../../do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go.
func parseRetiredRecords(text string) retiredRecords {
	records := retiredRecords{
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
func (records retiredRecords) HasRequest(number int) bool {
	return records.requestNumbers[number]
}

// HasUserRequest reports whether the UR number has a retired record.
func (records retiredRecords) HasUserRequest(number int) bool {
	return records.userRequestNumbers[number]
}

// HasID matches the CLI twin in
// ../../../do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go.
func (records retiredRecords) HasID(id string) bool {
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
func (records retiredRecords) HighestRequestNumber() int {
	highest := 0
	for number := range records.requestNumbers {
		highest = max(highest, number)
	}
	return highest
}

// HighestUserRequestNumber returns the highest retired UR number, or zero when empty.
func (records retiredRecords) HighestUserRequestNumber() int {
	highest := 0
	for number := range records.userRequestNumbers {
		highest = max(highest, number)
	}
	return highest
}
