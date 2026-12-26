package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// readRetiredRecords reads do-work/archive/retired.md without following a symlink.
// A missing file means no retired records; an unreadable one is an error.
func readRetiredRecords(repoRoot string) (retiredRecords, error) {
	retiredRelativePath := filepath.Join("do-work", "archive", "retired.md")
	retiredPath := filepath.Join(repoRoot, retiredRelativePath)
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return retiredRecords{}, fmt.Errorf("queue-kanban: reading retired records %s: %w", retiredPath, err)
	}
	defer root.Close()

	pathInfo, err := root.Lstat(retiredRelativePath)
	if os.IsNotExist(err) {
		return retiredRecords{}, nil
	}
	if err != nil {
		return retiredRecords{}, fmt.Errorf("queue-kanban: inspecting retired records %s: %w", retiredPath, err)
	}
	if !pathInfo.Mode().IsRegular() {
		return retiredRecords{}, fmt.Errorf("queue-kanban: retired records %s must be a regular file", retiredPath)
	}

	file, err := root.Open(retiredRelativePath)
	if err != nil {
		return retiredRecords{}, fmt.Errorf("queue-kanban: opening retired records %s: %w", retiredPath, err)
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil || !os.SameFile(pathInfo, openedInfo) {
		return retiredRecords{}, fmt.Errorf("queue-kanban: retired records %s changed before reading", retiredPath)
	}
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return retiredRecords{}, fmt.Errorf("queue-kanban: reading retired records %s: %w", retiredPath, err)
	}
	afterInfo, err := file.Stat()
	if err != nil || openedInfo.Size() != afterInfo.Size() || !openedInfo.ModTime().Equal(afterInfo.ModTime()) {
		return retiredRecords{}, fmt.Errorf("queue-kanban: retired records %s changed during reading", retiredPath)
	}
	return parseRetiredRecords(string(fileBytes)), nil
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
