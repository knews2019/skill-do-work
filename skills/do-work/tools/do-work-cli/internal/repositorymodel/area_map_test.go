package repositorymodel

import (
	"slices"
	"strings"
	"testing"
)

const areaMapHeader = "| Area | Requirements | Prime | Archived prime names | State |\n| --- | --- | --- | --- | --- |\n"
const requestMapHeader = "| Request | Area |\n| --- | --- |\n"

// A parser that misreads one cell rule maps a REQ to the wrong area, and retire then deletes
// a UR whose area is not covered. The cases follow baseline.md's Parse contract one by one.
func TestParseAreaMapReadsBothTablesByTheParseContract(t *testing.T) {
	text := "# Feature areas\n\nProse before the table.\n\n" +
		"|   Area   | Requirements |  Prime | Archived prime names | State   |\n" +
		"| --- | --- | --- | --- | --- |\n" +
		"| checkout | `docs/product-requirements/checkout.md` | `src/checkout/prime-checkout.md` | `src/checkout/prime-checkout.md`, `src/cart/prime-cart.md` | covered |\n" +
		"| billing | none | none | ` billing/prime-invoices.md `,`old/prime-pay.md` | not covered |\n" +
		"| `search` | none | `src/search/prime-search.md` | none | covered |\n" +
		"Prose after the table ends it.\n\n" +
		requestMapHeader +
		"| REQ-042 | billing |\n" +
		"| `REQ-043` | checkout |\n"
	areaMap, err := ParseAreaMap(text)
	if err != nil {
		t.Fatalf("ParseAreaMap: %v", err)
	}
	for areaName, wantState := range map[string]string{"checkout": "covered", "billing": "not covered", "search": "covered", "none": "", "absent": ""} {
		if got := areaMap.AreaState(areaName); got != wantState {
			t.Errorf("AreaState(%q) = %q, want %q", areaName, got, wantState)
		}
	}
	mappingCases := []struct {
		name       string
		requestID  string
		primeFiles []string
		wantAreas  []string
	}{
		{"prime column", "REQ-001", []string{"src/checkout/prime-checkout.md"}, []string{"checkout"}},
		{"archived column after comma split", "REQ-002", []string{"src/cart/prime-cart.md"}, []string{"checkout"}},
		{"archived item trimmed inside backticks", "REQ-003", []string{"billing/prime-invoices.md"}, []string{"billing"}},
		{"archived item without space after comma", "REQ-004", []string{"old/prime-pay.md"}, []string{"billing"}},
		{"backticked area name", "REQ-005", []string{"src/search/prime-search.md"}, []string{"search"}},
		{"request table assignment", "REQ-042", nil, []string{"billing"}},
		{"backticked request id", "REQ-043", nil, []string{"checkout"}},
	}
	for _, mappingCase := range mappingCases {
		areas, mapped := areaMap.AreasForRequest(mappingCase.requestID, mappingCase.primeFiles)
		if !mapped || !slices.Equal(areas, mappingCase.wantAreas) {
			t.Errorf("%s: AreasForRequest = %v, %t; want %v, true", mappingCase.name, areas, mapped, mappingCase.wantAreas)
		}
	}
	if _, mapped := areaMap.AreasForRequest("REQ-006", []string{"none"}); mapped {
		t.Error("the literal none matched as a prime name")
	}

	withoutRequestTable, err := ParseAreaMap(areaMapHeader + "| checkout | none | `a/prime-a.md` | none | covered |\n")
	if err != nil {
		t.Fatalf("a map without the optional request table was refused: %v", err)
	}
	if areas, mapped := withoutRequestTable.AreasForRequest("REQ-001", []string{"a/prime-a.md"}); !mapped || !slices.Equal(areas, []string{"checkout"}) {
		t.Errorf("map without request table: %v, %t", areas, mapped)
	}

	crlf, err := ParseAreaMap(strings.ReplaceAll(areaMapHeader+"| checkout | none | `a/prime-a.md` | none | covered |\n", "\n", "\r\n"))
	if err != nil || crlf.AreaState("checkout") != "covered" {
		t.Errorf("CRLF map: state %q, error %v", crlf.AreaState("checkout"), err)
	}
}

// Each refusal is a map retire cannot trust: guessing past it could map a REQ to a covered
// area it does not belong to, and the UR would be deleted.
func TestParseAreaMapRefusesMalformedMaps(t *testing.T) {
	refusalCases := []struct {
		name, text, wantText string
	}{
		{"no area table", "# Areas\n\nNo table yet.\n", "no area table"},
		{"wrong cell count", areaMapHeader + "| checkout | none | none | covered |\n", "cell"},
		{"bad state", areaMapHeader + "| checkout | none | none | none | Covered |\n", "state"},
		{"empty area", areaMapHeader + "|  | none | none | none | covered |\n", "area"},
		{"repeated area", areaMapHeader + "| checkout | none | none | none | covered |\n| checkout | none | none | none | not covered |\n", "area"},
		{"prime name in two rows", areaMapHeader + "| checkout | none | `a/prime.md` | none | covered |\n| billing | none | none | `a/prime.md` | covered |\n", "prime"},
		{"request row names no area", areaMapHeader + "| checkout | none | none | none | covered |\n\n" + requestMapHeader + "| REQ-001 | billing |\n", "REQ-001"},
		{"request id in two rows", areaMapHeader + "| checkout | none | none | none | covered |\n| billing | none | none | none | covered |\n\n" + requestMapHeader + "| REQ-001 | checkout |\n| REQ-001 | billing |\n", "REQ-001"},
		{"request row wrong cell count", areaMapHeader + "| checkout | none | none | none | covered |\n\n" + requestMapHeader + "| REQ-001 |\n", "cell"},
	}
	for _, refusalCase := range refusalCases {
		t.Run(refusalCase.name, func(t *testing.T) {
			_, err := ParseAreaMap(refusalCase.text)
			if err == nil {
				t.Fatal("malformed map was accepted")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(refusalCase.wantText)) {
				t.Errorf("error %q does not name %q", err, refusalCase.wantText)
			}
		})
	}
	if _, err := ParseAreaMap(areaMapHeader + "| checkout | none | `src/prime.md` | `src/prime.md` | covered |\n"); err != nil {
		t.Errorf("a prime repeated in its own row's archived names was refused: %v", err)
	}
}

// The Mapping rule decides whether a REQ is safe to judge at all: a REQ with one prime the map
// does not list may belong to an uncovered area, so it must read as unmapped.
func TestAreaMapMapsRequestOnlyWhenEveryPrimeMatchesOrAssigned(t *testing.T) {
	areaMap, err := ParseAreaMap(areaMapHeader +
		"| alpha | none | `src/alpha/prime-alpha.md` | `src/old/prime-gone.md` | covered |\n" +
		"| beta | none | `src/beta/prime-beta.md` | none | not covered |\n\n" +
		requestMapHeader + "| REQ-009 | beta |\n")
	if err != nil {
		t.Fatal(err)
	}
	mappingCases := []struct {
		name       string
		requestID  string
		primeFiles []string
		wantAreas  []string
		wantMapped bool
	}{
		{"empty list is unmapped", "REQ-001", nil, nil, false},
		{"blank values are not values", "REQ-001", []string{"  ", ""}, nil, false},
		{"one unrowed value is unmapped", "REQ-002", []string{"src/alpha/prime-alpha.md", "src/other/prime-x.md"}, []string{"alpha"}, false},
		{"archived prime name matches", "REQ-003", []string{" src/old/prime-gone.md "}, []string{"alpha"}, true},
		{"union of areas", "REQ-004", []string{"src/beta/prime-beta.md", "src/alpha/prime-alpha.md"}, []string{"alpha", "beta"}, true},
		{"assigned by the request table", "REQ-009", nil, []string{"beta"}, true},
		{"assignment adds to the prime areas", "REQ-009", []string{"src/alpha/prime-alpha.md"}, []string{"alpha", "beta"}, true},
		{"assignment rescues an unrowed prime", "REQ-009", []string{"src/other/prime-x.md"}, []string{"beta"}, true},
		{"request id compares byte for byte", "REQ-9", nil, nil, false},
	}
	for _, mappingCase := range mappingCases {
		areas, mapped := areaMap.AreasForRequest(mappingCase.requestID, mappingCase.primeFiles)
		if mapped != mappingCase.wantMapped || !slices.Equal(areas, mappingCase.wantAreas) {
			t.Errorf("%s: AreasForRequest = %v, %t; want %v, %t", mappingCase.name, areas, mapped, mappingCase.wantAreas, mappingCase.wantMapped)
		}
	}
}
