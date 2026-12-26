package sharedprimitives

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MissingParentDirectories lists the folders that must be created before targetPaths can be
// written, parents first. Paths are relative to repositoryRoot. It refuses a parent that exists
// as a link or as something other than a folder, because a write would then leave the repository.
func MissingParentDirectories(repositoryRoot string, targetPaths []string) ([]string, error) {
	directorySet := map[string]bool{}
	for _, targetPath := range targetPaths {
		parent := filepath.Dir(filepath.FromSlash(targetPath))
		parts := strings.Split(filepath.ToSlash(parent), "/")
		current := ""
		missingParent := false
		for _, part := range parts {
			if part == "." || part == "" {
				continue
			}
			current = filepath.ToSlash(filepath.Join(current, part))
			if missingParent {
				directorySet[current] = true
				continue
			}
			info, err := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(current)))
			if os.IsNotExist(err) {
				missingParent = true
				directorySet[current] = true
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("path component %s is not a real directory", current)
			}
		}
	}
	directories := make([]string, 0, len(directorySet))
	for path := range directorySet {
		directories = append(directories, path)
	}
	sort.Slice(directories, func(i, j int) bool {
		firstDepth, secondDepth := strings.Count(directories[i], "/"), strings.Count(directories[j], "/")
		if firstDepth == secondDepth {
			return directories[i] < directories[j]
		}
		return firstDepth < secondDepth
	})
	return directories, nil
}
