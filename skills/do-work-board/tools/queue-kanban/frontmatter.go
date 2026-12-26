package main

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// splitFrontmatter separates a leading "---\n … \n---" YAML block from the
// Markdown body of a REQ/UR file. It returns the YAML text (between the fences,
// CRLF-normalized for the parser), the body text (kept VERBATIM, CRLF included,
// for byte-exact Copy), the byte offset where that body starts, and whether a
// frontmatter block was present.
//
// When hasFrontmatter is true, fileContent[:bodyStartOffset] + bodyText ==
// fileContent. Slice the fence from that offset: subtracting lengths is wrong on
// CRLF files.
//
// Files with no leading frontmatter return ("", originalContent, 0, false). The
// opening fence must be the very first line "---" (a leading UTF-8 BOM is
// tolerated and stays in the fence prefix), the closing fence is the next line
// that is exactly "---", and both tolerate a trailing carriage return.
func splitFrontmatter(fileContent string) (yamlText string, bodyText string, bodyStartOffset int, hasFrontmatter bool) {
	scanOffset := 0
	if strings.HasPrefix(fileContent, "\ufeff") {
		scanOffset = len("\ufeff")
	}

	afterBom := fileContent[scanOffset:]
	switch {
	case strings.HasPrefix(afterBom, "---\n"):
		scanOffset += len("---\n")
	case strings.HasPrefix(afterBom, "---\r\n"):
		scanOffset += len("---\r\n")
	default:
		return "", fileContent, 0, false
	}

	yamlStartOffset := scanOffset
	for {
		newlineIndex := strings.IndexByte(fileContent[scanOffset:], '\n')
		var currentLine string
		var nextLineOffset int
		if newlineIndex < 0 {
			currentLine = fileContent[scanOffset:]
			nextLineOffset = len(fileContent)
		} else {
			currentLine = fileContent[scanOffset : scanOffset+newlineIndex]
			nextLineOffset = scanOffset + newlineIndex + 1
		}
		if strings.TrimSuffix(currentLine, "\r") == "---" {
			yamlText = strings.ReplaceAll(fileContent[yamlStartOffset:scanOffset], "\r\n", "\n")
			yamlText = strings.TrimSuffix(yamlText, "\n")
			return yamlText, fileContent[nextLineOffset:], nextLineOffset, true
		}
		if newlineIndex < 0 {
			// No closing fence — treat the file as having no frontmatter rather
			// than swallowing the whole document as YAML.
			return "", fileContent, 0, false
		}
		scanOffset = nextLineOffset
	}
}

// parseFrontmatterFields unmarshals a YAML frontmatter block into a map rather
// than a struct: REQ files mix scalar, list and numeric values for the same field,
// and the coercion helpers (coerceScalarToString / coerceToStringList) accept each
// shape where a struct would fail the whole parse.
//
// yaml.v3 rejects a repeated top-level key. On any unmarshal error the function
// retries once against a copy that keeps the LAST value of each repeated key, so a
// malformed file is recovered rather than dropped.
func parseFrontmatterFields(yamlText string) (map[string]any, error) {
	fields := map[string]any{}
	if strings.TrimSpace(yamlText) == "" {
		return fields, nil
	}
	unmarshalError := yaml.Unmarshal([]byte(yamlText), &fields)
	if unmarshalError == nil {
		return fields, nil
	}

	deduplicated := dropDuplicateTopLevelKeys(yamlText)
	retryFields := map[string]any{}
	if retryError := yaml.Unmarshal([]byte(deduplicated), &retryFields); retryError == nil {
		return retryFields, nil
	}

	// Last resort: a malformed title line (a bare colon, e.g. "title: Review fix:
	// resolve …", or text after a closing quote) makes strict YAML reject the whole
	// block. A line-based extraction recovers the other top-level fields, so one bad
	// line does not lose the record. unmarshalError is intentionally not returned:
	// the caller has no better move than the salvaged fields.
	//
	// This is a SALVAGE PATH, not a contract a writer may aim at. It is flat and
	// top-level only, so it silently drops a nested map (estimate:) or a block
	// scalar, and it re-reads a value in "[…]" as a list, eating its commas. Writers
	// quote user text per the Frontmatter Quoting contract
	// (../../../do-work/actions/work-reference.md → Request File Schema).
	_ = unmarshalError
	return lenientFrontmatterFields(yamlText), nil
}

// lenientFrontmatterFields recovers top-level scalar, flow-list, and block-list
// fields from a frontmatter block that strict YAML could not parse. It splits
// each unindented "key: value" line on its FIRST colon, unquotes a fully-quoted
// scalar, and expands a "[a, b]" flow list. A bare "key:" line followed by
// "- item" lines is recovered as a block list, or a bad title would silently drop
// a block-style depends_on. Nested maps and block scalars are not recovered.
func lenientFrontmatterFields(yamlText string) map[string]any {
	fields := map[string]any{}
	frontmatterLines := strings.Split(yamlText, "\n")
	for lineIndex, line := range frontmatterLines {
		key, isKey := topLevelKeyName(line)
		if !isKey {
			continue
		}
		rawValue := strings.TrimSpace(line[len(key)+1:])
		if rawValue != "" {
			fields[key] = parseLenientScalarOrList(rawValue)
			continue
		}
		if blockListItems := collectLenientBlockListItems(frontmatterLines[lineIndex+1:]); len(blockListItems) > 0 {
			fields[key] = blockListItems
		}
	}
	return fields
}

// collectLenientBlockListItems gathers the "- item" lines that immediately
// follow a bare "key:" line — indented or at column zero, both valid YAML
// block-list shapes. Blank lines between items are allowed; the first line
// that is neither blank nor a list item ends the list. The caller's loop needs
// no line-consumption bookkeeping: an item line starts with "-" or whitespace,
// so topLevelKeyName can never mistake one for the next top-level key.
func collectLenientBlockListItems(followingLines []string) []any {
	var blockListItems []any
	for _, followingLine := range followingLines {
		trimmedLine := strings.TrimSpace(followingLine)
		if trimmedLine == "" {
			continue
		}
		itemText, isListItem := strings.CutPrefix(trimmedLine, "- ")
		if !isListItem {
			if trimmedLine != "-" {
				break
			}
			itemText = "" // a lone dash is YAML's empty item
		}
		blockListItems = append(blockListItems, unquoteScalar(strings.TrimSpace(itemText)))
	}
	return blockListItems
}

// parseLenientScalarOrList turns a raw frontmatter value into a flow-list slice
// when it is bracketed, otherwise into an unquoted scalar string.
func parseLenientScalarOrList(rawValue string) any {
	if strings.HasPrefix(rawValue, "[") && strings.HasSuffix(rawValue, "]") {
		inner := strings.TrimSpace(rawValue[1 : len(rawValue)-1])
		if inner == "" {
			return []any{}
		}
		parts := strings.Split(inner, ",")
		list := make([]any, 0, len(parts))
		for _, part := range parts {
			list = append(list, unquoteScalar(strings.TrimSpace(part)))
		}
		return list
	}
	return unquoteScalar(rawValue)
}

// unquoteScalar strips a single matching pair of surrounding quotes; a value
// that is only partially quoted (a malformed title) is returned verbatim.
func unquoteScalar(value string) string {
	if len(value) >= 2 {
		first := value[0]
		last := value[len(value)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// dropDuplicateTopLevelKeys returns a copy of the YAML frontmatter with earlier
// occurrences of any repeated top-level key removed, keeping the last value.
// Everything between a dropped key line and the next top-level key goes with it:
// orphaned continuation lines (the "  - item" lines of a repeated depends_on)
// would fold into the previous field's value and corrupt it.
func dropDuplicateTopLevelKeys(yamlText string) string {
	lines := strings.Split(yamlText, "\n")

	lastIndexByKey := map[string]int{}
	for lineIndex, line := range lines {
		if key, isKey := topLevelKeyName(line); isKey {
			lastIndexByKey[key] = lineIndex
		}
	}

	keptLines := make([]string, 0, len(lines))
	droppingKeyBlock := false
	for lineIndex, line := range lines {
		if key, isKey := topLevelKeyName(line); isKey {
			droppingKeyBlock = lastIndexByKey[key] != lineIndex
			if droppingKeyBlock {
				continue
			}
		} else if droppingKeyBlock {
			continue // continuation line of a dropped earlier occurrence
		}
		keptLines = append(keptLines, line)
	}
	return strings.Join(keptLines, "\n")
}

// topLevelKeyName reports the key name of an unindented "key: value" line.
// Indented lines, list items, comments, and blanks are not top-level keys.
func topLevelKeyName(line string) (string, bool) {
	if line == "" {
		return "", false
	}
	firstByte := line[0]
	if firstByte == ' ' || firstByte == '\t' || firstByte == '-' || firstByte == '#' {
		return "", false
	}
	colonIndex := strings.Index(line, ":")
	if colonIndex <= 0 {
		return "", false
	}
	return line[:colonIndex], true
}
