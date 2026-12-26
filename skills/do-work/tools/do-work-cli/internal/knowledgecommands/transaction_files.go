package knowledgecommands

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/gittransaction"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/rootedfs"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
)

// rootedCreateTestHook is nil in production and lets tests deterministically
// replace a validated parent immediately before rooted publication.
var rootedCreateTestHook func(repositoryRoot, relative string)

func publishTransactionFile(repositoryRoot string, recorder *gittransaction.MutationRecorder, relative string, contents []byte, mode os.FileMode, private bool) error {
	relative = filepath.ToSlash(filepath.Clean(relative))
	absolute := filepath.Join(repositoryRoot, filepath.FromSlash(relative))
	info, err := os.Lstat(absolute)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("target %s is not a regular file", relative)
		}
		if err := recorder.RecordTouched(relative); err != nil {
			return err
		}
		if err := replaceRootedFile(repositoryRoot, relative, contents, info.Mode()); err != nil {
			return err
		}
	} else if os.IsNotExist(err) {
		if rootedCreateTestHook != nil {
			rootedCreateTestHook(repositoryRoot, relative)
		}
		// Ownership is the successful rooted create, so the transaction learns about the
		// destination only once this invocation has actually published it.
		if err := createRootedFile(repositoryRoot, relative, contents, mode); err != nil {
			return err
		}
		if err := recorder.RecordCreated(relative); err != nil {
			return err
		}
	} else {
		return err
	}
	if private {
		return recorder.RecordPublished(relative)
	}
	return nil
}

func createRootedFile(repositoryRoot, relative string, contents []byte, mode os.FileMode) error {
	root, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	rel := filepath.FromSlash(relative)
	file, err := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode.Perm())
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = root.Remove(rel)
		}
	}()
	if _, err = file.Write(contents); err != nil {
		file.Close()
		return err
	}
	if err = file.Chmod(mode); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	keep = true
	return nil
}

func replaceRootedFile(repositoryRoot, relative string, contents []byte, mode os.FileMode) error {
	root, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	rel := filepath.FromSlash(relative)
	before, err := root.Lstat(rel)
	if err != nil || !before.Mode().IsRegular() {
		return fmt.Errorf("unsafe replacement target %s", relative)
	}
	old, err := rootedfs.ReadFile(root, rel)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(old)
	suffix := make([]byte, 8)
	if _, err = rand.Read(suffix); err != nil {
		return err
	}
	temp := filepath.Join(filepath.Dir(rel), "."+filepath.Base(rel)+".tmp-"+hex.EncodeToString(suffix))
	if err = createRootedFileWithRoot(root, temp, contents, mode); err != nil {
		return err
	}
	defer root.Remove(temp)
	current, err := root.Lstat(rel)
	if err != nil || !os.SameFile(before, current) {
		return fmt.Errorf("target %s changed before publication", relative)
	}
	currentBytes, err := rootedfs.ReadFile(root, rel)
	if err != nil || sha256.Sum256(currentBytes) != digest {
		return fmt.Errorf("target %s contents changed before publication", relative)
	}
	return rootedfs.Rename(root, temp, rel)
}

func createRootedFileWithRoot(root *os.Root, relative string, contents []byte, mode os.FileMode) error {
	file, err := root.OpenFile(relative, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode.Perm())
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = root.Remove(relative)
		}
	}()
	if _, err = file.Write(contents); err != nil {
		file.Close()
		return err
	}
	if err = file.Chmod(mode); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	keep = true
	return nil
}

func createTransactionDirectories(repositoryRoot string, recorder *gittransaction.MutationRecorder, directories []string) error {
	root, err := os.OpenRoot(repositoryRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	sort.Slice(directories, func(i, j int) bool { return strings.Count(directories[i], "/") < strings.Count(directories[j], "/") })
	for _, directory := range directories {
		if err = root.Mkdir(filepath.FromSlash(directory), 0o755); err != nil {
			return err
		}
		if err = recorder.RecordCreatedDirectory(directory); err != nil {
			return err
		}
	}
	return nil
}

func absentDirectories(root string, directories []string) []string {
	result := []string{}
	for _, directory := range sharedprimitives.UniqueSortedStrings(directories) {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(directory))); os.IsNotExist(err) {
			result = append(result, directory)
		}
	}
	return result
}

func appendFindingOption(argv []string, name, value string) []string {
	for index, item := range argv {
		if item == name || strings.HasPrefix(item, name+"=") {
			if item == name && index+1 < len(argv) {
				argv[index+1] = value
			}
			return argv
		}
	}
	return append(argv, name, value)
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	if number, ok := value.(json.Number); ok {
		return number.String()
	}
	return fmt.Sprint(value)
}

func intValue(value any) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case json.Number:
		n, _ := typed.Int64()
		return int(n)
	default:
		n, _ := strconv.Atoi(stringValue(value))
		return n
	}
}

func pathInside(root, target string) bool {
	relative, err := filepath.Rel(root, target)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
