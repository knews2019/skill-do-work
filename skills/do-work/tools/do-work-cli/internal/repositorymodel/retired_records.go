package repositorymodel

import (
	pathpkg "path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// RetiredRecords holds the numeric IDs in the retired records file, and for each id the path
// and batch commit that show needs to print the removed file.
type RetiredRecords struct {
	requestNumbers     map[int]bool
	userRequestNumbers map[int]bool
	lookups            map[string]RetiredLookup
}

// RetiredLookup is where one retired id's file lives in Git: Path is the repo-relative path
// field of its line (a UR's folder ends in "/"), and Commit is the full hex commit named by
// the nearest "## " heading above the line. Either is empty when the line does not carry it.
// FinalStatus holds the copied status on a REQ line.
type RetiredLookup struct{ ID, Path, Commit, FinalStatus string }

var retiredRecordPattern = regexp.MustCompile(`^- (REQ|UR)-([0-9]+)(?:[ \t]|$)`)
var retiredIDPattern = regexp.MustCompile(`^(REQ|UR)-([0-9]+)$`)
var retiredCommitPattern = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// retiredFieldSeparator separates the fields of a record line; writers keep it out of titles.
const retiredFieldSeparator = " — "
const retiredStatusPrefix = "status: "

// ParseRetiredRecords reads IDs and their lookup fields from retired.md. A record line starts with
// "- " at column 0, immediately followed by an uppercase REQ- or UR- and
// one or more ASCII digits, then a space, a tab, or the end of the line. Leading
// zeros do not change the number, and values that do not fit an int are skipped.
// A trailing '\r' is stripped. All other lines are ignored, including batch
// headings, prose, nested bullets, and mentions outside the first token. Code
// fences do not affect parsing.
//
// For Lookup it also keeps, per id, the third " — "-separated field with one pair of
// backticks stripped (the path), and the commit of the nearest "## " heading above the line:
// that heading's first whitespace-separated token of 40 or 64 lowercase hex digits. A
// heading without such a token clears the commit for the lines below it. The first line of
// an id wins.
func ParseRetiredRecords(text string) RetiredRecords {
	records := RetiredRecords{
		requestNumbers:     make(map[int]bool),
		userRequestNumbers: make(map[int]bool),
		lookups:            make(map[string]RetiredLookup),
	}
	batchCommit := ""
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "## ") {
			batchCommit = ""
			for _, token := range strings.Fields(line[3:]) {
				if retiredCommitPattern.MatchString(token) {
					batchCommit = token
					break
				}
			}
			continue
		}
		match := retiredRecordPattern.FindStringSubmatch(line)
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
		key := retiredLookupKey(match[1], number)
		if _, seen := records.lookups[key]; seen {
			continue
		}
		lookup := RetiredLookup{ID: match[1] + "-" + match[2], Commit: batchCommit}
		if fields := strings.SplitN(line, retiredFieldSeparator, 5); len(fields) >= 3 {
			if match[1] == "REQ" && len(fields) >= 4 {
				if status, ok := strings.CutPrefix(fields[3], retiredStatusPrefix); ok {
					lookup.FinalStatus = status
				}
			}
			lookup.Path = strings.TrimSpace(fields[2])
			if len(lookup.Path) >= 2 && strings.HasPrefix(lookup.Path, "`") && strings.HasSuffix(lookup.Path, "`") {
				lookup.Path = lookup.Path[1 : len(lookup.Path)-1]
			}
		}
		records.lookups[key] = lookup
	}
	return records
}

func retiredLookupKey(kind string, number int) string {
	return kind + "-" + strconv.Itoa(number)
}

// Lookup returns the path and batch commit of a retired id, by HasID's whole-token rule.
// A line written by hand may have neither; such an id is retired but not showable.
func (records RetiredRecords) Lookup(id string) (RetiredLookup, bool) {
	match := retiredIDPattern.FindStringSubmatch(strings.TrimSpace(id))
	if match == nil {
		return RetiredLookup{}, false
	}
	number, err := strconv.Atoi(match[2])
	if err != nil {
		return RetiredLookup{}, false
	}
	lookup, found := records.lookups[retiredLookupKey(match[1], number)]
	return lookup, found
}

// IDKeys lists every retired id once as REQ-<n> or UR-<n> without leading zeros: REQs then
// URs, each ascending by number.
func (records RetiredRecords) IDKeys() []string {
	keys := []string{}
	for _, kind := range []struct {
		prefix  string
		numbers map[int]bool
	}{{"REQ", records.requestNumbers}, {"UR", records.userRequestNumbers}} {
		numbers := make([]int, 0, len(kind.numbers))
		for number := range kind.numbers {
			numbers = append(numbers, number)
		}
		slices.Sort(numbers)
		for _, number := range numbers {
			keys = append(keys, retiredLookupKey(kind.prefix, number))
		}
	}
	return keys
}

// FormatRetiredBatchHeading writes the heading above one retire run's lines. The commit is
// the one that still holds every listed path; the date is the run's UTC day.
func FormatRetiredBatchHeading(commit string, day time.Time) string {
	return "## Retired " + day.UTC().Format("2006-01-02") + " from commit " + commit
}

// FormatRetiredRequestLine writes the archived REQ status after its path, followed by
// the copied What sentence when present.
func FormatRetiredRequestLine(id, title, path, finalStatus, whatSentence string) string {
	line := formatRetiredLine(id, retiredTitle(title, path), path) + retiredFieldSeparator + retiredStatusPrefix + finalStatus
	if sentence := strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(whatSentence)); sentence != "" {
		line += retiredFieldSeparator + sentence
	}
	return line
}

// FormatRetiredUserRequestLine writes one UR line; the path is the UR folder with a trailing "/".
func FormatRetiredUserRequestLine(id, title, folderPath string) string {
	folderPath = strings.TrimSuffix(folderPath, "/")
	return formatRetiredLine(id, retiredTitle(title, folderPath), folderPath+"/")
}

func formatRetiredLine(id, title, path string) string {
	return "- " + id + ` <a id="` + strings.ToLower(id) + `"></a>` + retiredFieldSeparator + title + retiredFieldSeparator + "`" + path + "`"
}

// retiredTitle keeps the fields separable: line breaks become spaces, backticks become "'",
// and every em dash becomes "-", so " — " reads " - " and a title that ends in a dash cannot
// merge with the separator after it. An empty title falls back to the path's basename.
func retiredTitle(title, path string) string {
	cleaned := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "`", "'", "—", "-").Replace(title)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return pathpkg.Base(path)
	}
	return cleaned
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
