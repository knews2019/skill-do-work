package repositorymodel

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// AreaMapRelativePath is where a consumer project keeps its area map, relative to the repository root.
const AreaMapRelativePath = "docs/product-requirements/areas.md"

var areaTableHeader = []string{"Area", "Requirements", "Prime", "Archived prime names", "State"}
var requestTableHeader = []string{"Request", "Area"}

// AreaMap is the parsed docs/product-requirements/areas.md. This is the one Go reader of the
// area map; the format, its Parse contract and its Mapping rule are owned by the
// do-work-knowledge baseline action (actions/baseline.md), and this parser follows them word
// for word. A new reader calls ParseAreaMap instead of parsing the tables again.
type AreaMap struct {
	areaStates        map[string]string
	requirementsPaths map[string]string
	primeAreas        map[string]string
	requestAreas      map[string]string
}

// ParseAreaMap reads the area table and the optional request table. A table starts at its
// exact header row (cells compared after trimming) and ends at the first line that does not
// start with "|". Every cell is trimmed and loses one pair of backticks; "none" is a literal.
// An Archived prime names cell is split on commas first, then each item is trimmed and
// stripped. Anything the baseline contract forbids is an error naming the line, never a guess.
func ParseAreaMap(text string) (AreaMap, error) {
	areaMap := AreaMap{areaStates: map[string]string{}, requirementsPaths: map[string]string{}, primeAreas: map[string]string{}, requestAreas: map[string]string{}}
	lines := strings.Split(text, "\n")
	areaTableFound, requestTableFound := false, false
	type requestRow struct {
		requestID, areaName string
		lineNumber          int
	}
	requestRows := []requestRow{}
	for lineIndex := 0; lineIndex < len(lines); lineIndex++ {
		headerCells, isRow := areaMapRowCells(lines[lineIndex])
		if !isRow {
			continue
		}
		trimmedHeader := make([]string, len(headerCells))
		for cellIndex, cell := range headerCells {
			trimmedHeader[cellIndex] = strings.TrimSpace(cell)
		}
		isAreaTable := slices.Equal(trimmedHeader, areaTableHeader)
		isRequestTable := slices.Equal(trimmedHeader, requestTableHeader)
		if !isAreaTable && !isRequestTable {
			continue
		}
		if (isAreaTable && areaTableFound) || (isRequestTable && requestTableFound) {
			return AreaMap{}, fmt.Errorf("line %d: a second %q table", lineIndex+1, trimmedHeader[0])
		}
		areaTableFound = areaTableFound || isAreaTable
		requestTableFound = requestTableFound || isRequestTable
		for lineIndex+1 < len(lines) {
			cells, isTableRow := areaMapRowCells(lines[lineIndex+1])
			if !isTableRow {
				break
			}
			lineIndex++
			lineNumber := lineIndex + 1
			if isSeparatorRow(cells) {
				continue
			}
			if len(cells) != len(trimmedHeader) {
				return AreaMap{}, fmt.Errorf("line %d: %d cells, want %d", lineNumber, len(cells), len(trimmedHeader))
			}
			rawArchivedCell := ""
			if isAreaTable {
				rawArchivedCell = cells[3]
			}
			for cellIndex := range cells {
				cells[cellIndex] = areaMapCellValue(cells[cellIndex])
			}
			if isRequestTable {
				if cells[0] == "" {
					return AreaMap{}, fmt.Errorf("line %d: empty request id", lineNumber)
				}
				requestRows = append(requestRows, requestRow{requestID: cells[0], areaName: cells[1], lineNumber: lineNumber})
				continue
			}
			areaName, primeCell, state := cells[0], cells[2], cells[4]
			if areaName == "" {
				return AreaMap{}, fmt.Errorf("line %d: empty area name", lineNumber)
			}
			if _, repeated := areaMap.areaStates[areaName]; repeated {
				return AreaMap{}, fmt.Errorf("line %d: area %q is repeated", lineNumber, areaName)
			}
			if state != "covered" && state != "not covered" {
				return AreaMap{}, fmt.Errorf("line %d: state %q is not exactly covered or not covered", lineNumber, state)
			}
			areaMap.areaStates[areaName] = state
			areaMap.requirementsPaths[areaName] = cells[1]
			rowPrimes := []string{primeCell}
			for archivedName := range strings.SplitSeq(rawArchivedCell, ",") {
				rowPrimes = append(rowPrimes, areaMapCellValue(archivedName))
			}
			for _, primeName := range rowPrimes {
				if primeName == "" || primeName == "none" {
					continue
				}
				if owner, listed := areaMap.primeAreas[primeName]; listed && owner != areaName {
					return AreaMap{}, fmt.Errorf("line %d: prime name %q is already in area %q", lineNumber, primeName, owner)
				}
				areaMap.primeAreas[primeName] = areaName
			}
		}
	}
	if !areaTableFound {
		return AreaMap{}, fmt.Errorf("no area table: no line is the header row | %s |", strings.Join(areaTableHeader, " | "))
	}
	for _, row := range requestRows {
		if _, known := areaMap.areaStates[row.areaName]; !known {
			return AreaMap{}, fmt.Errorf("line %d: request %s names area %q, which has no row", row.lineNumber, row.requestID, row.areaName)
		}
		if _, repeated := areaMap.requestAreas[row.requestID]; repeated {
			return AreaMap{}, fmt.Errorf("line %d: request %s is in two request rows", row.lineNumber, row.requestID)
		}
		areaMap.requestAreas[row.requestID] = row.areaName
	}
	return areaMap, nil
}

// AreasForRequest applies the Mapping rule: the REQ maps to every area whose Prime or
// Archived prime names holds one of its prime_files values (trimmed, compared byte for byte),
// plus the area the request table assigns to its exact id. It is mapped only when it has at
// least one value and every value matches a row, or when the request table assigns it. The
// areas come back sorted, also when the REQ is unmapped.
func (areaMap AreaMap) AreasForRequest(requestID string, primeFiles []string) (areaNames []string, mapped bool) {
	valueCount, everyValueMatched := 0, true
	for _, primeName := range primeFiles {
		primeName = strings.TrimSpace(primeName)
		if primeName == "" {
			continue
		}
		valueCount++
		areaName, listed := areaMap.primeAreas[primeName]
		if !listed {
			everyValueMatched = false
			continue
		}
		if !slices.Contains(areaNames, areaName) {
			areaNames = append(areaNames, areaName)
		}
	}
	assignedArea, assigned := areaMap.requestAreas[requestID]
	if assigned && !slices.Contains(areaNames, assignedArea) {
		areaNames = append(areaNames, assignedArea)
	}
	slices.Sort(areaNames)
	return areaNames, assigned || (valueCount > 0 && everyValueMatched)
}

// UnlistedPrimes returns the distinct cited guides with no owner in the area map.
func (areaMap AreaMap) UnlistedPrimes(primeFiles []string) []string {
	var unlisted []string
	for _, prime := range primeFiles {
		name := strings.TrimSpace(prime)
		if name != "" && areaMap.primeAreas[name] == "" && !slices.Contains(unlisted, name) {
			unlisted = append(unlisted, name)
		}
	}
	return unlisted
}

// AreaRequirements returns the recorded requirements path, or "none" for a missing baseline.
func (areaMap AreaMap) AreaRequirements(area string) string { return areaMap.requirementsPaths[area] }

// ReadAreaRequirements reads a baseline through the same regular-file guard as the request records.
func (areaMap AreaMap) ReadAreaRequirements(repositoryRoot, area string) ([]byte, error) {
	root, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := areaMap.AreaRequirements(area)
	body, _, err := readContainedRegularFile(root, name, name)
	return body, err
}

// AreaState returns "covered" or "not covered" for an area row, or "" when no row has the name.
func (areaMap AreaMap) AreaState(areaName string) string {
	return areaMap.areaStates[areaName]
}

// areaMapRowCells splits a line that starts with "|" into its cells, without trimming them.
func areaMapRowCells(line string) ([]string, bool) {
	line = strings.TrimSuffix(line, "\r")
	if !strings.HasPrefix(line, "|") {
		return nil, false
	}
	inner := strings.TrimPrefix(strings.TrimRight(line, " \t"), "|")
	inner = strings.TrimSuffix(inner, "|")
	return strings.Split(inner, "|"), true
}

func isSeparatorRow(cells []string) bool {
	for _, cell := range cells {
		trimmed := strings.Trim(strings.TrimSpace(cell), ":")
		if trimmed == "" || strings.Trim(trimmed, "-") != "" {
			return false
		}
	}
	return true
}

// areaMapCellValue trims the cell and strips one pair of backticks; the value inside the
// backticks is kept byte for byte.
func areaMapCellValue(cell string) string {
	value := strings.TrimSpace(cell)
	if len(value) >= 2 && strings.HasPrefix(value, "`") && strings.HasSuffix(value, "`") {
		value = value[1 : len(value)-1]
	}
	return value
}
