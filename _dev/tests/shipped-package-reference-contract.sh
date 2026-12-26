#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

python3 - "$repo_root" <<'PY'
import csv
import os
import pathlib
import re
import string
import subprocess
import sys
import urllib.parse

repo_root = pathlib.Path(sys.argv[1]).resolve()
manifest_path = repo_root / "suite/modules.tsv"
repository_slug = "knews2019/skill-do-work"
# The consumer project's queue root. Named here because the core package's directory
# shares this name, and citation_messages keys its one documented
# ambiguity on that collision.
consumer_queue_directory = "do-work"


def fail(message):
    print(f"FAIL: {message}", file=sys.stderr)


def git_output(*arguments):
    return subprocess.check_output(
        ["git", "-C", os.fspath(repo_root), *arguments],
        stderr=subprocess.DEVNULL,
    )


def read_manifest():
    try:
        with manifest_path.open(newline="", encoding="utf-8") as manifest_file:
            rows = list(csv.DictReader(manifest_file, delimiter="\t"))
    except (OSError, csv.Error) as error:
        fail(f"cannot read suite/modules.tsv: {error}")
        raise SystemExit(1)

    if not rows or set(rows[0]) != {"source", "destination"}:
        fail("suite/modules.tsv must declare source and destination columns")
        raise SystemExit(1)

    modules = []
    for row in rows:
        source = pathlib.PurePosixPath(row["source"])
        destination = pathlib.PurePosixPath(row["destination"])
        if source.is_absolute() or destination.is_absolute() or ".." in source.parts or ".." in destination.parts:
            fail(f"unsafe module mapping: {source} -> {destination}")
            raise SystemExit(1)
        modules.append((source, destination))
    return modules


def present_module_content_directories(modules):
    directory_names = set()
    for source_root, _ in modules:
        module_directory = repo_root / source_root
        try:
            directory_names.update(
                child.name for child in module_directory.iterdir() if child.is_dir()
            )
        except OSError as error:
            fail(f"cannot inspect module content directories under {source_root}: {error}")
            raise SystemExit(1)
    return directory_names


def mask_text_range(character_list, range_start, range_end):
    for character_index in range(range_start, range_end):
        if character_list[character_index] != "\n":
            character_list[character_index] = " "


def leading_indentation(line):
    indentation_columns = 0
    content_start = 0
    while content_start < len(line) and line[content_start] in " \t":
        if line[content_start] == "\t":
            indentation_columns += 4 - (indentation_columns % 4)
        else:
            indentation_columns += 1
        content_start += 1
    return content_start, indentation_columns


def markdown_column_width(text):
    column_width = 0
    for character in text:
        if character == "\t":
            column_width += 4 - (column_width % 4)
        else:
            column_width += 1
    return column_width


def fence_info_string_is_valid(line, fence_match, fence_group):
    fence = fence_match.group(fence_group)
    fence_info_string = line[fence_match.end(fence_group) :].rstrip("\r\n")
    return fence[0] == "~" or "`" not in fence_info_string


def line_opens_paragraph(line, content_start):
    content = line[content_start:].rstrip("\r\n")
    list_item_match = re.match(
        r"^(?:[-+*]|[0-9]{1,9}[.)])[ \t]+(.*)$", content
    )
    if list_item_match:
        content = list_item_match.group(1)
    if not content or content.startswith("<!--"):
        return False
    fence_match = re.match(r"^(?:`{3,}|~{3,})", content)
    if fence_match and fence_info_string_is_valid(content, fence_match, 0):
        return False
    if re.match(
        r"^(?:#{1,6}(?:[ \t]|$)|>|(?:[-+*]|[0-9]{1,9}[.)])(?:[ \t]|$)|\[[^\]\n]+\]:)",
        content,
    ):
        return False
    if re.fullmatch(r"(?:\*[ \t]*){3,}|(?:_[ \t]*){3,}|(?:-[ \t]*){3,}", content):
        return False
    if re.fullmatch(r"(?:=+|-+)[ \t]*", content):
        return False
    return True


def inline_link_region(markdown_text, label_start):
    opening_bracket_escaped = punctuation_is_escaped(markdown_text, label_start)
    label_end = label_start + 1
    nested_labels = 0
    escaped_label_end = None
    while label_end < len(markdown_text):
        if markdown_text[label_end] == "[" and not punctuation_is_escaped(markdown_text, label_end):
            nested_labels += 1
        elif markdown_text[label_end] == "]":
            closing_bracket_escaped = punctuation_is_escaped(markdown_text, label_end)
            if nested_labels == 0:
                if not closing_bracket_escaped:
                    break
                candidate_parenthesis = label_end + 1
                while (
                    candidate_parenthesis < len(markdown_text)
                    and markdown_text[candidate_parenthesis] == "\\"
                ):
                    candidate_parenthesis += 1
                if (
                    escaped_label_end is None
                    and candidate_parenthesis < len(markdown_text)
                    and markdown_text[candidate_parenthesis] == "("
                ):
                    escaped_label_end = label_end
            elif not closing_bracket_escaped:
                nested_labels -= 1
        elif markdown_text[label_end] == "\n":
            break
        label_end += 1
    if label_end >= len(markdown_text) or markdown_text[label_end] == "\n":
        if escaped_label_end is None:
            return None
        label_end = escaped_label_end

    opening_parenthesis = label_end + 1
    has_backslash_separator = False
    while (
        opening_parenthesis < len(markdown_text)
        and markdown_text[opening_parenthesis] == "\\"
    ):
        has_backslash_separator = True
        opening_parenthesis += 1
    if (
        opening_parenthesis >= len(markdown_text)
        or markdown_text[opening_parenthesis] != "("
    ):
        return None
    structural_delimiter_escaped = (
        opening_bracket_escaped
        or punctuation_is_escaped(markdown_text, label_end)
        or has_backslash_separator
        or punctuation_is_escaped(markdown_text, opening_parenthesis)
    )

    cursor = opening_parenthesis + 1
    nested_parentheses = 0
    while cursor < len(markdown_text):
        character = markdown_text[cursor]
        punctuation_escaped = punctuation_is_escaped(markdown_text, cursor)
        if character == "(" and not punctuation_escaped:
            nested_parentheses += 1
        elif character == ")" and not punctuation_escaped:
            if nested_parentheses == 0:
                return cursor + 1, structural_delimiter_escaped
            nested_parentheses -= 1
        elif character == "\n":
            return None
        cursor += 1
    return None


def escaped_reference_definition_end(markdown_text, line_start, line_end):
    line = markdown_text[line_start:line_end]
    indentation_length = len(line) - len(line.lstrip(" "))
    if indentation_length > 3:
        return None

    label_start = line_start + indentation_length
    while label_start < line_end and markdown_text[label_start] == "\\":
        label_start += 1
    if label_start >= line_end or markdown_text[label_start] != "[":
        return None

    opening_bracket_escaped = punctuation_is_escaped(markdown_text, label_start)
    label_end = label_start + 1
    while label_end + 1 < line_end:
        if markdown_text[label_end] == "]" and markdown_text[label_end + 1] == ":":
            closing_bracket_escaped = punctuation_is_escaped(markdown_text, label_end)
            if opening_bracket_escaped or closing_bracket_escaped:
                return line_end
            return None
        label_end += 1
    return None


def mask_block_code(markdown_text, masked_line_ranges=None):
    # Phase 1 of strip_markdown_code: mask fenced, list-fenced, and indented code
    # line-by-line, returning the character list.
    # Callers that need to reach back inside a masked block — the fence split in
    # fenced_annotation_texts — pass a list for masked_line_ranges and receive the
    # (start, end) offsets of every line this masked, so the fence-tracking state
    # machine stays in exactly one place.
    code_free_text = list(markdown_text)
    fence_character = None
    fence_length = 0
    list_fence_indentation = None
    paragraph_active = False
    line_start = 0

    for line in markdown_text.splitlines(keepends=True):
        line_end = line_start + len(line)
        fence_match = re.match(r"^[ ]{0,3}(`{3,}|~{3,})", line)
        if fence_match and not fence_info_string_is_valid(line, fence_match, 1):
            fence_match = None
        content_start, indentation_columns = leading_indentation(line)
        list_fence_match = re.match(
            r"^([ \t]*)(?:[-+*]|[0-9]{1,9}[.)])([ \t]+)(`{3,}|~{3,})",
            line,
        )
        if list_fence_match:
            list_fence_is_indented_code = (
                indentation_columns >= 4 and not paragraph_active
            )
            if list_fence_is_indented_code or not fence_info_string_is_valid(
                line, list_fence_match, 3
            ):
                list_fence_match = None
        blank_line = not line[content_start:].strip("\r\n")
        line_is_code = False

        if (
            fence_character is not None
            and list_fence_indentation is not None
            and not blank_line
            and indentation_columns < list_fence_indentation
        ):
            fence_character = None
            fence_length = 0
            list_fence_indentation = None
            paragraph_active = False

        if fence_character is not None:
            line_is_code = True
            closes_fence = False
            if list_fence_indentation is None:
                root_closing_fence_match = re.match(
                    r"^[ ]{0,3}(`{3,}|~{3,})[ \t]*(?:\r?\n)?$", line
                )
                if root_closing_fence_match:
                    fence = root_closing_fence_match.group(1)
                    closes_fence = (
                        fence[0] == fence_character and len(fence) >= fence_length
                    )
            else:
                closing_fence_match = re.match(
                    r"^([ \t]*)(`{3,}|~{3,})[ \t]*(?:\r?\n)?$", line
                )
                if closing_fence_match:
                    closing_indentation = markdown_column_width(
                        closing_fence_match.group(1)
                    )
                    closing_fence = closing_fence_match.group(2)
                    closes_fence = (
                        list_fence_indentation
                        <= closing_indentation
                        <= list_fence_indentation + 3
                        and closing_fence[0] == fence_character
                        and len(closing_fence) >= fence_length
                    )
            if closes_fence:
                fence_character = None
                fence_length = 0
                paragraph_active = list_fence_indentation is not None
                list_fence_indentation = None
            else:
                paragraph_active = False
        elif fence_match:
            line_is_code = True
            fence = fence_match.group(1)
            fence_character = fence[0]
            fence_length = len(fence)
            paragraph_active = False
        elif list_fence_match:
            line_is_code = True
            fence = list_fence_match.group(3)
            fence_character = fence[0]
            fence_length = len(fence)
            list_fence_indentation = markdown_column_width(
                line[: list_fence_match.start(3)]
            )
            paragraph_active = False
        elif indentation_columns >= 4 and not paragraph_active:
            line_is_code = True
            paragraph_active = False
        elif blank_line:
            paragraph_active = False
        elif indentation_columns >= 4:
            paragraph_active = True
        else:
            paragraph_active = line_opens_paragraph(line, content_start)

        if line_is_code:
            mask_text_range(code_free_text, line_start, line_end)
            if masked_line_ranges is not None:
                masked_line_ranges.append((line_start, line_end))
        line_start = line_end
    return code_free_text


def inline_code_regions(rendered_text):
    # Phase 2 of strip_markdown_code: walk the block-masked text yielding HTML
    # comments and inline code spans in document order, never overlapping. A span
    # region runs from its opening backticks through its closing backticks;
    # marker_length is that backtick-run length.
    index = 0
    while index < len(rendered_text):
        if rendered_text.startswith("<!--", index):
            comment_end = rendered_text.find("-->", index + 4)
            masked_end = len(rendered_text) if comment_end < 0 else comment_end + 3
            yield "comment", index, masked_end, 0
            index = masked_end
            continue
        if rendered_text[index] != "`" or punctuation_is_escaped(rendered_text, index):
            index += 1
            continue
        run_end = index
        while run_end < len(rendered_text) and rendered_text[run_end] == "`":
            run_end += 1
        marker_length = run_end - index
        closing_start = None
        search_index = run_end
        while search_index < len(rendered_text):
            if (
                rendered_text[search_index] != "`"
                or punctuation_is_escaped(rendered_text, search_index)
            ):
                search_index += 1
                continue
            search_end = search_index
            while search_end < len(rendered_text) and rendered_text[search_end] == "`":
                search_end += 1
            if search_end - search_index == marker_length:
                closing_start = search_index
                break
            search_index = search_end
        if closing_start is None:
            index = run_end
            continue
        masked_end = closing_start + marker_length
        yield "span", index, masked_end, marker_length
        index = masked_end


def strip_markdown_code(markdown_text):
    code_free_text = mask_block_code(markdown_text)
    for _, region_start, region_end, _ in inline_code_regions("".join(code_free_text)):
        mask_text_range(code_free_text, region_start, region_end)

    rendered_text = "".join(code_free_text)
    label_start = 0
    while label_start < len(rendered_text):
        label_start = rendered_text.find("[", label_start)
        if label_start < 0:
            break
        link_region = inline_link_region(rendered_text, label_start)
        if link_region is None:
            label_start += 1
            continue
        region_end, structural_delimiter_escaped = link_region
        if structural_delimiter_escaped:
            mask_text_range(code_free_text, label_start, region_end)
        label_start = region_end

    rendered_text = "".join(code_free_text)
    line_start = 0
    for line in rendered_text.splitlines(keepends=True):
        line_end = line_start + len(line)
        masked_end = escaped_reference_definition_end(
            rendered_text, line_start, line_end
        )
        if masked_end is not None:
            mask_text_range(code_free_text, line_start, masked_end)
        line_start = line_end
    return "".join(code_free_text)


def punctuation_is_escaped(markdown_text, punctuation_index):
    preceding_backslashes = 0
    cursor = punctuation_index - 1
    while cursor >= 0 and markdown_text[cursor] == "\\":
        preceding_backslashes += 1
        cursor -= 1
    return preceding_backslashes % 2 == 1


def inline_link_targets(markdown_text):
    targets = []
    label_start = 0
    while label_start < len(markdown_text):
        label_start = markdown_text.find("[", label_start)
        if label_start < 0:
            break
        if punctuation_is_escaped(markdown_text, label_start):
            label_start += 1
            continue

        label_end = label_start + 1
        nested_labels = 0
        while label_end < len(markdown_text):
            if markdown_text[label_end] == "[" and not punctuation_is_escaped(markdown_text, label_end):
                nested_labels += 1
            elif markdown_text[label_end] == "]" and not punctuation_is_escaped(markdown_text, label_end):
                if nested_labels == 0:
                    break
                nested_labels -= 1
            label_end += 1
        if label_end >= len(markdown_text):
            label_start += 1
            continue

        opening_parenthesis = label_end + 1
        if (
            opening_parenthesis >= len(markdown_text)
            or markdown_text[opening_parenthesis] != "("
            or punctuation_is_escaped(markdown_text, opening_parenthesis)
        ):
            label_start = label_end + 1
            continue

        target_start = opening_parenthesis + 1
        while target_start < len(markdown_text) and markdown_text[target_start] in " \t":
            target_start += 1
        if target_start >= len(markdown_text):
            break

        if markdown_text[target_start] == "<" and not punctuation_is_escaped(markdown_text, target_start):
            target_end = target_start + 1
            while target_end < len(markdown_text):
                if markdown_text[target_end] == "\n":
                    break
                if markdown_text[target_end] == ">" and not punctuation_is_escaped(markdown_text, target_end):
                    targets.append(
                        (target_start + 1, target_end, markdown_text[target_start + 1 : target_end])
                    )
                    break
                target_end += 1
            label_start = label_end + 1
            continue

        cursor = target_start
        nested_parentheses = 0
        while cursor < len(markdown_text):
            character = markdown_text[cursor]
            punctuation_escaped = punctuation_is_escaped(markdown_text, cursor)
            if character == "(" and not punctuation_escaped:
                nested_parentheses += 1
            elif character == ")" and not punctuation_escaped:
                if nested_parentheses == 0:
                    break
                nested_parentheses -= 1
            elif (
                character in " \t\n"
                and nested_parentheses == 0
                and not punctuation_escaped
            ):
                break
            cursor += 1
        if cursor > target_start:
            targets.append((target_start, cursor, markdown_text[target_start:cursor]))
        label_start = label_end + 1
    return targets


def markdown_targets(markdown_text):
    targets = inline_link_targets(markdown_text)
    line_start = 0
    for line in markdown_text.splitlines(keepends=True):
        definition_start = len(line) - len(line.lstrip(" "))
        if (
            definition_start > 3
            or definition_start >= len(line)
            or line[definition_start] != "["
        ):
            line_start += len(line)
            continue

        label_end = definition_start + 1
        while label_end < len(line):
            if line[label_end] == "]" and not punctuation_is_escaped(line, label_end):
                break
            label_end += 1
        if label_end >= len(line) or label_end + 1 >= len(line) or line[label_end + 1] != ":":
            line_start += len(line)
            continue

        target_start = label_end + 2
        while target_start < len(line) and line[target_start] in " \t":
            target_start += 1
        target_end = target_start
        if target_start < len(line) and line[target_start] == "<":
            target_start += 1
            target_end = target_start
            while target_end < len(line):
                if line[target_end] == ">" and not punctuation_is_escaped(line, target_end):
                    break
                if line[target_end] in "\r\n":
                    break
                target_end += 1
            if target_end >= len(line) or line[target_end] != ">":
                line_start += len(line)
                continue
        else:
            while target_end < len(line) and not line[target_end].isspace():
                target_end += 1
        if target_end > target_start:
            targets.append(
                (
                    line_start + target_start,
                    line_start + target_end,
                    line[target_start:target_end],
                )
            )
        line_start += len(line)

    occupied_ranges = [(start, end) for start, end, _ in targets]
    first_party_url = re.compile(
        r"https://(?:raw\.githubusercontent\.com/knews2019/skill-do-work/|"
        r"github\.com/knews2019/skill-do-work/)[^\s<>]+"
    )
    for match in first_party_url.finditer(markdown_text):
        if any(start <= match.start() < end for start, end in occupied_ranges):
            continue
        target = match.group(0).rstrip("),;:")
        targets.append((match.start(), match.start() + len(target), target))
    return sorted(targets)


def normalize_markdown_target(target):
    normalized_target = []
    target_index = 0
    while target_index < len(target):
        if (
            target[target_index] == "\\"
            and target_index + 1 < len(target)
            and (target[target_index + 1] in string.punctuation or target[target_index + 1] == " ")
        ):
            normalized_target.append(target[target_index + 1])
            target_index += 2
            continue
        normalized_target.append(target[target_index])
        target_index += 1
    return "".join(normalized_target)


# A heading anchor is generated from the heading's *rendered* text: lowercase it, drop
# every character that is not a word character, a hyphen, or a space, then turn spaces
# into hyphens. Repeated slugs take a -1, -2 … suffix in document order.
#
# Stated limitation, deliberately left open: HTML tags and entities in heading text
# slug literally here ("## <kbd>Ctrl</kbd> and stuff" -> kbdctrlkbd-and-stuff,
# "## Tom &amp; Jerry" -> tom-amp-jerry) while GitHub strips the tags and decodes
# the entities first (ctrl-and-stuff, tom--jerry). Failure direction: both. A link
# written to GitHub's true slug fails loudly here (spurious FAIL the author sees);
# a link written to this checker's divergent slug passes silently while broken in
# every renderer. No shipped heading contains a tag or an entity today, and correct
# decoding would need code-span awareness inside the heading (entities in inline
# code stay literal), so closing this buys HTML parsing with no live case. The
# anchor fixture below pins the divergence; closing it later must update this
# statement in the same change.
inline_link_label_pattern = re.compile(r"!?\[([^\[\]]*)\](?:\([^()]*\)|\[[^\[\]]*\])")
atx_heading_pattern = re.compile(r"^[ ]{0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$")
heading_slug_cache = {}


def heading_rendered_text(heading_text):
    previous_text = None
    while previous_text != heading_text:
        previous_text = heading_text
        heading_text = inline_link_label_pattern.sub(r"\1", heading_text)
    return heading_text


def heading_anchor_slug(heading_text):
    slug = heading_rendered_text(heading_text).strip().lower()
    slug = re.sub(r"[^\w\- ]", "", slug)
    return slug.replace(" ", "-")


def heading_anchor_slugs_from_text(markdown_text):
    # A line whose masked form no longer opens with # sat inside a fence, an indented
    # block, or an HTML comment and is not a heading. Slugs come from the raw line,
    # because masking blanks inline code that the rendered heading text keeps.
    #
    # Stated limitation: a blockquoted ATX heading ("> # Quoted") yields no anchor
    # here, because its line opens with ">", while GitHub does generate one. Failure
    # direction: loud — a link to such an anchor reports as missing (spurious FAIL);
    # it is never silently accepted.
    #
    # Both arrays are split on "\n" alone, never str.splitlines(). masking guarantees only
    # that the length and the "\n" positions survive — the property the parser fixtures
    # lock — while splitlines() also breaks on \r, \x0b, \x0c, \x1c, \x1d, \x1e, \x85,
    # U+2028 and U+2029, every one of which mask_text_range turns into a space. One of
    # those inside a fence or a code span would shorten the masked array alone and shift
    # the gate off by a line, which silently drops real headings and can accept an anchor
    # that names a heading found only in code.
    masked_lines = strip_markdown_code(markdown_text).split("\n")
    anchor_slugs = set()
    slug_occurrences = {}
    for line_index, raw_line in enumerate(markdown_text.split("\n")):
        if line_index >= len(masked_lines):
            break
        if not masked_lines[line_index].lstrip(" \t").startswith("#"):
            continue
        heading_match = atx_heading_pattern.match(raw_line)
        if heading_match is None:
            continue
        heading_text = re.sub(r"[ \t]+#+$", "", heading_match.group(2) or "")
        anchor_slug = heading_anchor_slug(heading_text)
        if not anchor_slug:
            continue
        occurrence_index = slug_occurrences.get(anchor_slug, 0)
        slug_occurrences[anchor_slug] = occurrence_index + 1
        anchor_slugs.add(
            anchor_slug if occurrence_index == 0 else f"{anchor_slug}-{occurrence_index}"
        )
    return anchor_slugs


def heading_anchor_slugs(markdown_file):
    cache_key = os.fspath(markdown_file)
    if cache_key not in heading_slug_cache:
        try:
            markdown_text = markdown_file.read_text(encoding="utf-8")
        except (OSError, UnicodeError):
            heading_slug_cache[cache_key] = None
        else:
            heading_slug_cache[cache_key] = heading_anchor_slugs_from_text(markdown_text)
    return heading_slug_cache[cache_key]


# The section name a citation writes after the arrow, in the `path.md` -> **Named Section**
# form. Only the delimited bold form is read. An undelimited name ("`path.md` -> Request
# File Schema") has no closing marker, so where the name stops and the sentence resumes is
# a guess, and a guess here reports ordinary prose as a broken pointer. A chain
# ("-> **Section** -> *Subsection*") names its section first, and that first name is the
# one checked; the rest addresses text inside it.
#
# The name may wrap: three shipped citations write "**Worktree Dispatch Mode\n(Step 1)**",
# and stopping at the newline would leave exactly the citations a hard-wrapped file writes
# unchecked. It may not cross a blank line, which bounds an unclosed ** to its paragraph.
#
# Only closing punctuation that cannot itself be emphasis may sit between the path and the
# arrow. Stepping over a closing ** would read "`do-work/archive/legacy/`** → **cancellable
# in place.**" as a section citation, where the arrow means "becomes" and the bold closes
# the phrase before it — shipped prose that names no section at all.

# The gap between the path, the arrow and the name. A hard-wrapped file may break at either
# gap, so the same soft break the name already tolerates has to be tolerated around it: a
# break before or after the arrow left the whole citation unmatched, and an unmatched
# citation reports nothing at all rather than reporting a missing section — silent
# acceptance, the one failure direction this check must not have. The lookahead is what
# bounds it: two newlines in a row are a blank line, so the gap crosses at most one break
# and never leaves the paragraph.
soft_wrap_gap = r"(?:[ \t]|\n(?![ \t]*\n))*"
arrow_section_shape = re.compile(
    rf"""[`)\]"']*{soft_wrap_gap}→{soft_wrap_gap}\*\*((?:[^*\n]|\n(?![ \t]*\n))+?)\*\*"""
)
# Declared bold labels are scanned per LINE. A whole-document scan lets the ** markers of a
# line holding an odd number of them re-pair with the next line's, which both drops the
# next line's real label and admits the prose between the two as a name; measured over
# the shipped tree that lost 29 labels and gained 51 non-labels, fail-open. A label that
# wraps once is admitted by the second pattern, anchored at a line start (after an
# optional list marker) and bounded by the paragraph like the citation shape above.
bold_run_pattern = re.compile(r"\*\*([^*\n]+?)\*\*")
wrapped_bold_label_pattern = re.compile(
    r"^[ \t]*(?:[-*+]|\d+\.)?[ \t]*\*\*([^*\n]+\n(?![ \t]*\n)[^*\n]+?)\*\*", re.MULTILINE
)
section_name_cache = {}


def cited_arrow_section(markdown_text, token_end):
    section_match = arrow_section_shape.match(markdown_text, token_end)
    if section_match is None:
        return None
    return section_match.group(1)


def normalize_section_name(name):
    # Both sides of the comparison pass through here, so a citation and the section it
    # names match on their rendered words: inline code contributes its content, a link
    # label replaces its destination, nested emphasis drops out, and the trailing
    # punctuation a paragraph-leading label carries is not part of the name.
    rendered = heading_rendered_text(name).replace("`", "")
    rendered = re.sub(r"[*_]", "", rendered)
    rendered = re.sub(r"\s+", " ", rendered).strip()
    return rendered.strip(" .,:;").casefold()


def section_names_from_text(markdown_text):
    # What a cited section may be, decided by what the live arrow citations actually name
    # (REQ-582): an ATX heading, or a bold label the target declares and other files cite
    # by that name — "**Named contract - Frontmatter Quoting.**",
    # "**Named entry point - Stakeholder REQ terminal semantics.**",
    # "**Populating `write_set`.**". Both forms ship as citation targets, so accepting only
    # headings would report those correct citations as broken.
    #
    # The heading gate reads the masked line and the heading text the raw one, exactly as
    # heading_anchor_slugs_from_text does and for the same reason: masking blanks inline
    # code that the rendered heading keeps. A fully masked line is a fenced or indented
    # code payload, which declares no section.
    masked_markdown_text = strip_markdown_code(markdown_text)
    masked_lines = masked_markdown_text.split("\n")
    collected_names = set()
    for line_index, raw_line in enumerate(markdown_text.split("\n")):
        if line_index >= len(masked_lines):
            break
        masked_line = masked_lines[line_index]
        if not masked_line.strip():
            continue
        if masked_line.lstrip(" \t").startswith("#"):
            heading_match = atx_heading_pattern.match(raw_line)
            if heading_match is not None:
                heading_text = re.sub(r"[ \t]+#+$", "", heading_match.group(2) or "")
                collected_names.add(normalize_section_name(heading_text))
    # Bold runs are located on the masked text, so a run that exists only inside inline
    # code or a fence declares nothing, and read from the raw text, because masking blanks
    # inline code a declared label keeps ("**Populating `write_set`.**") while preserving
    # offsets. Per line first (see bold_run_pattern), then the wrapped-label pass.
    raw_lines = markdown_text.split("\n")
    for line_index, masked_line in enumerate(masked_lines):
        if line_index >= len(raw_lines):
            break
        raw_line = raw_lines[line_index]
        for bold_match in bold_run_pattern.finditer(masked_line):
            collected_names.add(
                normalize_section_name(raw_line[bold_match.start(1) : bold_match.end(1)])
            )
    for bold_match in wrapped_bold_label_pattern.finditer(masked_markdown_text):
        collected_names.add(
            normalize_section_name(
                markdown_text[bold_match.start(1) : bold_match.end(1)]
            )
        )
    collected_names.discard("")
    return collected_names


def section_name_resolves(cited_section, known_section_names):
    # Whole-word containment, not equality: a citation may name a heading without its
    # parenthetical qualifier ("Hook Install Internals" for "## Hook Install Internals
    # (used by ...)") or a label without its declaration prefix ("Frontmatter Quoting" for
    # "**Named contract - Frontmatter Quoting.**"), and a reader follows both. What it
    # cannot do is name something the target never says, which is the failure this
    # reports — "In-Progress Record (Step 2)" beside a target that only has Step 1.
    normalized_name = normalize_section_name(cited_section)
    if not normalized_name:
        return True
    boundary_shape = re.compile(rf"(?:^|\W){re.escape(normalized_name)}(?:\W|$)")
    return any(
        boundary_shape.search(section_name) for section_name in known_section_names
    )


def target_section_names(markdown_file):
    cache_key = os.fspath(markdown_file)
    if cache_key not in section_name_cache:
        try:
            markdown_text = markdown_file.read_text(encoding="utf-8")
        except (OSError, UnicodeError):
            section_name_cache[cache_key] = None
        else:
            section_name_cache[cache_key] = section_names_from_text(markdown_text)
    return section_name_cache[cache_key]


def section_failure_messages(cited_section, source_target, read_section_names):
    # Reached only after the citation's path half resolved in both topologies, so this
    # never speaks about a file the path branch has already reported. A fragment on a
    # non-Markdown suffix is that application's own addressing scheme, and so is a section
    # name beside one.
    if cited_section is None or source_target.suffix.lower() != ".md":
        return []
    known_section_names = read_section_names(source_target)
    if known_section_names is None:
        return [f"cannot read cited section target {source_target}"]
    if section_name_resolves(cited_section, known_section_names):
        return []
    # One finding is one line, so a wrapped name is reported on the line it was cited from.
    reported_section = re.sub(r"\s+", " ", cited_section).strip()
    return [
        "cited section is not a heading or bold label in "
        f"{source_target}: {reported_section}"
    ]


def link_topology_targets(source_target, installed_source_target):
    # Both topologies a pointer has to satisfy, named so the pairing itself is a tested
    # unit rather than an argument list only the live corpus ever builds — and the live
    # corpus resolves the two to one file every time.
    return (("source", source_target), ("installed", installed_source_target))


def anchor_failure_messages(anchor, topology_targets, read_anchor_slugs):
    # A pointer is checked once per *distinct* resolved target. The source and installed
    # topologies normally resolve back to the same file, so the second pass is usually
    # suppressed — but a link that lands somewhere else once installed still gets read,
    # and that is the case the live corpus never produces and the fixtures below cover.
    failure_messages = []
    checked_targets = []
    for topology_name, resolved_target in topology_targets:
        if resolved_target in checked_targets:
            continue
        checked_targets.append(resolved_target)
        target_slugs = read_anchor_slugs(resolved_target)
        if target_slugs is None:
            failure_messages.append(
                f"cannot read {topology_name} topology target {resolved_target}"
            )
        elif anchor not in target_slugs:
            failure_messages.append(
                f"anchor #{anchor} is not a heading in {topology_name} "
                f"topology target {resolved_target}"
            )
    return failure_messages


def run_anchor_topology_fixtures():
    # The live corpus resolves both topologies to one file every time, so without these
    # the installed branch would never execute anywhere.
    source_only_slugs = {
        "source.md": {"present"},
        "installed.md": {"different"},
        "unreadable.md": None,
    }

    # Every case builds its pair through link_topology_targets, so dropping a topology
    # from the pairing fails here too — the walk itself never distinguishes the two.
    topology_cases = [
        (
            "both topologies resolving to one target are read once",
            "present",
            link_topology_targets("source.md", "source.md"),
            [],
        ),
        (
            "a distinct installed target is read on its own",
            "present",
            link_topology_targets("source.md", "installed.md"),
            [
                "anchor #present is not a heading in installed "
                "topology target installed.md"
            ],
        ),
        (
            "an unreadable installed target is reported, not skipped",
            "present",
            link_topology_targets("source.md", "unreadable.md"),
            ["cannot read installed topology target unreadable.md"],
        ),
        (
            "an anchor missing from both topologies is reported twice",
            "absent",
            link_topology_targets("source.md", "installed.md"),
            [
                "anchor #absent is not a heading in source topology target source.md",
                "anchor #absent is not a heading in installed "
                "topology target installed.md",
            ],
        ),
    ]

    fixture_failures = 0
    for fixture_name, anchor, topology_targets, expected_messages in topology_cases:
        actual_messages = anchor_failure_messages(
            anchor, topology_targets, source_only_slugs.get
        )
        if actual_messages != expected_messages:
            fail(
                f"anchor topology fixture {fixture_name!r}: expected "
                f"{expected_messages!r}, got {actual_messages!r}"
            )
            fixture_failures += 1

    if fixture_failures:
        raise SystemExit(1)


def run_anchor_slug_fixtures():
    anchor_cases = [
        (
            "case folding and punctuation removal",
            "## Portfolio summary publication\n## Raw text before shell quoting\n",
            {"portfolio-summary-publication", "raw-text-before-shell-quoting"},
        ),
        (
            "inline code contributes its content, not its backticks",
            "## What `run` does (and does not) do\n",
            {"what-run-does-and-does-not-do"},
        ),
        (
            "link labels replace their destinations",
            "## See [the guide](../docs/guide.md#top) first\n",
            {"see-the-guide-first"},
        ),
        (
            "code blocks and comments hold no headings",
            "```sh\n# fenced comment\n```\n"
            "    # indented comment\n"
            "<!-- # commented heading -->\n"
            "# Real Heading\n",
            {"real-heading"},
        ),
        (
            "repeated headings take numbered suffixes",
            "# Same\n\n# Same\n\n# Same\n",
            {"same", "same-1", "same-2"},
        ),
        (
            "closing hash sequences are not part of the anchor",
            "## Trailing Hashes ##\n",
            {"trailing-hashes"},
        ),
        (
            "only newlines divide lines, so a masked form feed cannot shift the gate",
            "```sh\nprintf 'a\x0cb'\n```\n\n# Real One\n\n# Real Two\n",
            {"real-one", "real-two"},
        ),
        (
            # The unclosed backtick on line two is literal text, so both headings below
            # it are genuine; a desynced gate finds only the first.
            "a masked form feed leaves the headings after it aligned",
            "`a\x0cb`\n`open\n# One\n# Two\n",
            {"one", "two"},
        ),
        (
            # Pins the stated limitation above heading_anchor_slug, not desired
            # behavior: GitHub slugs these ctrl-and-stuff and tom--jerry. Closing
            # the divergence must update that statement and this fixture together.
            "HTML tags and entities slug literally, diverging from GitHub",
            "## <kbd>Ctrl</kbd> and stuff\n## Tom &amp; Jerry\n",
            {"kbdctrlkbd-and-stuff", "tom-amp-jerry"},
        ),
        (
            # Pins the stated limitation in heading_anchor_slugs_from_text: GitHub
            # generates quoted-heading; here a link to it fails loudly, never silently.
            "blockquoted headings yield no anchor",
            "> # Quoted Heading\n\n# Plain Heading\n",
            {"plain-heading"},
        ),
    ]

    fixture_failures = 0
    for fixture_name, fixture_markdown, expected_slugs in anchor_cases:
        actual_slugs = heading_anchor_slugs_from_text(fixture_markdown)
        if actual_slugs != expected_slugs:
            fail(
                f"anchor fixture {fixture_name!r}: expected {sorted(expected_slugs)!r}, "
                f"got {sorted(actual_slugs)!r}"
            )
            fixture_failures += 1

    if fixture_failures:
        raise SystemExit(1)


def run_section_citation_fixtures():
    # REQ-582. Two halves, both pinned here: which text after the arrow is read as a
    # section name, and which target text a name may resolve against. The live corpus is
    # all-correct once this REQ's two dangling citations are fixed, so without these the
    # section branch would never report anything anywhere.
    parse_cases = [
        (
            "a bold name after the arrow is the cited section",
            "see `actions/work.md` → **Input** first",
            "actions/work.md",
            "Input",
        ),
        (
            "a chain names its section first",
            "`actions/worktree-isolation-reference.md` → **Worktree Dispatch Mode (Step 1)** → *Isolation ladder*",
            "actions/worktree-isolation-reference.md",
            "Worktree Dispatch Mode (Step 1)",
        ),
        (
            # No closing delimiter, so the name's end is a guess and this form is left
            # alone rather than reported on a guess.
            "an undelimited name after the arrow is not read",
            "`actions/work.md` → Request File Schema, then Step 5",
            "actions/work.md",
            None,
        ),
        (
            # A rename arrow points at a file, not a section inside one.
            "an arrow to another path names no section",
            "`crew-members/karpathy.md` → `crew-members/coding-guardrails.md`",
            "crew-members/karpathy.md",
            None,
        ),
        (
            "prose between the citation and the arrow breaks the form",
            "`actions/work.md` and elsewhere → **Input**",
            "actions/work.md",
            None,
        ),
        (
            # Three shipped citations wrap here; the newline is whitespace in the name.
            "a name wrapped across a line break is still the cited section",
            "`actions/work.md` → **Worktree Dispatch Mode\n(Step 1)** for the flow",
            "actions/work.md",
            "Worktree Dispatch Mode\n(Step 1)",
        ),
        (
            "an unclosed bold marker does not run past its paragraph",
            "`actions/work.md` → **Input\n\nA new paragraph** follows",
            "actions/work.md",
            None,
        ),
        (
            # A hard-wrapped file breaks wherever the column runs out, including at the
            # two gaps around the arrow. Missing these reported nothing at all.
            "a break before the arrow is still a citation",
            "`actions/work.md`\n→ **Input** for the flow",
            "actions/work.md",
            "Input",
        ),
        (
            "a break after the arrow is still a citation",
            "`actions/work.md` →\n**Input** for the flow",
            "actions/work.md",
            "Input",
        ),
        (
            "a blank line before the arrow ends the citation",
            "`actions/work.md`\n\n→ **Input** starts a new paragraph",
            "actions/work.md",
            None,
        ),
        (
            # actions/abandon.md's live shape: the arrow means "becomes" and the bold
            # before it closes a phrase. Stepping over that ** would invent a citation.
            "a bold phrase closing before the arrow is not a citation",
            "- `status: failed` at `do-work/archive/legacy/`** → **cancellable in place.**",
            "do-work/archive/legacy/",
            None,
        ),
    ]

    fixture_failures = 0
    for fixture_name, fixture_line, token, expected_section in parse_cases:
        token_end = fixture_line.index(token) + len(token)
        actual_section = cited_arrow_section(fixture_line, token_end)
        if actual_section != expected_section:
            fail(
                f"section citation parse fixture {fixture_name!r}: expected "
                f"{expected_section!r}, got {actual_section!r}"
            )
            fixture_failures += 1

    fixture_document = (
        "## In-Progress Record (Step 1)\n"
        "\n"
        "**Named contract - Frontmatter Quoting.** Governs frontmatter values.\n"
        "\n"
        "**Populating `write_set`.** Seed it only when the request names the files.\n"
        "\n"
        "**Named contract - Wrapped\nSection.** Governs the behavior.\n"
        "\n"
        "**Wrapped\n`write_set`.** Keeps inline code in the label.\n"
        "\n"
        "Example: `**Removed Section**` is the old syntax, quoted rather than declared.\n"
        "\n"
        "Example: `**Quoted\nLabel**` is also code, not a declaration.\n"
        "\n"
        "## Hook Install Internals (used by actions/setup-memory.md → memory-module)\n"
        "\n"
        "```text\n"
        "## Fenced Heading\n"
        "**Fenced\nLabel**\n"
        "```\n"
        "\n"
        "**Separate\n \t\nParagraphs**\n"
        "\n"
        # A line with an odd number of ** markers must not re-pair with the label that
        # starts the next line: a whole-document scan read "**two\n**" as one run and
        # then lost "Odd Count Label" (and named the prose between). Real shape from
        # actions/capture.md, where "Impact assessment" disappeared that way.
        "Note **one** and **two\n"
        "**Odd Count Label.** Declared on its own line after an odd-count line.\n"
        "- **Listed\nWrapped Label.** A wrapped label after a list marker.\n"
    )
    fixture_section_names = section_names_from_text(fixture_document)
    resolution_cases = [
        ("an exact heading resolves", "In-Progress Record (Step 1)", True),
        (
            # The failure this whole check exists for: the heading was renamed and the
            # citation still names the old one.
            "a near-miss heading is reported",
            "In-Progress Record (Step 2)",
            False,
        ),
        (
            "a heading resolves without its parenthetical qualifier",
            "Hook Install Internals",
            True,
        ),
        (
            "a bold label resolves without its trailing period",
            "Populating `write_set`",
            True,
        ),
        (
            "a bold label resolves without its declaration prefix",
            "Frontmatter Quoting",
            True,
        ),
        ("a name the target never says is reported", "Recovery Refusals (Step 1)", False),
        ("a heading inside a code fence is not a section", "Fenced Heading", False),
        ("a wrapped bold label resolves", "Wrapped Section", True),
        ("a wrapped label keeps inline code", "Wrapped `write_set`", True),
        ("a quoted wrapped label is not a section", "Quoted Label", False),
        ("a fenced wrapped label is not a section", "Fenced Label", False),
        ("a bold label cannot cross a blank line", "Separate Paragraphs", False),
        ("a label after an odd-count line resolves", "Odd Count Label", True),
        ("a wrapped label after a list marker resolves", "Listed Wrapped Label", True),
        ("the run an odd-count line would re-pair is not a section", "two Odd Count Label", False),
        (
            # Quoting a bold run is not declaring one. Collected from the raw line, this
            # satisfied any citation naming it.
            "a bold run inside inline code is not a section",
            "Removed Section",
            False,
        ),
    ]
    for fixture_name, cited_section, expected_resolution in resolution_cases:
        actual_resolution = section_name_resolves(cited_section, fixture_section_names)
        if actual_resolution != expected_resolution:
            fail(
                f"section citation resolution fixture {fixture_name!r}: expected "
                f"{expected_resolution!r}, got {actual_resolution!r}"
            )
            fixture_failures += 1

    if fixture_failures:
        raise SystemExit(1)


def run_parser_fixtures():
    parser_cases = [
        (
            "backtick fenced code",
            "[before](before.md)\n```markdown\n[hidden](missing-fence.md)\n```\n[after](after.md)\n",
            ["before.md", "after.md"],
        ),
        (
            "tilde fenced code",
            "~~~\n[hidden](missing-tilde.md)\n~~~\n[live](live.md)\n",
            ["live.md"],
        ),
        (
            "root backtick info string Goldmark differential",
            "```lang`invalid\n[live](visible.md)\n",
            ["visible.md"],
        ),
        (
            "invalid root backtick info string starts a paragraph",
            "```lang`invalid\n    [live](live-invalid-root-continuation.md)\n",
            ["live-invalid-root-continuation.md"],
        ),
        (
            "root tilde info strings may contain backticks",
            "~~~lang`valid\n"
            "[hidden](missing-tilde-info.md)\n"
            "~~~\n"
            "[live](live-after-tilde-info.md)\n",
            ["live-after-tilde-info.md"],
        ),
        (
            "root fence lookalike lines",
            "```markdown\n"
            "[hidden](missing-before-lookalike.md)\n"
            "``` trailing text\n"
            "[hidden](missing-after-lookalike.md)\n"
            "```\n"
            "[live](live-after-root-fence.md)\n",
            ["live-after-root-fence.md"],
        ),
        (
            "indented code",
            "    [hidden](missing-indent.md)\n\t[also hidden](missing-tab.md)\n   [live](live.md)\n",
            ["live.md"],
        ),
        (
            "effective-column indented code and paragraph continuation",
            " \t[hidden](missing-one-space-tab.md)\n"
            "  \t[hidden](missing-two-space-tab.md)\n"
            "   \t[hidden](missing-three-space-tab.md)\n\n"
            "active paragraph\n"
            "    [live](live-continuation.md)\n\n"
            "    [hidden](missing-code-block.md)\n",
            ["live-continuation.md"],
        ),
        (
            "bullet-list paragraph continuations",
            "- dash paragraph\n"
            "    [live](live-dash-continuation.md)\n"
            "+ plus paragraph\n"
            "    [live](live-plus-continuation.md)\n"
            "* star paragraph\n"
            "    [live](live-star-continuation.md)\n\n"
            "-\n"
            "    [hidden](missing-empty-bullet-code.md)\n\n"
            "- ```\n"
            "    [hidden](missing-list-fence-code.md)\n\n"
            "- paragraph before blank\n\n"
            "    [hidden](missing-blank-separated-bullet-code.md)\n",
            [
                "live-dash-continuation.md",
                "live-plus-continuation.md",
                "live-star-continuation.md",
            ],
        ),
        (
            "ordered-list paragraph continuations",
            "1. period paragraph\n"
            "    [live](live-period-continuation.md)\n"
            "2) parenthesis paragraph\n"
            "    [live](live-parenthesis-continuation.md)\n"
            "123456789. nine-digit paragraph\n"
            "    [live](live-nine-digit-continuation.md)\n\n"
            "1.\n"
            "    [hidden](missing-empty-ordered-code.md)\n\n"
            "3) paragraph before blank\n\n"
            "    [hidden](missing-blank-separated-ordered-code.md)\n",
            [
                "live-period-continuation.md",
                "live-parenthesis-continuation.md",
                "live-nine-digit-continuation.md",
            ],
        ),
        (
            "list-item fences with attached info strings",
            "- ```markdown\n"
            "  [hidden](missing-bullet-backtick-fence.md)\n"
            "  ```\n"
            "  [live](live-bullet-after-fence.md)\n"
            "1. ~~~text\n"
            "   [hidden](missing-ordered-tilde-fence.md)\n"
            "   ~~~\n"
            "   [live](live-ordered-after-fence.md)\n"
            "123456789) ```text\n"
            "           [hidden](missing-nine-digit-backtick-fence.md)\n"
            "           ```\n"
            "           [live](live-nine-digit-after-fence.md)\n"
            "  - ~~~markdown\n"
            "    [hidden](missing-nested-tilde-fence.md)\n"
            "    ~~~\n"
            "    [live](live-nested-after-fence.md)\n"
            "- ```lang`invalid\n"
            "    [live](live-invalid-list-fence-info.md)\n"
            "- paragraph\n"
            "    [live](live-list-paragraph-continuation.md)\n\n"
            "    - ```not-a-list-fence\n"
            "    [hidden](missing-indented-list-shaped-code.md)\n\n"
            "[live](live-after-indented-code.md)\n",
            [
                "live-bullet-after-fence.md",
                "live-ordered-after-fence.md",
                "live-nine-digit-after-fence.md",
                "live-nested-after-fence.md",
                "live-invalid-list-fence-info.md",
                "live-list-paragraph-continuation.md",
                "live-after-indented-code.md",
            ],
        ),
        (
            "unclosed list-item fences end at their container boundary",
            "- ```markdown\n"
            "  [hidden](missing-unclosed-bullet-fence.md)\n"
            "[live](live-after-unclosed-bullet-fence.md)\n"
            "1. ~~~text\n"
            "   [hidden](missing-unclosed-ordered-fence.md)\n"
            "[live](live-after-unclosed-ordered-fence.md)\n"
            "  - ```nested\n"
            "    [hidden](missing-unclosed-nested-fence.md)\n"
            "[live](live-after-unclosed-nested-fence.md)\n"
            "- ```markdown\n"
            "  [hidden](missing-over-indented-closer-content.md)\n"
            "      ```\n"
            "[live](live-after-over-indented-closer.md)\n",
            [
                "live-after-unclosed-bullet-fence.md",
                "live-after-unclosed-ordered-fence.md",
                "live-after-unclosed-nested-fence.md",
                "live-after-over-indented-closer.md",
            ],
        ),
        (
            "HTML comments",
            "[before](before.md) <!-- [hidden](missing-inline-comment.md) -->\n<!--\n`comment backtick` [hidden](missing-block-comment.md)\n--> [after](after.md)\n",
            ["before.md", "after.md"],
        ),
        (
            "unterminated HTML comment",
            "[before](before.md)\n<!-- [hidden](missing-eof-comment.md)\n",
            ["before.md"],
        ),
        (
            "inline code delimiter runs",
            "`` code `tick` and ```longer``` [hidden](missing-code.md) `` [live](live.md)\n",
            ["live.md"],
        ),
        (
            "escaped inline code delimiters",
            r"\`[live](live-escaped-backtick.md)\` "
            r"\\`[hidden](missing-even-backslash.md)\\` "
            "`[hidden](missing-ordinary-code.md)` "
            "``[hidden](missing-exact-run-code.md)``\n",
            ["live-escaped-backtick.md"],
        ),
        (
            "comment marker inside inline code",
            "`<!-- [hidden](missing-code-comment.md) -->` [live](live.md)\n",
            ["live.md"],
        ),
        (
            "escaped inline syntax",
            r"\[hidden](missing-open.md) [hidden\](missing-close.md) \\[live](even.md)" + "\n",
            ["even.md"],
        ),
        (
            "escaped link regions",
            r"\[hidden](missing-escaped-relative.md) "
            r"\[hidden](https://raw.githubusercontent.com/knews2019/skill-do-work/main/missing-escaped-url.md) "
            r"\\[live](live-even-relative.md) "
            r"\\[live](https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION)"
            + "\n",
            [
                "live-even-relative.md",
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
            ],
        ),
        (
            "odd-parity escaped closing-bracket inline links",
            r"[hidden\](https://raw.githubusercontent.com/knews2019/skill-do-work/main/missing-escaped-closing-bracket.md) "
            r"[live\\](https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION) "
            r"[live \] label](https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION) "
            r"[live [nested]](https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION)"
            + "\n"
            + r"[incomplete\](https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION"
            + "\n",
            [
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
            ],
        ),
        (
            "backslash-separated destination openers are not inline links",
            r"[hidden]\(https://raw.githubusercontent.com/knews2019/skill-do-work/main/missing-escaped-opening-parenthesis.md) "
            r"[hidden]\\(https://raw.githubusercontent.com/knews2019/skill-do-work/main/missing-even-opening-parenthesis.md) "
            r"[ordinary](https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION)"
            + "\n",
            [
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
            ],
        ),
        (
            "destination-opening parenthesis adjacency",
            r"[zero](zero-relative.md) "
            r"[one]\(missing-one-backslash-relative.md) "
            r"[two]\\(missing-two-backslash-relative.md) "
            r"[three]\\\(missing-three-backslash-relative.md) "
            r"[four]\\\\(missing-four-backslash-relative.md)"
            + "\n",
            [
                "zero-relative.md",
            ],
        ),
        (
            "escaped opening brackets inside live labels",
            r"\[hidden](missing-escaped-outer.md) "
            r"[\[live](live-escaped-opening-label.md) "
            r"[prefix \[content](live-escaped-opening-content.md)"
            + "\n",
            [
                "live-escaped-opening-label.md",
                "live-escaped-opening-content.md",
            ],
        ),
        (
            "escaped reference syntax",
            r"\[hidden]: missing-open.md" + "\n" + r"[hidden\]: missing-close.md" + "\n[live]: live.md\n",
            ["live.md"],
        ),
        (
            "escaped reference-definition regions",
            r"\[hidden]: https://raw.githubusercontent.com/knews2019/skill-do-work/main/missing-open-reference.md"
            + "\n"
            + r"[hidden\]: https://raw.githubusercontent.com/knews2019/skill-do-work/main/missing-close-reference.md"
            + "\n"
            + r"\\[live]: https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION"
            + "\n"
            + r"[live\\]: https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION"
            + "\n[live]: https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION\n",
            [
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
                "https://raw.githubusercontent.com/knews2019/skill-do-work/main/VERSION",
            ],
        ),
        (
            "published link forms",
            "[inline](inline.md) ![image](image.png)\n[bare]: bare.md\n[angle]: <angle.md>\n",
            ["inline.md", "image.png", "bare.md", "angle.md"],
        ),
        (
            "balanced and escaped destinations",
            r"[nested](docs/name(v1).md) [escaped](docs/name\(v2\).md) "
            r"[closing](docs/name\).md) [even](docs/name\\(v3).md)"
            + "\n",
            [
                "docs/name(v1).md",
                "docs/name(v2).md",
                "docs/name).md",
                r"docs/name\(v3).md",
            ],
        ),
        (
            "escaped destination punctuation",
            r"[punctuation](docs/file\!\#\[draft\].md) [backslash](docs/path\\leaf.md)" + "\n",
            ["docs/file!#[draft].md", r"docs/path\leaf.md"],
        ),
    ]

    fixture_failures = 0
    for fixture_name, fixture_markdown, expected_targets in parser_cases:
        masked_markdown = strip_markdown_code(fixture_markdown)
        if len(masked_markdown) != len(fixture_markdown):
            fail(f"parser fixture {fixture_name!r}: masking changed source offsets")
            fixture_failures += 1
        if [
            character_index
            for character_index, character in enumerate(masked_markdown)
            if character == "\n"
        ] != [
            character_index
            for character_index, character in enumerate(fixture_markdown)
            if character == "\n"
        ]:
            fail(f"parser fixture {fixture_name!r}: masking changed line offsets")
            fixture_failures += 1
        actual_targets = [
            normalize_markdown_target(target)
            for _, _, target in markdown_targets(masked_markdown)
        ]
        if actual_targets != expected_targets:
            fail(
                f"parser fixture {fixture_name!r}: expected {expected_targets!r}, "
                f"got {actual_targets!r}"
            )
            fixture_failures += 1

    if fixture_failures:
        raise SystemExit(1)


def is_dynamic_target(target):
    return any(marker in target for marker in ("{", "}", "<", ">", "$"))


def resolve_installed_target(installed_path, modules):
    for source_root, destination_root in modules:
        try:
            relative_path = installed_path.relative_to(destination_root)
        except ValueError:
            continue
        return source_root / relative_path
    return None


citation_lead = re.compile(r"^(?:\.\./)*")
citation_shape = re.compile(r"(?:\.\./)*(?:[A-Za-z0-9._-]+/)+[A-Za-z0-9._-]*")
fenced_annotation = re.compile(r"(?:#|<!--)(.*)$")


def citation_candidate_tokens(markdown_text):
    # Every path-shaped token a reader of THIS file is expected to resolve from this
    # file's own directory, as (offset, token) pairs indexing the raw text. The class
    # is drawn by what a citation is, not by the punctuation around it (REQ-269), so
    # this deliberately does not gate on backticks, on a leading ../, or on a fence:
    #
    #   - prose text, inline code spans, and HTML comment interiors all contribute.
    #     A comment's interior is plain agent-facing text, so it contributes whole —
    #     not only its backticked runs, which is what hid three bare citations.
    #   - a fenced or indented block contributes its ANNOTATIONS but not its payload.
    #     That is REQ-249's stated rationale applied as the condition instead of as
    #     the fence character: the payload is content that lands in some other file,
    #     while a `#` or `<!--` annotation beside it is documentation addressed to
    #     the reader of this file, and its paths are citations from here.
    masked_line_ranges = []
    rendered_text = "".join(mask_block_code(markdown_text, masked_line_ranges))

    scanned_upto = 0
    for region_kind, region_start, region_end, marker_length in inline_code_regions(
        rendered_text
    ):
        yield from citation_tokens_in(rendered_text, scanned_upto, region_start)
        if region_kind == "comment":
            yield from citation_tokens_in(rendered_text, region_start, region_end)
        else:
            content_start = region_start + marker_length
            content_end = region_end - marker_length
            yield from citation_tokens_in(rendered_text, content_start, content_end)
        scanned_upto = region_end
    yield from citation_tokens_in(rendered_text, scanned_upto, len(rendered_text))

    for line_start, line_end in masked_line_ranges:
        annotation_match = fenced_annotation.search(markdown_text, line_start, line_end)
        if annotation_match is None:
            continue
        yield from citation_tokens_in(
            markdown_text, annotation_match.start(1), annotation_match.end(1)
        )


def citation_tokens_in(text, region_start, region_end):
    # The path-shaped prefix of each whitespace-delimited token in [start, end).
    # Matching the shape beats stripping punctuation off the ends: it stops at the
    # closing backtick, quote, bracket or possessive on its own, and it never eats
    # the leading ../ that a strip of "." would.
    for token_match in re.finditer(r"\S+", text[region_start:region_end]):
        raw_token = token_match.group(0)
        opening_punctuation = len(raw_token) - len(raw_token.lstrip("`*_([\"'"))
        # Anchored, never a mid-token search: a path is a citation from HERE only when
        # it starts the token. Anything preceding it is a different root the reader is
        # told to resolve from instead — <skill-root>/, <suite-root>/, .claude/skills/ —
        # and a mid-token match would report the tail of such a path as a broken
        # relative citation it never was.
        shape_match = citation_shape.match(raw_token, opening_punctuation)
        if shape_match is None or not shape_match.group(0):
            continue
        yield (
            region_start + token_match.start() + shape_match.start(),
            shape_match.group(0),
        )


def path_is_within(candidate_path, root_path):
    try:
        candidate_path.relative_to(root_path)
    except ValueError:
        return False
    return True


def owning_manifest_module(source_directory, modules):
    for source_root, destination_root in modules:
        try:
            source_directory.relative_to(source_root)
        except ValueError:
            continue
        return source_root, destination_root
    return None


def citation_target_candidates(token):
    exact_target = token.split("#")[0]
    yield pathlib.PurePosixPath(exact_target)
    if exact_target.endswith("."):
        yield pathlib.PurePosixPath(exact_target[:-1])


def cross_package_target_resolves(
    relative_target, source_directory, installed_directory, modules, path_exists
):
    source_target = pathlib.PurePosixPath(
        os.path.normpath((source_directory / relative_target).as_posix())
    )
    if ".." in source_target.parts or not path_exists(source_target):
        source_resolves = False
    else:
        source_resolves = True

    installed_target = pathlib.PurePosixPath(
        os.path.normpath((installed_directory / relative_target).as_posix())
    )
    installed_source_target = resolve_installed_target(installed_target, modules)
    installed_resolves = (
        installed_source_target is not None and path_exists(installed_source_target)
    )
    return source_resolves, installed_resolves, source_target


def should_check_same_package(markdown_path, source_root):
    return markdown_path != source_root / "CHANGELOG.md"


def same_package_target_resolves(
    relative_target,
    has_lead,
    source_directory,
    installed_directory,
    owning_module,
    path_exists,
):
    source_root, destination_root = owning_module
    source_base = source_directory if has_lead else source_root
    installed_base = installed_directory if has_lead else destination_root
    source_target = pathlib.PurePosixPath(
        os.path.normpath((source_base / relative_target).as_posix())
    )
    installed_target = pathlib.PurePosixPath(
        os.path.normpath((installed_base / relative_target).as_posix())
    )

    source_contained = path_is_within(source_target, source_root)
    installed_contained = path_is_within(installed_target, destination_root)
    source_resolves = source_contained and path_exists(source_target)
    installed_source_target = None
    if installed_contained:
        installed_relative = installed_target.relative_to(destination_root)
        installed_source_target = source_root / installed_relative
    installed_resolves = (
        installed_source_target is not None and path_exists(installed_source_target)
    )
    return (
        source_resolves,
        installed_resolves,
        source_contained,
        installed_contained,
        source_target,
    )


def unresolved_topologies(resolution_pairs):
    source_resolves = any(pair[0] for pair in resolution_pairs)
    installed_resolves = any(pair[1] for pair in resolution_pairs)
    return [
        topology_name
        for topology_name, resolves in (
            ("source", source_resolves),
            ("installed", installed_resolves),
        )
        if not resolves
    ]


def citation_messages(
    span_text,
    source_directory,
    installed_directory,
    package_parent,
    modules,
    same_package_content_directories,
    path_exists,
    same_package_check_enabled=True,
    cited_section=None,
    read_section_names=None,
):
    stripped_span = span_text.strip()
    if not stripped_span:
        return []
    token = stripped_span.split()[0]
    lead_match = citation_lead.match(token)
    if lead_match is None or is_dynamic_target(token):
        return []
    has_lead = lead_match.end() > 0
    tail_text = token[lead_match.end() :].split("#")[0]
    if not tail_text:
        return []
    tail_path = pathlib.PurePosixPath(tail_text)
    package_directory_names = {source_root.name for source_root, _ in modules}

    # Cross-package classification comes first and always terminates this arm. In
    # particular, the core package's consumer-state ambiguity must not fall through
    # and become a same-package ../ citation merely because its skip returns no error.
    if tail_path.parts[0] in package_directory_names:
        if tail_path.parts[0] == consumer_queue_directory and (
            not has_lead
            or (
                ".." not in tail_path.parts
                and not path_exists(package_parent / tail_path)
            )
        ):
            return []
        resolution_pairs = []
        for relative_target in citation_target_candidates(token):
            resolution_pair = cross_package_target_resolves(
                relative_target,
                source_directory,
                installed_directory,
                modules,
                path_exists,
            )
            resolution_pairs.append(resolution_pair)
            if resolution_pair[0] and resolution_pair[1]:
                return section_failure_messages(
                    cited_section, resolution_pair[2], read_section_names
                )
        missing_locations = unresolved_topologies(resolution_pairs[-1:])
        return [
            "cross-package citation does not resolve in "
            f"{' and '.join(missing_locations)} topology: {token}"
        ]

    # Same-package grammar comes from immediate content-directory names that are
    # actually present in the manifest modules. Leadless citations resolve from the
    # owning package root; ../-led citations resolve from the citing directory.
    if tail_path.parts[0] not in same_package_content_directories:
        return []

    owning_module = owning_manifest_module(source_directory, modules)
    if owning_module is None:
        if not same_package_check_enabled:
            return []
        return [f"same-package citation has no owning manifest module: {token}"]

    resolution_results = []
    for relative_target in citation_target_candidates(token):
        resolution_result = same_package_target_resolves(
            relative_target,
            has_lead,
            source_directory,
            installed_directory,
            owning_module,
            path_exists,
        )
        resolution_results.append(resolution_result)
        if resolution_result[0] and resolution_result[1]:
            # The section half is checked even where the path half is switched off (a
            # package-root CHANGELOG.md): path checking is off there because a historical
            # entry may name a file that has since gone, and that reason does not reach a
            # citation whose file is still present and only whose section name is stale.
            return section_failure_messages(
                cited_section, resolution_result[4], read_section_names
            )

    if not same_package_check_enabled:
        return []

    source_contained = any(result[2] for result in resolution_results)
    installed_contained = any(result[3] for result in resolution_results)
    if not source_contained or not installed_contained:
        escaped_topologies = [
            topology_name
            for topology_name, contained in (
                ("source", source_contained),
                ("installed", installed_contained),
            )
            if not contained
        ]
        return [
            "same-package citation escapes its owning package in "
            f"{' and '.join(escaped_topologies)} topology: {token}"
        ]

    missing_locations = unresolved_topologies(
        [(resolution_results[-1][0], resolution_results[-1][1])]
    )
    return [
        "same-package citation does not resolve in "
        f"{' and '.join(missing_locations)} topology: {token}"
    ]


def run_citation_surface_fixtures():
    # REQ-269. The predicate above decides whether a token is a citation; this decides
    # which tokens it ever sees. Both halves were marker-bounded, so both are pinned.
    surface_document = (
        "Prose cites do-work-toolbox/actions/inspect.md bare.\n"
        "<!-- A comment cites do-work-knowledge/actions/bkb.md bare. -->\n"
        "A rooted path <skill-root>/../do-work/scripts/tool.sh is not from here.\n"
        "A project path <project-root>/actions/missing.md is not from here.\n"
        "An installed path .claude/skills/do-work/SKILL.md is not from here either.\n"
        "```yaml\n"
        "field: value   # annotated with ../do-work-board/actions/board.md\n"
        "payload: ../do-work/actions/work.md\n"
        "```\n"
    )
    surfaced = {token for _, token in citation_candidate_tokens(surface_document)}
    expected_present = {
        # bare, unbackticked, in prose — the backtick was never the rule
        "do-work-toolbox/actions/inspect.md",
        # bare inside an HTML comment — comment interiors are agent-facing plain text,
        # and scanning only their backticked runs is what hid three live citations
        "do-work-knowledge/actions/bkb.md",
        # an annotation beside a fenced payload documents THIS file, so its paths are
        # citations from here — REQ-249's rationale applied instead of its fence
        "../do-work-board/actions/board.md",
    }
    expected_absent = {
        # rooted at a placeholder, so the reader resolves it from there, not from here
        "../do-work/scripts/tool.sh",
        "actions/missing.md",
        # the fenced payload itself lands in another file — this is the half of
        # REQ-249's exemption that survives, kept for its reason rather than its fence
        "../do-work/actions/work.md",
    }
    missing = sorted(expected_present - surfaced)
    leaked = sorted(token for token in expected_absent if token in surfaced)
    if missing or leaked:
        fail(
            f"citation surface fixtures missed {missing!r} and leaked {leaked!r} "
            f"(surfaced {sorted(surfaced)!r})"
        )
        raise SystemExit(1)


def run_citation_fixtures():
    # The live corpus is all-correct after the REQ-249 sweep, so without these the
    # failure branch would never execute anywhere.
    fixture_modules = [
        (
            pathlib.PurePosixPath("skills/do-work"),
            pathlib.PurePosixPath(".claude/skills/do-work"),
        ),
        (
            pathlib.PurePosixPath("skills/do-work-board"),
            pathlib.PurePosixPath(".claude/skills/do-work-board"),
        ),
    ]
    fixture_files = {
        "skills/do-work/actions/work.md",
        "skills/do-work-board/actions/board.md",
        "skills/do-work-board/actions/exact.md.",
        "skills/do-work-board/actions/outside.md",
        "skills/do-work-board/CHANGELOG.md",
        "skills/do-work-board/docs/guide.md",
        "skills/actions/outside.md",
    }
    fixture_content_directories = {"actions", "docs"}
    fixture_cases = [
        ("wrong-depth citation must fail", "../do-work/actions/work.md", True),
        ("literal citation must pass", "../../do-work/actions/work.md", False),
        (
            "invocation arguments never join the path",
            "../../do-work/actions/work.md --flag <value>",
            False,
        ),
        (
            "consumer-state do-work path is not a citation",
            "../../do-work/archive/UR-005/REQ-042-auth-fix.md#lessons-learned",
            False,
        ),
        ("non-package lead is not a citation", "../lib/helpers.md", False),
        ("templated token is skipped", "../<repo>-worktrees/worktree-agent-REQ", False),
        (
            "citing a deleted non-core file must still fail",
            "../../do-work-board/actions/gone.md",
            True,
        ),
        (
            # REQ-269. The lead is not the rule: a bare token whose first segment names
            # a non-core package is a citation, and it resolves from this file's own
            # directory like any other. Three of these sat in shipped text because the
            # predicate required a ../ that a citation never needed.
            "bare non-core citation must fail",
            "do-work-board/actions/board.md",
            True,
        ),
        (
            # The one ambiguity that survives, and the reason it is narrowed to the
            # core package alone: do-work/ is also the consumer's queue root, so a bare
            # do-work/ token is that project's own state and must never be probed.
            "bare consumer-state do-work path is not a citation",
            "do-work/queue/REQ-042-auth-fix.md",
            False,
        ),
        (
            # A ../-led core citation is unchanged by the lead becoming optional: it
            # was checked before REQ-269 and is checked the same way after.
            "core citation with a lead still resolves",
            "../../do-work/actions/work.md",
            False,
        ),
        (
            # Interior ../ segments survive the lead strip, so an escaping tail could
            # both probe the filesystem above the repository root and be silently
            # absorbed by the consumer-queue skip. It must fail as a citation instead.
            "escaping do-work tail is a failing citation, not a consumer-state skip",
            "../../do-work/../../../elsewhere.md",
            True,
        ),
        (
            "leadless same-package citation resolves from the package root",
            "actions/board.md",
            False,
        ),
        (
            "missing leadless same-package citation must fail",
            "actions/gone.md",
            True,
        ),
        (
            "led same-package citation resolves from the citing directory",
            "../docs/guide.md",
            False,
        ),
        (
            "missing led same-package citation must fail",
            "../docs/gone.md",
            True,
        ),
        (
            "led same-package citation cannot escape its owning package",
            "../../actions/gone.md",
            True,
        ),
        (
            "an explicit project root is never a same-package citation",
            "<project-root>/docs/missing.md",
            False,
        ),
        (
            "one sentence period is retried after the exact target is missing",
            "actions/board.md.",
            False,
        ),
        (
            "an exact filename ending in a period wins before fallback",
            "actions/exact.md.",
            False,
        ),
        (
            "only one terminal period is retried",
            "actions/board.md..",
            True,
        ),
    ]
    for fixture_name, fixture_span, expect_failure in fixture_cases:
        fixture_messages = citation_messages(
            fixture_span,
            pathlib.PurePosixPath("skills/do-work-board/actions"),
            pathlib.PurePosixPath(".claude/skills/do-work-board/actions"),
            pathlib.PurePosixPath("skills"),
            fixture_modules,
            fixture_content_directories,
            lambda candidate: candidate.as_posix() in fixture_files,
        )
        if bool(fixture_messages) != expect_failure:
            fail(
                f"citation fixture {fixture_name!r} produced "
                f"{fixture_messages!r}"
            )
            raise SystemExit(1)

    period_probe_paths = []

    def record_period_probe(candidate):
        period_probe_paths.append(candidate.as_posix())
        return candidate.as_posix() in fixture_files

    exact_period_messages = citation_messages(
        "actions/exact.md.",
        pathlib.PurePosixPath("skills/do-work-board/actions"),
        pathlib.PurePosixPath(".claude/skills/do-work-board/actions"),
        pathlib.PurePosixPath("skills"),
        fixture_modules,
        fixture_content_directories,
        record_period_probe,
    )
    if exact_period_messages or "skills/do-work-board/actions/exact.md" in period_probe_paths:
        fail(
            "citation fixture must accept an exact period-ending filename before "
            f"probing fallback; probed {period_probe_paths!r}"
        )
        raise SystemExit(1)

    package_changelog_messages = citation_messages(
        "actions/gone.md",
        pathlib.PurePosixPath("skills/do-work-board"),
        pathlib.PurePosixPath(".claude/skills/do-work-board"),
        pathlib.PurePosixPath("skills"),
        fixture_modules,
        fixture_content_directories,
        lambda candidate: candidate.as_posix() in fixture_files,
        same_package_check_enabled=should_check_same_package(
            pathlib.PurePosixPath("skills/do-work-board/CHANGELOG.md"),
            pathlib.PurePosixPath("skills/do-work-board"),
        ),
    )
    nested_changelog_messages = citation_messages(
        "actions/gone.md",
        pathlib.PurePosixPath("skills/do-work-board/docs"),
        pathlib.PurePosixPath(".claude/skills/do-work-board/docs"),
        pathlib.PurePosixPath("skills"),
        fixture_modules,
        fixture_content_directories,
        lambda candidate: candidate.as_posix() in fixture_files,
        same_package_check_enabled=should_check_same_package(
            pathlib.PurePosixPath("skills/do-work-board/docs/CHANGELOG.md"),
            pathlib.PurePosixPath("skills/do-work-board"),
        ),
    )
    if package_changelog_messages or not nested_changelog_messages:
        fail(
            "citation fixtures must exclude only a package-root CHANGELOG.md "
            "from same-package checking"
        )
        raise SystemExit(1)

    installed_resolution_messages = citation_messages(
        "../docs/guide.md",
        pathlib.PurePosixPath("skills/do-work-board/actions"),
        pathlib.PurePosixPath(".claude/skills/do-work-board/wrong/actions"),
        pathlib.PurePosixPath("skills"),
        fixture_modules,
        fixture_content_directories,
        lambda candidate: candidate.as_posix() in fixture_files,
    )
    if not installed_resolution_messages or "installed topology" not in installed_resolution_messages[0]:
        fail(
            "citation fixture for installed same-package resolution produced "
            f"{installed_resolution_messages!r}"
        )
        raise SystemExit(1)

    containment_cases = [
        (
            "source",
            pathlib.PurePosixPath("skills/do-work-board/actions"),
            pathlib.PurePosixPath(
                ".claude/skills/do-work-board/nested/actions"
            ),
        ),
        (
            "installed",
            pathlib.PurePosixPath("skills/do-work-board/nested/actions"),
            pathlib.PurePosixPath(".claude/skills/do-work-board/actions"),
        ),
    ]
    for escaped_topology, source_directory, installed_directory in containment_cases:
        containment_messages = citation_messages(
            "../../actions/outside.md",
            source_directory,
            installed_directory,
            pathlib.PurePosixPath("skills"),
            fixture_modules,
            fixture_content_directories,
            lambda candidate: candidate.as_posix() in fixture_files,
        )
        expected_fragment = (
            "same-package citation escapes its owning package in "
            f"{escaped_topology} topology"
        )
        if not containment_messages or expected_fragment not in containment_messages[0]:
            fail(
                f"citation fixture for {escaped_topology} containment produced "
                f"{containment_messages!r}"
            )
            raise SystemExit(1)


def path_is_tracked(relative_path, tracked_paths):
    normalized = relative_path.as_posix()
    return normalized in tracked_paths


export_status_cache = {}


def path_is_exported(relative_path):
    cache_key = relative_path.as_posix()
    if cache_key in export_status_cache:
        return export_status_cache[cache_key]
    path_parts = relative_path.parts
    for depth in range(1, len(path_parts) + 1):
        candidate = pathlib.PurePosixPath(*path_parts[:depth]).as_posix()
        attribute = git_output("check-attr", "export-ignore", "--", candidate).decode("utf-8", "replace")
        if attribute.rstrip().endswith(": set"):
            export_status_cache[cache_key] = False
            return False
    export_status_cache[cache_key] = True
    return True


def validate_first_party_url(target, tracked_paths):
    parsed = urllib.parse.urlsplit(target)
    decoded_path = urllib.parse.unquote(parsed.path)
    raw_prefix = f"/{repository_slug}/main/"
    blob_prefix = f"/{repository_slug}/blob/main/"

    if parsed.netloc == "raw.githubusercontent.com" and not decoded_path.startswith(raw_prefix):
        return "raw target must use the canonical repository main branch"
    if parsed.netloc == "raw.githubusercontent.com":
        repository_path = pathlib.PurePosixPath(decoded_path[len(raw_prefix) :])
        if not path_is_tracked(repository_path, tracked_paths):
            return "raw target is not a tracked live file"
        if not path_is_exported(repository_path):
            return "raw target is export-ignored"
    elif parsed.netloc == "github.com" and decoded_path.startswith(f"/{repository_slug}/blob/") and not decoded_path.startswith(blob_prefix):
        return "blob target must use the canonical repository main branch"
    elif parsed.netloc == "github.com" and decoded_path.startswith(blob_prefix):
        repository_path = pathlib.PurePosixPath(decoded_path[len(blob_prefix) :])
        if not path_is_tracked(repository_path, tracked_paths):
            return "blob target is not tracked"
    return None


run_parser_fixtures()
run_anchor_slug_fixtures()
run_anchor_topology_fixtures()
run_section_citation_fixtures()
run_citation_surface_fixtures()
run_citation_fixtures()
modules = read_manifest()
same_package_content_directories = present_module_content_directories(modules)
tracked_paths = {
    os.fsdecode(path_bytes)
    for path_bytes in git_output("ls-files", "-z").split(b"\0")
    if path_bytes and (repo_root / os.fsdecode(path_bytes)).exists()
}

markdown_paths = []
for source_root, _ in modules:
    source_prefix = source_root.as_posix() + "/"
    markdown_paths.extend(
        pathlib.PurePosixPath(path)
        for path in tracked_paths
        if path.startswith(source_prefix)
        and path.lower().endswith(".md")
        and path_is_exported(pathlib.PurePosixPath(path))
    )

broken_references = 0
for markdown_path in sorted(set(markdown_paths), key=lambda path: path.as_posix()):
    source_file = repo_root / markdown_path
    try:
        raw_markdown_text = source_file.read_text(encoding="utf-8")
    except (OSError, UnicodeError) as error:
        fail(f"cannot inspect {markdown_path}: {error}")
        broken_references += 1
        continue
    markdown_text = strip_markdown_code(raw_markdown_text)

    owning_module = next(
        (module for module in modules if markdown_path.is_relative_to(module[0])),
        None,
    )
    if owning_module is None:
        continue
    source_root, destination_root = owning_module
    installed_file = destination_root / markdown_path.relative_to(source_root)

    for target_start, _, target in markdown_targets(markdown_text):
        line_number = markdown_text.count("\n", 0, target_start) + 1
        target = normalize_markdown_target(target)
        if not target or is_dynamic_target(target):
            continue

        parsed = urllib.parse.urlsplit(target)
        if parsed.scheme:
            url_error = validate_first_party_url(target, tracked_paths)
            if url_error:
                fail(f"{markdown_path}:{line_number}: {url_error}: {target}")
                broken_references += 1
            continue
        if target.startswith("/"):
            continue

        decoded_target = urllib.parse.unquote(parsed.path)
        if not decoded_target:
            if not parsed.fragment:
                continue
            # A bare #fragment names the file that carries it. Resolving it as this
            # file's own name sends it through the same target-and-anchor machinery
            # as every other relative link, in both topologies.
            decoded_target = markdown_path.name
        relative_target = pathlib.PurePosixPath(decoded_target)
        source_target = pathlib.PurePosixPath(os.path.normpath((markdown_path.parent / relative_target).as_posix()))
        installed_target = pathlib.PurePosixPath(os.path.normpath((installed_file.parent / relative_target).as_posix()))
        # os.path.normpath clamps nothing: enough ../ segments walk a target above the
        # repository root, and every path this checker stats or reads must stay inside
        # it. Escapes fail here, before any filesystem access outside the repository.
        if ".." in source_target.parts or ".." in installed_target.parts:
            fail(
                f"{markdown_path}:{line_number}: relative target escapes the "
                f"repository root: {target}"
            )
            broken_references += 1
            continue
        installed_source_target = resolve_installed_target(installed_target, modules)

        missing_locations = []
        if not (repo_root / source_target).exists():
            missing_locations.append("source")
        if (
            installed_source_target is None
            or not (repo_root / installed_source_target).exists()
            or not path_is_exported(installed_source_target)
        ):
            missing_locations.append("installed")
        if missing_locations:
            fail(
                f"{markdown_path}:{line_number}: relative target is missing in "
                f"{' and '.join(missing_locations)} topology: {target}"
            )
            broken_references += 1
            continue

        # Anchor resolution is keyed on a condition, never on a list of files or link
        # forms: a link is anchor-checked exactly when it survived the skips above and
        # carries both a fragment and a Markdown target. Everything skipped is skipped
        # because this checker cannot resolve it without leaving the repository or
        # guessing — a scheme'd URL (http(s), mailto, anything else) is not read; a
        # root-absolute or templated target has no single on-disk meaning; and a
        # heading only exists in Markdown, so a fragment on any other suffix is an
        # application's own addressing scheme.
        # Anchors resolve against ATX headings, which is what this repository writes; a
        # heading declared any other way reports here as a missing anchor.
        anchor = urllib.parse.unquote(parsed.fragment)
        if not anchor or relative_target.suffix.lower() != ".md":
            continue

        # Both resolved targets are known to exist here: the missing-target branch above
        # continues before this point, and it reports a None installed target as missing.
        for anchor_message in anchor_failure_messages(
            anchor,
            link_topology_targets(source_target, installed_source_target),
            lambda resolved_target: heading_anchor_slugs(repo_root / resolved_target),
        ):
            fail(f"{markdown_path}:{line_number}: {anchor_message}: {target}")
            broken_references += 1

    for span_offset, span_content in citation_candidate_tokens(raw_markdown_text):
        for citation_message in citation_messages(
            span_content,
            markdown_path.parent,
            installed_file.parent,
            source_root.parent,
            modules,
            same_package_content_directories,
            lambda candidate: (repo_root / candidate).exists(),
            same_package_check_enabled=should_check_same_package(
                markdown_path, source_root
            ),
            cited_section=cited_arrow_section(
                raw_markdown_text, span_offset + len(span_content)
            ),
            read_section_names=lambda resolved_target: target_section_names(
                repo_root / resolved_target
            ),
        ):
            span_line_number = raw_markdown_text.count("\n", 0, span_offset) + 1
            fail(f"{markdown_path}:{span_line_number}: {citation_message}")
            broken_references += 1

root_changelog = repo_root / "CHANGELOG.md"
installed_changelog = repo_root / "skills/do-work/CHANGELOG.md"
changelog_mismatch = root_changelog.read_bytes() != installed_changelog.read_bytes()
if changelog_mismatch:
    fail("skills/do-work/CHANGELOG.md is not byte-identical to root CHANGELOG.md")

if broken_references or changelog_mismatch:
    print(
        "shipped package reference contract: FAIL "
        f"({broken_references} broken reference(s), "
        f"changelog mirror {'differs' if changelog_mismatch else 'matches'})",
        file=sys.stderr,
    )
    raise SystemExit(1)

print("shipped package reference contract: PASS")
PY
