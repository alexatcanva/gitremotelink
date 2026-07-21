package claudeide

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LockFile mirrors ~/.claude/ide/<port>.lock written by the Claude Code
// IDE extension. The port is not in the JSON body; it comes from the
// filename.
type LockFile struct {
	PID              int64    `json:"pid"`
	WorkspaceFolders []string `json:"workspaceFolders"`
	IDEName          string   `json:"ideName"`
	Transport        string   `json:"transport"`
	RunningInWindows bool     `json:"runningInWindows"`
	AuthToken        string   `json:"authToken"`
	Port             int      `json:"-"`
}

// FindLockFile locates the lockfile whose workspace folder best matches
// cwd (longest matching prefix on a path-segment boundary).
func FindLockFile(cwd string) (LockFile, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return LockFile{}, fmt.Errorf("getting homedir: %w", err)
	}
	idePath := filepath.Join(homeDir, ".claude", "ide")

	entries, err := getLockEntries(idePath)
	if err != nil {
		return LockFile{}, err
	}

	best, ok := pickLockFile(cwd, entries)
	if !ok {
		return LockFile{}, fmt.Errorf(
			"no Claude Code IDE lockfile in %s matches cwd %s; "+
				"make sure your IDE is open with this folder as a workspace "+
				"and the Claude Code extension is active", idePath, cwd)
	}
	return best, nil
}

func getLockEntries(path string) ([]LockFile, error) {
	var lockfiles = []LockFile{}
	if err := filepath.WalkDir(path, lockFileWalkFunc(&lockfiles)); err != nil {
		return nil, fmt.Errorf("walking dir: %q, %w", path, err)
	}
	return lockfiles, nil
}

func lockFileWalkFunc(ref *[]LockFile) fs.WalkDirFunc {
	return func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.Type().IsDir(), !strings.HasSuffix(d.Name(), ".lock"):
			return nil
		}

		lf, err := unmarshalLockFile(path)
		if err != nil {
			return nil
		}
		port, err := strconv.Atoi(strings.TrimSuffix(d.Name(), ".lock"))
		if err != nil {
			return nil
		}
		lf.Port = port

		*ref = append(*ref, lf)
		return nil
	}
}

func unmarshalLockFile(path string) (LockFile, error) {
	var lf LockFile
	f, err := os.ReadFile(path)
	if err != nil {
		return lf, err
	}
	if err = json.Unmarshal(f, &lf); err != nil {
		return lf, err
	}
	return lf, nil
}

// TODO: Maybe we should add something to walk the the ppid tree too?
// in the case we are using the integrated terminal?
// :shrug:
func pickLockFile(cwd string, lockfiles []LockFile) (LockFile, bool) {
	sep := string(filepath.Separator)
	best := LockFile{}
	found := false
	bestMatchLen := -1
	for _, lock := range lockfiles {
		for _, wf := range lock.WorkspaceFolders {
			norm := strings.TrimSuffix(wf, sep)
			if norm == "" {
				continue
			}
			if cwd == norm || strings.HasPrefix(cwd, norm+sep) {
				if len(norm) > bestMatchLen {
					best = lock
					bestMatchLen = len(norm)
					found = true
				}
			}
		}
	}
	return best, found
}
