package requeststate

import "testing"

func TestStateOptionsRejectUnknownProvenance(t *testing.T) {
	if _, err := parseStateOptions(TransitionClaim, []string{"REQ-001", "--provenance", "invented"}); err == nil {
		t.Fatal("unknown selection provenance was accepted")
	}
}
