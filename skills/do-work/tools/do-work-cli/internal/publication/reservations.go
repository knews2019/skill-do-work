package publication

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/rootedfs"
)

const publicationReservationDirectory = "do-work/.req-reservations"

var publicationReservationIDPattern = regexp.MustCompile(`^REQ-([0-9]+)$`)

func canonicalReservationPath(requestID string) (string, error) {
	number, ok := publicationReservationNumber(requestID)
	if !ok {
		return "", fmt.Errorf("request id %q has no positive numeric reservation identity", requestID)
	}
	return fmt.Sprintf("%s/REQ-%03d", publicationReservationDirectory, number), nil
}

func publicationReservationNumber(text string) (int, bool) {
	match := publicationReservationIDPattern.FindStringSubmatch(text)
	if match == nil {
		return 0, false
	}
	number, err := strconv.Atoi(match[1])
	return number, err == nil && number > 0
}

// existingReservationMarkers returns the sorted path of every marker spelling that claims
// requestID's numeric identity. New writers use canonicalReservationPath, while
// this read remains width-agnostic until legacy fixed-six markers have drained.
func existingReservationMarkers(repositoryRoot, requestID string) ([]string, error) {
	wantedNumber, ok := publicationReservationNumber(requestID)
	if !ok {
		return nil, fmt.Errorf("request id %q has no positive numeric reservation identity", requestID)
	}
	directory := absolutePath(repositoryRoot, publicationReservationDirectory)
	directoryInfo, err := os.Lstat(directory)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !directoryInfo.IsDir() {
		return nil, fmt.Errorf("reservation directory is not a real directory")
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	markerPaths := []string{}
	for _, entry := range entries {
		if number, parsed := publicationReservationNumber(entry.Name()); parsed && number == wantedNumber {
			markerPaths = append(markerPaths, publicationReservationDirectory+"/"+entry.Name())
		}
	}
	return markerPaths, nil
}

// readReservationMarker never follows a symlink: a planted link must not decide who owns a number.
func readReservationMarker(repositoryRoot, markerPath string) ([]byte, error) {
	repositoryHandle, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return nil, err
	}
	defer repositoryHandle.Close()
	markerInfo, err := repositoryHandle.Lstat(filepath.FromSlash(markerPath))
	if err != nil {
		return nil, err
	}
	if !markerInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("reservation marker is not a regular non-symlink file")
	}
	return rootedfs.ReadFile(repositoryHandle, filepath.FromSlash(markerPath))
}
