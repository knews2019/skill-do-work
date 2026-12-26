package cleanup

import "testing"

// Retire decides from these ids which records it deletes, so a merge of the id parsers
// must not make it accept lower case, a suffix or a missing number.
func TestRetireIDsStayStrictAndSortByNumber(t *testing.T) {
	for _, same := range [][2]string{{"REQ-007", "REQ-7"}, {"UR-1", " UR-001 "}} {
		if !retireSameID(same[0], same[1]) {
			t.Errorf("retireSameID(%q, %q) = false, want true", same[0], same[1])
		}
	}
	for _, different := range [][2]string{{"REQ-7", "UR-7"}, {"req-7", "req-7"}, {"REQ-7-slug", "REQ-7"}, {"REQ-", "REQ-"}, {"", ""}} {
		if retireSameID(different[0], different[1]) {
			t.Errorf("retireSameID(%q, %q) = true, want false", different[0], different[1])
		}
	}
	if !retireIDLess("UR-999", "UR-1000") || retireIDLess("UR-1000", "UR-999") {
		t.Error("UR ids must sort by number, so UR-999 comes before UR-1000")
	}
}

// Cleanup reads a folder name as a claim on an id. It accepts lower case, but the name must
// match exactly: "UR-1 " with a space is another folder.
func TestCleanupIDsAcceptLowerCaseButNoPaddingAndNoZero(t *testing.T) {
	for value, want := range map[string]string{"UR-1": "UR-001", "ur-12": "UR-012", "UR-1 ": "", " UR-1": "", "UR-0": "", "REQ-1": "", "UR-1-slug": ""} {
		if got := canonicalCleanupID(value, "UR"); got != want {
			t.Errorf("canonicalCleanupID(%q) = %q, want %q", value, got, want)
		}
	}
}
