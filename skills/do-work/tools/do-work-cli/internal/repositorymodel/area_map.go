package repositorymodel

// AreaMap is a RED-commit stub; the GREEN commit implements the parser.
type AreaMap struct{}

// ParseAreaMap is a RED-commit stub.
func ParseAreaMap(text string) (AreaMap, error) { return AreaMap{}, nil }

// AreasForRequest is a RED-commit stub.
func (areaMap AreaMap) AreasForRequest(requestID string, primeFiles []string) ([]string, bool) {
	return nil, false
}

// AreaState is a RED-commit stub.
func (areaMap AreaMap) AreaState(areaName string) string { return "" }
