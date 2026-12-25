package publication

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
)

// An agent in a real clarify session read this package's source for a dozen calls, because
// nothing outside the code showed what the answer manifest looks like.
func TestAnswerUsageShowsAManifestTheCommandAccepts(t *testing.T) {
	usage := commandruntime.CommandUsage["answer"]
	start, end := strings.Index(usage, "{\"operation\""), strings.LastIndex(usage, "}")
	if start < 0 || end < start {
		t.Fatalf("the usage of answer shows no manifest:\n%s", usage)
	}
	decoder := json.NewDecoder(bytes.NewReader([]byte(usage[start : end+1])))
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		t.Fatalf("the shown manifest does not decode: %v", err)
	}
	if manifest.Answer == nil || manifest.Answer.Mode != "clarify" || len(manifest.Answer.Answers) != 1 {
		t.Fatalf("the shown manifest is not a clarify answer: %+v", manifest)
	}
}
