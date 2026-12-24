package toolboxcommands

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/rootedfs"
)

type reportGalleryLink struct {
	Label string
	Href  string
}

type reportGalleryCard struct {
	AnchorID string
	NameID   string
	Title    string
	CopyName string
	UseWhen  string
	Starter  reportGalleryStarter
	Preview  string
	Open     reportGalleryLink
	More     []reportGalleryLink
}

type reportGalleryStarter struct {
	ID, Prompt string
	Borrow     []string
}

type reportGalleryRepositoryCard struct {
	Title, UseWhen, Report, Preview string
	Kind                            string // the kind label shown on a placeholder cover
	TextKicker                      string
	TextPreview                     []string // paragraphs of a Markdown report's text cover
	Search                          string   // lower-cased title, entry path and kind for the in-page search
	Date, DateLabel                 string   // catalog date (YYYY-MM-DD[THH:MM[:SS]]) and its readable form; empty when undated
	Starter                         reportGalleryStarter
	Review                          *reportGalleryReview
	Worked                          *workedReportCard
	EarlierVersions                 []reportGalleryRepositoryCard
}

// reportGalleryMonth is one collapsed group of repository reports.
type reportGalleryMonth struct {
	Key, Label   string
	Cards        []reportGalleryRepositoryCard
	EarlierCount int
}

type reportGalleryKind struct {
	Label   string
	Command string
	Latest  reportGalleryLink
}

type reportGalleryPageData struct {
	Stylesheet       string
	Samples          []reportGalleryCard
	Reports          []reportGalleryRepositoryCard
	ReportMonths     []reportGalleryMonth // Reports again, grouped by month in catalog order
	HasWorkedReports bool
	Kinds            []reportGalleryKind
	Presets          []reportGalleryLink
	Live             *reportGalleryLivePage
	workedNames      map[string]bool
}

func (page reportGalleryPageData) UnclaimedID(id string) string {
	if page.workedNames[id] {
		return "gallery_" + id // The underscore keeps this ID outside the worked name format.
	}
	return id
}

func renderReportGalleryPage(layout *template.Template, repositoryRoot string, repository *os.Root, toolboxDocs string, samples []reportGallerySample, bundles []reportBundle, live *reportGalleryLivePage) ([]byte, error) {
	if err := groupReportVersions(repositoryRoot, bundles); err != nil {
		return nil, err
	}
	page := reportGalleryPageData{Kinds: reportGalleryKinds(bundles), Live: live}
	if toolboxDocs != "" {
		stylesheet := path.Join(toolboxDocs, "ai-report-kit", "presentation.css")
		page.Stylesheet = reportGalleryFileLink(repository, stylesheet)
		var err error
		page.Presets, err = reportGalleryPresets(repository, path.Join(toolboxDocs, secondOpinionPresetsFolder))
		if err != nil {
			return nil, err
		}
	}
	worked, err := readWorkedReports(repository)
	if err != nil {
		return nil, err
	}
	page.HasWorkedReports = len(worked) != 0
	if live != nil {
		if err := live.discover(repositoryRoot, worked, bundles); err != nil {
			return nil, err
		}
	}
	workedByReport := make(map[string]*workedReportCard, len(worked))
	page.workedNames = make(map[string]bool, len(worked))
	for index := range worked {
		card := &worked[index]
		workedByReport[card.ReportPath] = card
		page.workedNames[card.Name] = true
	}
	generatedByReport := make(map[string]reportGalleryGeneratedSource, len(bundles))
	for _, source := range reportGalleryGeneratedSources(repository, bundles) {
		generatedByReport[source.bundle.Entry] = source
	}
	seenReports := make(map[string]bool, len(bundles))
	currentCards := make(map[string]int, len(bundles))
	for index, bundle := range reportGalleryBundles(bundles, worked) {
		if bundle.Entry == "" || seenReports[bundle.Entry] {
			continue
		}
		seenReports[bundle.Entry] = true
		card := reportGalleryRepositoryCard{Worked: workedByReport[bundle.Entry], Date: bundle.Date, DateLabel: reportGalleryDateLabel(bundle.Date)}
		if live != nil {
			card.Review = live.Reviews[bundle.Entry]
		}
		source, found := generatedByReport[bundle.Entry]
		if card.Worked == nil && !found && card.Review == nil {
			continue
		}
		if card.Worked == nil {
			card.Title = bundle.Title
			card.Report = reportGalleryHref(bundle.Entry)
			card.Kind = reportGalleryKindLabel(bundle.Kind)
			if reportGalleryMarkdownEntry(bundle.Entry) {
				// A Markdown report reads as text; a screenshot from an older backfill is ignored.
				card.TextKicker, card.TextPreview = reportGalleryTextPreview(repository, bundle.Entry, bundle.Title)
			} else {
				card.Preview = reportGalleryFileLink(repository, reportGalleryPreviewPath(bundle.Entry))
			}
		}
		if found {
			if design, err := source.readDesign(repository); err == nil {
				starterID := "generated-prompt-" + strconv.Itoa(index)
				if card.Worked != nil {
					starterID = "worked-prompt-" + card.Worked.Name
				} else if design.recordPath != bundle.Entry {
					card.Title, card.UseWhen = design.title, design.useWhen
				}
				card.Starter = newReportGalleryStarter(starterID, source.identity, design.borrow)
			}
		}
		if card.Worked != nil {
			card.Search = card.Worked.Name + " " + card.Worked.Subject + " " + bundle.Entry + " " + card.Worked.Kind
		} else {
			card.Search = card.Title + " " + bundle.Entry + " " + card.Kind
		}
		if bundle.Title != "" && bundle.Title != card.Title {
			card.Search += " " + bundle.Title
		}
		card.Search = strings.ToLower(card.Search)
		// Keep the full original card, including its permalink, design and feedback target.
		if position, ok := currentCards[bundle.GroupedUnder]; ok {
			current := &page.Reports[position]
			current.EarlierVersions = append(current.EarlierVersions, card)
			continue
		}
		currentCards[bundle.Path] = len(page.Reports)
		page.Reports = append(page.Reports, card)
	}
	for _, card := range page.Reports {
		// Bundles arrive newest first with undated last, so each month is one run.
		key, label := reportGalleryMonthOf(card.Date)
		if months := page.ReportMonths; len(months) == 0 || months[len(months)-1].Key != key {
			page.ReportMonths = append(page.ReportMonths, reportGalleryMonth{Key: key, Label: label})
		}
		month := &page.ReportMonths[len(page.ReportMonths)-1]
		month.Cards = append(month.Cards, card)
		month.EarlierCount += len(card.EarlierVersions)
	}
	copyNames := reportGalleryCopyNames(samples)
	for _, sample := range samples {
		card := reportGalleryCard{
			AnchorID: page.UnclaimedID("sample-" + sample.Name),
			NameID:   page.UnclaimedID("name-" + sample.Name),
			Title:    sample.Title,
			CopyName: copyNames[sample.Name],
			UseWhen:  sample.UseWhen,
		}
		card.Starter = newReportGalleryStarter(page.UnclaimedID("prompt-"+sample.Name), card.CopyName, sample.Borrow)
		folder := path.Dir(sample.RecordPath)
		var links []reportGalleryLink
		if href := reportGalleryFileLink(repository, path.Join(folder, reportGalleryExample)); href != "" {
			links = append(links, reportGalleryLink{"Worked example", href})
		} else if href := reportGallerySourceLink(repositoryRoot, repository, sample.Source); href != "" {
			links = append(links, reportGalleryLink{"Source", href})
		}
		card.Preview = reportGalleryFileLink(repository, path.Join(folder, "preview.png"))
		if sample.Image != "" {
			if image := reportGalleryFileLink(repository, path.Join(folder, sample.Image)); image != "" {
				links = append(links, reportGalleryLink{"Reference image", image})
				if card.Preview == "" {
					card.Preview = image
				}
			}
		}
		if figure := reportGalleryFileLink(repository, path.Join(folder, "preview.svg")); figure != "" {
			links = append(links, reportGalleryLink{"Figure preview", figure})
			if card.Preview == "" {
				card.Preview = figure
			}
		}
		links = append(links, reportGalleryLink{"Sample record", reportGalleryHref(sample.RecordPath)})
		card.Open, card.More = links[0], links[1:]
		page.Samples = append(page.Samples, card)
	}
	sort.SliceStable(page.Samples, func(i, j int) bool {
		return strings.ToLower(page.Samples[i].CopyName) < strings.ToLower(page.Samples[j].CopyName)
	})
	var output bytes.Buffer
	output.WriteString(reportGalleryPageHeader)
	if err := layout.Execute(&output, page); err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(output.Bytes()[len(reportGalleryPageHeader):])) == 0 {
		return nil, fmt.Errorf("gallery layout %q produced an empty page", layout.Name())
	}
	return output.Bytes(), nil
}

func reportGalleryBundles(bundles []reportBundle, worked []workedReportCard) []reportBundle {
	if len(worked) == 0 {
		return bundles
	}
	catalogEntries := make(map[string]bool, len(bundles))
	for _, bundle := range bundles {
		catalogEntries[bundle.Entry] = true
	}
	// Manifests can reference reports outside the catalog's directory layout.
	var manifestOnly []reportBundle
	for _, card := range worked {
		if !catalogEntries[card.ReportPath] {
			folder := path.Dir(card.ReportPath)
			manifestOnly = append(manifestOnly, reportBundle{
				Path: folder, Entry: card.ReportPath, Date: reportBundleDate(path.Base(folder)),
			})
		}
	}
	if len(manifestOnly) == 0 {
		return bundles
	}
	combined := slices.Concat(bundles, manifestOnly)
	sortReportBundles(combined)
	return combined
}

func newReportGalleryStarter(id, identity string, borrow []string) reportGalleryStarter {
	return reportGalleryStarter{ID: id, Prompt: "do-work-toolbox ai-report --design " + quoteDesignName(identity), Borrow: borrow}
}

// Escape shell interpolation inside the quoted design argument in a pasted starter.
func quoteDesignName(name string) string {
	escape := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`")
	return `"` + escape.Replace(name) + `"`
}

// These are the report-producing routes with a creation command. The
// catalog also accepts custom kind metadata, which is shown by its raw name.
var reportGalleryKindRoutes = []struct{ name, label, command string }{
	{"completed-work", "Completed work", "do-work-toolbox ai-report <REQ-NNN | UR-NNN>"},
	{"proposal", "Proposal", "do-work-toolbox ai-report --kind proposal <topic | REQ-NNN | UR-NNN>"},
	{"root-cause", "Root cause", "do-work-toolbox ai-report --kind root-cause <topic | REQ-NNN | UR-NNN>"},
	{"architecture-report", "Architecture report", "do-work-toolbox architecture-report"},
}

func reportGalleryKindName(kind string) string {
	if kind == "unknown" {
		return "completed-work" // Pre-kind reports and the default ai-report form have no kind meta.
	}
	return kind
}

func reportGalleryKindLabel(kind string) string {
	kind = reportGalleryKindName(kind)
	for _, route := range reportGalleryKindRoutes {
		if route.name == kind {
			return route.label
		}
	}
	return kind
}

// reportGalleryMonthOf groups by the YYYY-MM prefix of a catalog date.
func reportGalleryMonthOf(date string) (key, label string) {
	if len(date) >= 7 {
		if month, err := time.Parse("2006-01", date[:7]); err == nil {
			return date[:7], month.Format("January 2006")
		}
	}
	return "undated", "Undated"
}

// reportGalleryDateLabel shows a catalog date on its card, as "7 Dec 2026" or "7 Dec 2026, 19:42".
func reportGalleryDateLabel(date string) string {
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", time.DateOnly} {
		if parsed, err := time.Parse(layout, date); err == nil {
			if layout == time.DateOnly {
				return parsed.Format("2 Jan 2006")
			}
			return parsed.Format("2 Jan 2006, 15:04")
		}
	}
	return ""
}

func reportGalleryKinds(bundles []reportBundle) []reportGalleryKind {
	latest := map[string]reportGalleryLink{}
	for _, bundle := range bundles { // The catalog walk has already sorted newest first.
		if bundle.Entry == "" {
			continue
		}
		kind := reportGalleryKindName(bundle.Kind)
		if _, found := latest[kind]; !found {
			latest[kind] = reportGalleryLink{bundle.Title, reportGalleryHref(bundle.Entry)}
		}
	}
	var kinds []reportGalleryKind
	for _, kind := range reportGalleryKindRoutes {
		kinds = append(kinds, reportGalleryKind{Label: kind.label, Command: kind.command, Latest: latest[kind.name]})
		delete(latest, kind.name)
	}
	extraNames := make([]string, 0, len(latest))
	for name := range latest {
		extraNames = append(extraNames, name)
	}
	sort.Strings(extraNames)
	for _, name := range extraNames {
		kinds = append(kinds, reportGalleryKind{Label: name, Latest: latest[name]})
	}
	return kinds
}

const (
	reportGalleryTextReadLimit = 4096 // bytes read from a Markdown report for its text cover
	reportGalleryTextLimit     = 600  // characters shown before the cover fades out
)

var (
	reportGalleryMarkdownImage = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	reportGalleryMarkdownLink  = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	reportGalleryListMarker    = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s+`)
)

// reportGalleryTextPreview reads the start of a Markdown report and returns a
// kicker (its first heading, when that differs from the title) and plain-text
// paragraphs. Markdown syntax is stripped with plain string operations; tables,
// code blocks, HTML lines, images and later headings are left out.
func reportGalleryTextPreview(repository *os.Root, entry, title string) (string, []string) {
	file, err := repository.Open(filepath.FromSlash(entry))
	if err != nil {
		return "", nil
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, reportGalleryTextReadLimit))
	if err != nil {
		return "", nil
	}
	// The read limit can split a character; drop that partial tail.
	text := strings.ToValidUTF8(strings.ReplaceAll(string(content), "\r\n", "\n"), "")
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for index := 1; index < len(lines); index++ {
			if strings.TrimSpace(lines[index]) == "---" {
				lines = lines[index+1:]
				break
			}
		}
	}
	var kicker string
	var paragraphs []string
	var current []string
	size := 0
	headingSeen, inFence := false, false
	flush := func() {
		if len(current) > 0 {
			paragraphs = append(paragraphs, strings.Join(current, " "))
			current = nil
		}
	}
	for _, line := range lines {
		if size >= reportGalleryTextLimit {
			break
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			inFence = !inFence
			flush()
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(line, "#") {
			flush()
			if !headingSeen {
				headingSeen = true
				heading := reportGalleryPlainText(strings.TrimRight(strings.TrimLeft(line, "#"), "# \t"))
				if !strings.EqualFold(heading, strings.TrimSpace(title)) {
					kicker = heading
				}
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "|") || strings.HasPrefix(line, "<") {
			flush()
			continue
		}
		marker := reportGalleryListMarker.FindString(line)
		text := reportGalleryPlainText(line[len(marker):])
		if text == "" {
			continue
		}
		size += len(text) + 1
		if marker != "" { // Each list item is its own paragraph.
			flush()
			paragraphs = append(paragraphs, "• "+text)
			continue
		}
		current = append(current, text)
	}
	flush()
	return kicker, reportGalleryTrimText(paragraphs)
}

func reportGalleryPlainText(line string) string {
	line = strings.TrimSpace(strings.TrimLeft(line, "> "))
	line = reportGalleryMarkdownImage.ReplaceAllString(line, "")
	line = reportGalleryMarkdownLink.ReplaceAllString(line, "$1")
	line = strings.NewReplacer("**", "", "__", "", "`", "").Replace(line)
	return strings.TrimSpace(line)
}

// reportGalleryTrimText keeps whole paragraphs up to the character limit and
// cuts the last one on a word boundary.
func reportGalleryTrimText(paragraphs []string) []string {
	remaining := reportGalleryTextLimit
	for index, paragraph := range paragraphs {
		if len(paragraph) <= remaining {
			remaining -= len(paragraph)
			continue
		}
		cut := paragraph[:remaining]
		if space := strings.LastIndexByte(cut, ' '); space > 0 {
			cut = cut[:space]
		}
		cut = strings.TrimSpace(strings.ToValidUTF8(cut, ""))
		if cut == "" {
			return paragraphs[:index]
		}
		return append(paragraphs[:index], cut+"…")
	}
	return paragraphs
}

func reportGalleryPresets(repository *os.Root, folder string) ([]reportGalleryLink, error) {
	entries, err := fs.ReadDir(repository.FS(), folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var links []reportGalleryLink
	for _, entry := range entries {
		name, markdown := strings.CutSuffix(entry.Name(), ".md")
		if entry.Type().IsRegular() && markdown && name != "" && !strings.HasPrefix(name, ".") {
			links = append(links, reportGalleryLink{name, reportGalleryHref(path.Join(folder, entry.Name()))})
		}
	}
	return links, nil
}

func reportGallerySourceLink(repositoryRoot string, repository *os.Root, source string) string {
	if source == "shipped" {
		return ""
	}
	filename := filepath.FromSlash(source)
	if filepath.IsAbs(filename) {
		relative, err := filepath.Rel(repositoryRoot, filename)
		if err != nil {
			return ""
		}
		if !filepath.IsLocal(relative) {
			// Keep an explicitly supplied absolute source usable from disk
			// without reading files outside the repository.
			return reportGalleryHref(filepath.ToSlash(relative))
		}
		filename = relative
	} else if reference, err := url.Parse(source); err == nil && reference.Scheme != "" {
		if (reference.Scheme == "https" || reference.Scheme == "http") && reference.Host != "" {
			return reference.String()
		}
		return ""
	}
	relative := filepath.ToSlash(filepath.Clean(filename))
	if !fs.ValidPath(relative) || relative == "." {
		return ""
	}
	return reportGalleryFileLink(repository, relative)
}

func reportGalleryFileLink(repository *os.Root, relative string) string {
	info, err := repository.Lstat(filepath.FromSlash(relative))
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return reportGalleryHref(relative)
}

func reportGalleryHref(target string) string {
	relative, err := filepath.Rel(filepath.FromSlash(reportGalleryFolder), filepath.FromSlash(target))
	if err != nil {
		return ""
	}
	return (&url.URL{Path: filepath.ToSlash(relative)}).String()
}

// The exact header puts the ownership marker in an actual meta element.
const reportGalleryPageHeader = `<!doctype html>
<html lang="en">
<head>
<meta name="generator" content="do-work-cli ai-report-gallery">
`

const reportGalleryTemplateFile = "report_gallery_page.gohtml"

//go:embed report_gallery_page.gohtml
var reportGalleryPageLayout string

var reportGalleryPageTemplate = template.Must(template.New(reportGalleryTemplateFile).Parse(reportGalleryPageLayout))

func installedReportGalleryTemplate(repository *os.Root) (*template.Template, error) {
	const skillFolder = ".claude/skills/do-work"
	const filename = "tools/do-work-cli/internal/toolboxcommands/" + reportGalleryTemplateFile
	if err := validateNoLinkedAncestors(repository.Name(), skillFolder, true); err != nil {
		return nil, err
	}
	skill, err := rootedfs.OpenRoot(repository, filepath.FromSlash(skillFolder))
	if err != nil {
		return nil, err
	}
	defer skill.Close()
	content, err := readReportGenerationFile(skill, filename)
	if err != nil {
		return nil, err
	}
	return template.New(reportGalleryTemplateFile).Parse(string(content))
}
