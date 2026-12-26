package main

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// A static board is shared with other people, and a ticket in memory holds this
// machine's file path and the raw file text. A new key must be added to this list
// on purpose before it can reach a page.
var allowedBoardDataKeys = strings.Fields(`
activity activity[].id activity[].stampAt activity[].stampField activity[].transition

calendar calendar[].dayKey calendar[].entryTime calendar[].id calendar[].status
calendar[].timeSource

columns columns.claimed columns.completionAnomalies columns.needsInputOrBlocked
columns.pending columns.pendingEarmarked columns.pendingReady columns.pendingWaiting
columns.recentlyDone

diskSpace diskSpace.directory diskSpace.freeBytes diskSpace.freeText diskSpace.level
diskSpace.skipReason diskSpace.totalBytes diskSpace.totalText

durations durations.days durations.days[].completedCount durations.days[].dayKey
durations.days[].dayTime durations.days[].hasMedian durations.days[].keptCount
durations.days[].medianMinutes durations.exclusionRule durations.samples
durations.samples[].completionTime durations.samples[].dayKey
durations.samples[].excludedReason durations.samples[].id durations.samples[].route
durations.samples[].wallMinutes

generatedAt liveFileApi liveTestingApi notes notes[].date notes[].text repoFileMentions
repoFileMentions.*

requestActivity requestActivity.* requestActivity.*.largestActivityGap
requestActivity.*.largestActivityGap.fromPhase requestActivity.*.largestActivityGap.minutes
requestActivity.*.largestActivityGap.toPhase requestActivity.*.lastActivityAt
requestActivity.*.lastActivityKind requestActivity.*.lastActivityPhase

requestOrder requests requests.*
requests.*.assignedTo requests.*.batch requests.*.blockedAt requests.*.blockedBy
requests.*.blockedCheck requests.*.bodyHtml requests.*.builderHandbackAt
requests.*.citedTicketIds requests.*.claimedAt requests.*.completedAt
requests.*.completionAnomaly requests.*.completionAnomalyReason
requests.*.completionTime requests.*.completionTimeSource requests.*.createdAt
requests.*.dependents requests.*.dependsOn requests.*.dispatchAt requests.*.domain
requests.*.domainUnrecognized requests.*.effortEstimate
requests.*.effortEstimateUnrecognized requests.*.error requests.*.errorType
requests.*.errorTypeUnrecognized requests.*.estimateP50ActiveMinutes
requests.*.fileModifiedAt requests.*.futureTimestampFields
requests.*.hasEstimateP50ActiveMinutes requests.*.hasImplementationSpan requests.*.id
requests.*.impact requests.*.impactUnrecognized requests.*.implementationSpanMinutes
requests.*.implementationSpanReason requests.*.integrationAt requests.*.openQuestion
requests.*.openQuestion.openCount requests.*.openQuestion.questionText
requests.*.openQuestion.recommendedAnswer
requests.*.originalDomain requests.*.originalEffortEstimate requests.*.originalErrorType
requests.*.originalImpact requests.*.originalPriority requests.*.originalRoute
requests.*.originalStatus requests.*.originalTestingStatus requests.*.phaseBreakdown
requests.*.phaseBreakdown[].elapsedMinutes requests.*.phaseBreakdown[].fieldName
requests.*.phaseBreakdown[].hasElapsed requests.*.phaseBreakdown[].instant
requests.*.phaseBreakdown[].label requests.*.phaseBreakdown[].previousLabel
requests.*.planningAt requests.*.priority requests.*.priorityUnrecognized
requests.*.reReviewAt requests.*.related requests.*.releaseAt requests.*.remediationAt
requests.*.reviewAt requests.*.route requests.*.routeUnrecognized requests.*.status
requests.*.statusChangedAt requests.*.statusUnrecognized requests.*.summaryText
requests.*.sweep requests.*.sweepInstancesDone requests.*.sweepInstancesOpen
requests.*.testedBy requests.*.testingFeedback requests.*.testingStatus
requests.*.testingStatusUnrecognized requests.*.testingUpdatedAt requests.*.title
requests.*.treeSection requests.*.unmetDependencies requests.*.userRequestId
requests.*.writeSet requests.*.writeSetOverlaps

retiredRequestNumbers retiredUserRequestNumbers testingProfiles

timeline timeline.now timeline.projection timeline.projection.chainStart
timeline.projection.confident timeline.projection.declinedReason
timeline.projection.excluded timeline.projection.excluded[].id
timeline.projection.excluded[].reason timeline.projection.minimumSamples
timeline.projection.normalMinutes timeline.projection.normalSamples
timeline.projection.queueEnd timeline.projection.rows timeline.projection.rows[].bucket
timeline.projection.rows[].endTime timeline.projection.rows[].id
timeline.projection.rows[].position timeline.projection.rows[].startTime
timeline.projection.trivialMinutes timeline.projection.trivialSamples
timeline.projection.windowSamples timeline.projection.windowSize timeline.rangeEnd
timeline.rangeStart timeline.rows timeline.rows[].anomaly timeline.rows[].anomalyReason
timeline.rows[].claimedTime timeline.rows[].completedTime timeline.rows[].createdTime
timeline.rows[].hasWork timeline.rows[].id timeline.rows[].waitMinutes
timeline.rows[].waitOpen timeline.rows[].workMinutes timeline.rows[].workOpen

userRequestOrder userRequests userRequests.* userRequests.*.bodyHtml
userRequests.*.citedTicketIds userRequests.*.goalText userRequests.*.id
userRequests.*.inputFilePresent userRequests.*.requestIds userRequests.*.title

verifyFindings verifyFindings[].category verifyFindings[].detail verifyFindings[].fixable
verifyFindings[].remedy verifyFindings[].subject verifySkipped warnings
`)

func TestBoardDataWritesOnlyTheListedKeys(t *testing.T) {
	var boardData generatedBoardData
	fillEveryField(reflect.ValueOf(&boardData).Elem())

	encoded, marshalError := json.Marshal(boardData)
	if marshalError != nil {
		t.Fatalf("marshal filled board data: %v", marshalError)
	}
	var decoded any
	if unmarshalError := json.Unmarshal(encoded, &decoded); unmarshalError != nil {
		t.Fatalf("unmarshal filled board data: %v", unmarshalError)
	}

	writtenKeys := map[string]bool{}
	collectKeyPaths(decoded, "", writtenKeys)
	for writtenKey := range writtenKeys {
		if !slices.Contains(allowedBoardDataKeys, writtenKey) {
			t.Errorf("board data writes %q, which is not in allowedBoardDataKeys", writtenKey)
		}
	}
	for _, allowedKey := range allowedBoardDataKeys {
		if !writtenKeys[allowedKey] {
			t.Errorf("allowedBoardDataKeys lists %q, which board data no longer writes", allowedKey)
		}
	}
}

// The key list cannot see a path that leaks inside an allowed value.
func TestBoardPayloadsCarryNoPathOfThisMachine(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{RelativePath: "do-work/user-requests/UR-001/input.md", Content: "---\nid: UR-001\ntitle: ask\n---\n\n# Ask\n"},
		{RelativePath: "do-work/queue/REQ-001-first.md", Content: "---\nid: REQ-001\ntitle: first\nstatus: pending\nuser_request: UR-001\n---\n\n## What\n\nSomething.\n"},
	})
	board, loadError := buildBoard(repoRoot, time.Now(), defaultRecentWindow, lookupGitCommitDate)
	if loadError != nil {
		t.Fatalf("buildBoard: %v", loadError)
	}
	boardData, buildError := buildGeneratedBoardData(board)
	if buildError != nil {
		t.Fatalf("buildGeneratedBoardData: %v", buildError)
	}
	boardDataJs, encodeError := encodeBoardDataForJsAssignment(boardData)
	if encodeError != nil {
		t.Fatalf("encodeBoardDataForJsAssignment: %v", encodeError)
	}
	boardMarkdownJs, markdownError := encodeBoardMarkdownForJsAssignment(buildGeneratedBoardMarkdownData(board))
	if markdownError != nil {
		t.Fatalf("encodeBoardMarkdownForJsAssignment: %v", markdownError)
	}
	for payloadName, payload := range map[string]string{boardDataJsFilename: boardDataJs, boardMarkdownJsFilename: boardMarkdownJs} {
		if !strings.Contains(payload, "REQ-001") {
			t.Fatalf("%s does not carry the fixture ticket, so it proves nothing", payloadName)
		}
		if strings.Contains(payload, repoRoot) {
			t.Errorf("%s carries the absolute repo path %s", payloadName, repoRoot)
		}
	}
}

// fillEveryField sets every exported field, so that omitempty hides no key.
func fillEveryField(value reflect.Value) {
	if value.Type() == reflect.TypeOf(time.Time{}) {
		value.Set(reflect.ValueOf(time.Unix(1, 0)))
		return
	}
	switch value.Kind() {
	case reflect.String:
		value.SetString("x")
	case reflect.Bool:
		value.SetBool(true)
	case reflect.Int, reflect.Int64:
		value.SetInt(1)
	case reflect.Uint64:
		value.SetUint(1)
	case reflect.Float64:
		value.SetFloat(1)
	case reflect.Pointer:
		value.Set(reflect.New(value.Type().Elem()))
		fillEveryField(value.Elem())
	case reflect.Slice:
		value.Set(reflect.MakeSlice(value.Type(), 1, 1))
		fillEveryField(value.Index(0))
	case reflect.Map:
		entry := reflect.New(value.Type().Elem()).Elem()
		fillEveryField(entry)
		value.Set(reflect.MakeMap(value.Type()))
		value.SetMapIndex(reflect.ValueOf("*"), entry)
	case reflect.Struct:
		for fieldIndex := range value.NumField() {
			if field := value.Field(fieldIndex); field.CanSet() {
				fillEveryField(field)
			}
		}
	default:
		panic("fillEveryField: unhandled kind " + value.Kind().String())
	}
}

func collectKeyPaths(node any, path string, keyPaths map[string]bool) {
	switch typedNode := node.(type) {
	case map[string]any:
		for key, child := range typedNode {
			childPath := strings.TrimPrefix(path+"."+key, ".")
			keyPaths[childPath] = true
			collectKeyPaths(child, childPath, keyPaths)
		}
	case []any:
		for _, child := range typedNode {
			collectKeyPaths(child, path+"[]", keyPaths)
		}
	}
}
