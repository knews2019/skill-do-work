package toolboxcommands

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The catalog is derived: every run rebuilds it from the bundles, so it never needs hand edits and
// never breaks the rule that published bundles are immutable (ai-report-organize is the one
// exception: it moves bundles into month folders and rewrites links to them).
const (
	reportIndexGenerator    = "do-work-cli ai-report-index"
	reportIndexMarker       = `<meta name="generator" content="` + reportIndexGenerator + `">`
	reportsFolder           = "ai-reports"
	reportCatalogFile       = reportsFolder + "/catalog.json"
	reportIndexPageFile     = reportsFolder + "/index.html"
	reportVersionGroupsFile = reportsFolder + "/version-groups.json"
)

// Entry files in pick order; after these come the first .html, then the first .md, by name.
var reportEntryNames = []string{"index.html", "index.md", "README.md", "prompt.md", "report.md"}

// Kinds recognised in a folder name when the entry has no ai-report-kind meta. Illustrative, not a
// closed list: the meta always wins, and a kind missing here only falls back to "unknown".
var reportKnownKinds = []string{"proposal", "root-cause", "architecture-report"}

var (
	reportDatePattern     = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})(?:_(\d{4}|\d{6}))?(?:\D|$)`)
	reportLinkedIDPattern = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9])((?:UR|REQ)-\d+)`)
	reportTopicIDPattern  = regexp.MustCompile(`(?i)^(UR|REQ)-(\d+)$`)
	reportTitleTag        = regexp.MustCompile(`(?is)<title(?:\s[^>]*)?>(.*?)</title>`)
	reportHeadingTag      = regexp.MustCompile(`(?is)<h[1-6](?:\s[^>]*)?>(.*?)</h[1-6]>`)
	reportMarkdownHeading = regexp.MustCompile(`(?m)^#{1,6}[ \t]+(.+)$`)
	reportMetaTag         = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	reportMetaAttribute   = regexp.MustCompile(`(?is)\b(name|content)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	reportMarkupTag       = regexp.MustCompile(`<[^>]*>`)
	reportMonthPattern    = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])(_[0-9]+-reports?)?$`)
)

// reportSecondOpinionPagePattern is the name shape of a published second-opinion page, tree or plain.
// Staging pages start with a dot and never match. The catalog and the publisher share it.
var reportSecondOpinionPagePattern = regexp.MustCompile(`^index-[A-Za-z0-9][A-Za-z0-9._-]*\.html$`)

// reportMonthFolder reports whether a direct child of ai-reports/ named name is a month folder: a
// container that holds the bundles of one finished month, never a bundle itself. The canonical
// names are YYYY-MM_<N>-reports and YYYY-MM_1-report; plain YYYY-MM and a hand-made
// YYYY-MM_<N>-report or -reports with any N are read too. Whether N matches the bundle count is
// not checked here.
func reportMonthFolder(name string) bool {
	return reportMonthPattern.MatchString(name)
}

// reportBundleFolder reports whether a slash path from the project root names the place of a report
// bundle: directly under ai-reports/ or under a month folder. A month folder is a container, never a
// bundle, and a name with a leading dot is a staging folder. The path is not cleaned first.
func reportBundleFolder(relative string) bool {
	parts := strings.Split(relative, "/")
	name := parts[len(parts)-1]
	if parts[0] != reportsFolder || strings.HasPrefix(name, ".") {
		return false
	}
	return len(parts) == 2 && !reportMonthFolder(name) || len(parts) == 3 && reportMonthFolder(parts[1])
}

type reportCatalog struct {
	Generator string         `json:"generator"`
	Bundles   []reportBundle `json:"bundles"`
}

// reportBundle field names are read by ai-report revise (path, date, supersedes, superseded_by).
type reportBundle struct {
	Path         string   `json:"path"`
	Entry        string   `json:"entry"`
	Title        string   `json:"title"`
	Date         string   `json:"date"`
	Kind         string   `json:"kind"`
	LinkedIDs    []string `json:"linked_ids"`
	Verdict      string   `json:"verdict"`
	Supersedes   string   `json:"supersedes"`
	SupersededBy string   `json:"superseded_by"`
	GroupedUnder string   `json:"grouped_under,omitempty"` // presentation only, never redirects revision or second-opinion requests
	// SecondOpinions is always an array in the JSON, never null.
	SecondOpinions []reportSecondOpinionPage `json:"second_opinions"`
}

// reportSecondOpinionPage holds the raw ai-report-second-opinion-* meta values; empty when absent.
type reportSecondOpinionPage struct {
	Page   string `json:"page"`
	TreeID string `json:"tree_id"`
	Preset string `json:"preset"`
	Model  string `json:"model"`
	Date   string `json:"date"`
}

func handleAIReportIndex(ctx commandruntime.ExecutionContext, args []string) resultmodel.CommandResult {
	if len(args) == 0 {
		// The hint lives here, not in reportIndexWrite, so organize's own catalog step never prints it.
		result := reportIndexWrite(ctx.RepositoryRoot)
		if result.Outcome != resultmodel.OutcomeSuccess {
			return result
		}
		if hint := ReportOrganizeHint(ctx.RepositoryRoot); hint != "" {
			text := *result.ExactTextOutput + hint + "\n"
			result.ExactTextOutput = &text
		}
		return result
	}
	if len(args) >= 2 && args[0] == "--find" {
		if topic := strings.TrimSpace(strings.Join(args[1:], " ")); topic != "" {
			return reportIndexFind(ctx.RepositoryRoot, topic)
		}
	}
	// --check is the report writers' seam: the rebuild line or nothing, never a write.
	if len(args) == 2 && args[0] == "--check" {
		if bundle := strings.TrimSuffix(strings.TrimSpace(args[1]), "/"); bundle != "" {
			return exactOutputResult(reportIndexCheck(ctx.RepositoryRoot, bundle), nil)
		}
	}
	return usageResult(CommandAIReportIndex, "these index options do not form one valid request")
}

// reportIndexWalk treats every directory directly under ai-reports/ whose name does not start with
// "." as a bundle, whatever its naming style, except a month folder (reportMonthFolder), whose own
// such child directories are the bundles instead, one level deep only. Loose files and symbolic
// links are never bundles at either level, so a symlinked month folder is skipped.
func reportIndexWalk(repositoryRoot string) (bundles []reportBundle, present bool, err error) {
	entries, err := os.ReadDir(filepath.Join(repositoryRoot, reportsFolder))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if !reportMonthFolder(entry.Name()) {
			bundles = append(bundles, readReportBundle(repositoryRoot, entry.Name()))
			continue
		}
		children, err := os.ReadDir(filepath.Join(repositoryRoot, reportsFolder, entry.Name()))
		if err != nil {
			return nil, true, err
		}
		for _, child := range children {
			if child.IsDir() && !strings.HasPrefix(child.Name(), ".") {
				bundles = append(bundles, readReportBundle(repositoryRoot, entry.Name()+"/"+child.Name()))
			}
		}
	}
	sortReportBundles(bundles)
	byFolder := map[string]int{}
	for index, bundle := range bundles {
		byFolder[path.Base(bundle.Path)] = index
	}
	for index := range bundles {
		target, found := byFolder[path.Base(strings.TrimRight(filepath.ToSlash(bundles[index].Supersedes), "/"))]
		if bundles[index].Supersedes == "" || !found || target == index {
			continue
		}
		bundles[index].Supersedes = bundles[target].Path
		// Bundles are sorted newest first, so the first successor seen is the newest one.
		if bundles[target].SupersededBy == "" {
			bundles[target].SupersededBy = bundles[index].Path
		}
	}
	return bundles, true, nil
}

func sortReportBundles(bundles []reportBundle) {
	sort.SliceStable(bundles, func(i, j int) bool {
		left, right := bundles[i], bundles[j]
		if left.Date != right.Date {
			return left.Date > right.Date
		}
		return left.Path < right.Path
	})
}

func reportBundleDate(folder string) string {
	match := reportDatePattern.FindStringSubmatch(folder)
	if match == nil {
		return ""
	}
	date := match[1]
	if len(match[2]) >= 4 {
		date += "T" + match[2][0:2] + ":" + match[2][2:4]
	}
	if len(match[2]) == 6 {
		date += ":" + match[2][4:6]
	}
	return date
}

// readReportBundle reads the bundle at ai-reports/<relative>, where relative is <folder> or
// <month folder>/<folder>. The date, kind, linked ids and default title come from <folder> alone.
func readReportBundle(repositoryRoot, relative string) reportBundle {
	folder := path.Base(relative)
	bundle := reportBundle{Path: reportsFolder + "/" + relative, Title: folder, Date: reportBundleDate(folder), Kind: "unknown", LinkedIDs: []string{}, SecondOpinions: []reportSecondOpinionPage{}}
	entryName := pickReportEntry(filepath.Join(repositoryRoot, reportsFolder, relative))
	metas := map[string]string{}
	if entryName != "" {
		bundle.Entry = bundle.Path + "/" + entryName
		content, err := os.ReadFile(filepath.Join(repositoryRoot, reportsFolder, relative, entryName))
		if err == nil {
			title := ""
			if strings.EqualFold(filepath.Ext(entryName), ".html") {
				metas = readReportMetas(content)
				if match := reportTitleTag.FindSubmatch(content); match != nil {
					title = cleanReportText(string(match[1]))
				}
				if match := reportHeadingTag.FindSubmatch(content); title == "" && match != nil {
					title = cleanReportText(string(match[1]))
				}
			} else if match := reportMarkdownHeading.FindSubmatch(content); match != nil {
				title = cleanReportText(strings.TrimRight(string(match[1]), " \t#"))
			}
			if title != "" {
				bundle.Title = title
			}
		}
	}
	bundle.SecondOpinions = readReportSecondOpinionPages(repositoryRoot, relative, bundle.Path, entryName)
	bundle.Kind = reportKind(folder, metas["ai-report-kind"])
	bundle.Verdict = metas["ai-report-verdict"]
	bundle.Supersedes = metas["ai-report-supersedes"]
	seen := map[string]bool{}
	for _, match := range reportLinkedIDPattern.FindAllStringSubmatch(folder+" "+bundle.Title, -1) {
		id := strings.ToUpper(match[1])
		if !seen[id] {
			seen[id] = true
			bundle.LinkedIDs = append(bundle.LinkedIDs, id)
		}
	}
	return bundle
}

func pickReportEntry(bundleDirectory string) string {
	entries, err := os.ReadDir(bundleDirectory)
	if err != nil {
		return ""
	}
	regular := map[string]bool{}
	firstHTML, firstMarkdown := "", ""
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := entry.Name()
		regular[name] = true
		extension := strings.ToLower(filepath.Ext(name))
		if extension == ".html" && firstHTML == "" {
			firstHTML = name
		}
		if extension == ".md" && firstMarkdown == "" {
			firstMarkdown = name
		}
	}
	for _, name := range reportEntryNames {
		if regular[name] {
			return name
		}
	}
	if firstHTML != "" {
		return firstHTML
	}
	return firstMarkdown
}

// readReportMetas reads <meta name=... content=...> tags in either attribute order and quote style.
func readReportMetas(content []byte) map[string]string {
	metas := map[string]string{}
	for _, tag := range reportMetaTag.FindAll(content, -1) {
		attributes := map[string]string{}
		for _, attribute := range reportMetaAttribute.FindAllSubmatch(tag, -1) {
			attributes[strings.ToLower(string(attribute[1]))] = string(attribute[2]) + string(attribute[3])
		}
		name := strings.ToLower(strings.TrimSpace(attributes["name"]))
		if _, seen := metas[name]; name != "" && !seen {
			metas[name] = strings.TrimSpace(html.UnescapeString(attributes["content"]))
		}
	}
	return metas
}

func cleanReportText(markup string) string {
	return strings.Join(strings.Fields(html.UnescapeString(reportMarkupTag.ReplaceAllString(markup, " "))), " ")
}

// reportKind prefers the meta; otherwise a known kind must appear as a whole run of kebab words in
// the folder name (date digits can never form a kind word).
func reportKind(folder, meta string) string {
	if meta != "" {
		return meta
	}
	words := "-" + strings.Join(strings.FieldsFunc(strings.ToLower(folder), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}), "-") + "-"
	for _, kind := range reportKnownKinds {
		if strings.Contains(words, "-"+kind+"-") {
			return kind
		}
	}
	return "unknown"
}

// A project can group related reports without editing either published bundle.
// The optional map uses unique folder names so filing a month preserves the pairs.
func groupReportVersions(repositoryRoot string, bundles []reportBundle) error {
	repository, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return err
	}
	defer repository.Close()
	var pairs map[string]string
	if err := readReportGenerationInput(repository, reportVersionGroupsFile, &pairs); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	byName := make(map[string]string, len(bundles))
	for _, bundle := range bundles {
		name := path.Base(bundle.Path)
		if _, duplicate := byName[name]; duplicate {
			byName[name] = ""
		} else {
			byName[name] = bundle.Path
		}
	}
	// Newest first. Only group under an already listed report with an entry.
	// This flattens revision chains and keeps missing or cyclic links from hiding a group.
	current := make(map[string]string, len(bundles))
	for index := range bundles {
		bundle := &bundles[index]
		if bundle.Entry == "" {
			continue
		}
		newer := bundle.SupersededBy
		name := path.Base(bundle.Path)
		if newer == "" && byName[name] == bundle.Path {
			newer = byName[pairs[name]]
		}
		bundle.GroupedUnder = current[newer]
		current[bundle.Path] = bundle.Path
		if bundle.GroupedUnder != "" {
			current[bundle.Path] = bundle.GroupedUnder
		}
	}
	return nil
}

func reportIndexWrite(repositoryRoot string) resultmodel.CommandResult {
	bundles, present, err := reportIndexWalk(repositoryRoot)
	if err != nil {
		return reportIndexFailure(reportsFolder, err)
	}
	if !present {
		return exactOutputResult(reportsFolder+"/ does not exist; nothing to index\n", nil)
	}
	if findings := reportCatalogHandMadeFindings(repositoryRoot, CommandAIReportIndex); len(findings) > 0 {
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: findings}
	}
	if err := groupReportVersions(repositoryRoot, bundles); err != nil {
		return reportIndexFailure(reportVersionGroupsFile, err)
	}
	outputs := []struct {
		relative string
		data     []byte
	}{
		{relative: reportCatalogFile, data: renderReportCatalog(bundles)},
		{relative: reportIndexPageFile, data: renderReportIndexPage(bundles)},
	}
	changes := []resultmodel.RecordedChange{}
	for _, output := range outputs {
		_, err := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(output.relative)))
		existed := !os.IsNotExist(err)
		if err := rootedPublishFile(repositoryRoot, output.relative, output.data, 0o644, existed); err != nil {
			return reportIndexFailure(output.relative, err)
		}
		kind := "created"
		if existed {
			kind = "modified"
		}
		changes = append(changes, resultmodel.RecordedChange{Path: output.relative, Kind: kind, Detail: "regenerated derived report catalog"})
	}
	return exactOutputResult(fmt.Sprintf("%s: %d bundles\n%s\n", reportCatalogFile, len(bundles), reportIndexPageFile), changes)
}

// reportCatalogHandMadeFindings refuses each catalog file that exists without the generator marker
// ai-report-index writes: a hand-made catalog is never overwritten. ai-report-organize asks the
// same question before it moves anything, because it regenerates the catalog last.
func reportCatalogHandMadeFindings(repositoryRoot, command string) []resultmodel.CommandFinding {
	var findings []resultmodel.CommandFinding
	for _, output := range []struct{ relative, marker string }{
		{reportCatalogFile, `"generator": "` + reportIndexGenerator + `"`},
		{reportIndexPageFile, reportIndexMarker},
	} {
		info, err := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(output.relative)))
		if os.IsNotExist(err) {
			continue
		}
		existing := []byte{}
		if err == nil && info.Mode().IsRegular() {
			existing, _ = os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(output.relative)))
		}
		if !bytes.Contains(existing, []byte(output.marker)) {
			finding := toolboxFinding(command, "AI-REPORT-INDEX-HAND-MADE", resultmodel.SeverityError,
				[]string{output.relative}, output.relative+" was not written by ai-report-index (no generator marker); move it aside by hand, then rerun",
				resultmodel.FixabilityManual, "a hand-made catalog file is never overwritten")
			finding.VerificationArgv = []string{"do-work-cli", "--format", "json", command}
			findings = append(findings, finding)
		}
	}
	return findings
}

func reportIndexFailure(relative string, err error) resultmodel.CommandResult {
	finding := toolboxFinding(CommandAIReportIndex, "AI-REPORT-INDEX-FAILED", resultmodel.SeverityError, []string{relative}, err.Error(),
		resultmodel.FixabilityManual, "the report catalog could not be read or written")
	finding.VerificationArgv = []string{"do-work-cli", "--format", "json", CommandAIReportIndex}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, Findings: []resultmodel.CommandFinding{finding}}
}

func renderReportCatalog(bundles []reportBundle) []byte {
	if bundles == nil {
		bundles = []reportBundle{}
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(reportCatalog{Generator: reportIndexGenerator, Bundles: bundles})
	return buffer.Bytes()
}

// reportPageLink turns a catalog path into an href relative to ai-reports/index.html.
func reportPageLink(bundle reportBundle) string {
	target := bundle.Entry
	if target == "" {
		target = bundle.Path + "/"
	}
	relative := strings.TrimPrefix(target, reportsFolder+"/")
	return html.EscapeString((&url.URL{Path: relative}).String())
}

func renderReportIndexPage(bundles []reportBundle) []byte {
	byPath := map[string]reportBundle{}
	earlier := map[string][]reportBundle{}
	groups := map[string][]reportBundle{}
	kinds := []string{}
	for _, bundle := range bundles {
		byPath[bundle.Path] = bundle
		if bundle.GroupedUnder != "" {
			earlier[bundle.GroupedUnder] = append(earlier[bundle.GroupedUnder], bundle)
			continue
		}
		if groups[bundle.Kind] == nil {
			kinds = append(kinds, bundle.Kind)
		}
		groups[bundle.Kind] = append(groups[bundle.Kind], bundle)
	}
	sort.Slice(kinds, func(i, j int) bool {
		if (kinds[i] == "unknown") != (kinds[j] == "unknown") {
			return kinds[j] == "unknown"
		}
		return kinds[i] < kinds[j]
	})
	var page strings.Builder
	page.WriteString(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
` + reportIndexMarker + `
<title>AI Report Catalog</title>
<style>
:root{color-scheme:light dark;--text:#1f2328;--muted:#656d76;--line:#d0d7de;--page:#ffffff;--link:#0969da}
@media (prefers-color-scheme: dark){:root{--text:#e6edf3;--muted:#8d96a0;--line:#30363d;--page:#0d1117;--link:#4493f8}}
body{margin:0 auto;max-width:64rem;padding:1.5rem 1rem;font:15px/1.5 system-ui,sans-serif;color:var(--text);background:var(--page)}
a{color:var(--link)}
table{width:100%;border-collapse:collapse;margin-bottom:1.5rem}
td{padding:.35rem .5rem;border-top:1px solid var(--line);vertical-align:top;overflow-wrap:anywhere}
td.report-date,td.report-ids{white-space:nowrap;color:var(--muted)}
tr.earlier-version td,tr.superseded td{border:0;color:var(--muted);padding-top:0;font-size:.92em}
.version-label{display:inline-block;margin-right:.45rem;padding-left:1rem}
@media(max-width:640px){tr,td{display:block}tr{border-top:1px solid var(--line);padding:.5rem 0}td{border:0;padding:0}td.report-ids{white-space:normal}tr.earlier-version,tr.superseded{border:0;padding:0 0 .6rem 1rem}.version-label{padding:0}}
ul.second-opinions{margin:.25rem 0 0;padding-left:1.25rem;color:var(--muted)}
</style>
</head>
<body>
<h1>AI Report Catalog</h1>
<p>Generated by do-work-cli ai-report-index from the bundles under ai-reports/. Do not edit by hand; rerun the command.</p>
`)
	for _, kind := range kinds {
		fmt.Fprintf(&page, "<h2>%s</h2>\n<table>\n", html.EscapeString(kind))
		var rows []reportBundle
		for _, current := range groups[kind] {
			rows = append(rows, current)
			rows = append(rows, earlier[current.Path]...)
		}
		for _, bundle := range rows {
			rowClass, label, successor := "", "", ""
			if bundle.GroupedUnder != "" {
				rowClass = ` class="earlier-version"`
				label = `<span class="version-label">Earlier version</span>`
			}
			if bundle.SupersededBy != "" {
				rowClass = ` class="superseded"`
				successor = fmt.Sprintf(` <span>superseded by <a href="%s">%s</a></span>`,
					reportPageLink(byPath[bundle.SupersededBy]), html.EscapeString(bundle.SupersededBy))
			}
			fmt.Fprintf(&page, "<tr%s><td class=\"report-date\">%s</td><td>%s<a href=\"%s\">%s</a>%s%s</td><td class=\"report-ids\">%s</td></tr>\n",
				rowClass, html.EscapeString(bundle.Date), label, reportPageLink(bundle), html.EscapeString(bundle.Title), successor, renderReportSecondOpinionList(bundle.SecondOpinions),
				html.EscapeString(strings.Join(bundle.LinkedIDs, " ")))
		}
		page.WriteString("</table>\n")
	}
	page.WriteString("</body>\n</html>\n")
	return []byte(page.String())
}

// reportIndexFind walks the folder in memory on every call; it never reads or writes catalog.json.
func reportIndexFind(repositoryRoot, topic string) resultmodel.CommandResult {
	bundles, _, err := reportIndexWalk(repositoryRoot)
	if err != nil {
		return reportIndexFailure(reportsFolder, err)
	}
	needle := strings.ToLower(topic)
	topicID := normalizeReportID(topic)
	var output strings.Builder
	for _, bundle := range bundles {
		// Match the folder name, not the full path: every path starts with "ai-reports/", so topics
		// such as "ai" or "reports" would otherwise match every bundle.
		matched := false
		for _, field := range append([]string{path.Base(bundle.Path), bundle.Title, bundle.Kind, bundle.Verdict}, bundle.LinkedIDs...) {
			matched = matched || strings.Contains(strings.ToLower(field), needle)
		}
		for _, id := range bundle.LinkedIDs {
			matched = matched || (topicID != "" && normalizeReportID(id) == topicID)
		}
		if !matched {
			continue
		}
		fmt.Fprintf(&output, "%s\t%s", bundle.Path, bundle.Title)
		if bundle.SupersededBy != "" {
			fmt.Fprintf(&output, " (superseded by %s)", bundle.SupersededBy)
		}
		output.WriteString("\n")
	}
	if output.Len() == 0 {
		return exactOutputResult("no report matches "+topic+"\n", nil)
	}
	return exactOutputResult(output.String(), nil)
}

// normalizeReportID returns "REQ-412" for "req-0412", or "" when the text is not a UR/REQ id.
func normalizeReportID(text string) string {
	match := reportTopicIDPattern.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return ""
	}
	number := strings.TrimLeft(match[2], "0")
	if number == "" {
		number = "0"
	}
	return strings.ToUpper(match[1]) + "-" + number
}

// readReportSecondOpinionPages lists the bundle's top-level second-opinion pages in byte order of their names (tree
// pre-order), skipping the bundle's own entry file. Metas inside a script, style or comment do not count.
func readReportSecondOpinionPages(repositoryRoot, relative, bundlePath, entryName string) []reportSecondOpinionPage {
	pages := []reportSecondOpinionPage{}
	entries, err := os.ReadDir(filepath.Join(repositoryRoot, reportsFolder, relative))
	if err != nil {
		return pages
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == entryName || !entry.Type().IsRegular() || !reportSecondOpinionPagePattern.MatchString(name) {
			continue
		}
		metas := map[string]string{}
		if data, err := os.ReadFile(filepath.Join(repositoryRoot, reportsFolder, relative, name)); err == nil {
			metas = readReportMetas(secondOpinionVisibleHTML(data))
		}
		pages = append(pages, reportSecondOpinionPage{
			Page:   bundlePath + "/" + name,
			TreeID: metas["ai-report-second-opinion-id"],
			Preset: metas["ai-report-second-opinion-preset"],
			Model:  metas["ai-report-second-opinion-model"],
			Date:   metas["ai-report-second-opinion-date"],
		})
	}
	return pages
}

// renderReportSecondOpinionList is the nested list in a bundle's title cell; empty when the bundle has no pages, so
// such rows stay byte-identical. Link text is the tree id, or the file name without one.
func renderReportSecondOpinionList(pages []reportSecondOpinionPage) string {
	if len(pages) == 0 {
		return ""
	}
	var list strings.Builder
	list.WriteString(`<ul class="second-opinions">`)
	for _, page := range pages {
		text := page.TreeID
		if text == "" {
			text = path.Base(page.Page)
		}
		relative := strings.TrimPrefix(page.Page, reportsFolder+"/")
		fmt.Fprintf(&list, `<li><a href="%s">%s</a>`, html.EscapeString((&url.URL{Path: relative}).String()), html.EscapeString(text))
		for _, part := range []string{page.Preset, page.Model, page.Date} {
			if part != "" {
				list.WriteString(" · " + html.EscapeString(part))
			}
		}
		list.WriteString("</li>")
	}
	list.WriteString("</ul>")
	return list.String()
}

// reportIndexCheck returns one line recommending `ai-report index` when bundle (as the catalog
// stores it, ai-reports/<folder>) is not in ai-reports/catalog.json, or the catalog is missing or
// unreadable, else "". It reads only the catalog file: no walk, no write. A hand-made catalog is
// decoded the same way, and unknown fields are ignored.
func reportIndexCheck(repositoryRoot, bundle string) string {
	line := bundle + " is not in " + reportCatalogFile + " yet: run do-work-toolbox ai-report index to rebuild the catalog.\n"
	data, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(reportCatalogFile)))
	if err != nil {
		return line
	}
	var catalog reportCatalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return line
	}
	for _, listed := range catalog.Bundles {
		if listed.Path == bundle {
			return ""
		}
	}
	return line
}
