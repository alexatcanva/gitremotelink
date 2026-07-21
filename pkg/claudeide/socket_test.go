package claudeide

import (
	"os"
	"path/filepath"
	"testing"
)

func writeLock(t *testing.T, dir, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGetLockEntries(t *testing.T) {
	dir := t.TempDir()
	writeLock(t, dir, "12345.lock",
		`{"pid":1,"workspaceFolders":["/Users/x/dev/repo"],"ideName":"VS Code","transport":"ws","authToken":"tok"}`)
	writeLock(t, dir, "99999.lock", `not json`)
	writeLock(t, dir, "notaport.lock",
		`{"pid":2,"workspaceFolders":["/Users/x/dev/other"],"authToken":"tok2"}`)
	writeLock(t, dir, "README.md", "ignore me")

	entries, err := getLockEntries(dir)
	if err != nil {
		t.Fatalf("getLockEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("want 1 valid entry, got %d: %#v", len(entries), entries)
	}
	got := entries[0]
	if got.Port != 12345 || got.AuthToken != "tok" || got.IDEName != "VS Code" {
		t.Errorf("unexpected entry: %#v", got)
	}
}

func TestPickLockFile(t *testing.T) {
	locks := []LockFile{
		{Port: 1, WorkspaceFolders: []string{"/Users/x/dev"}},
		{Port: 2, WorkspaceFolders: []string{"/Users/x/dev/repo"}},
		{Port: 3, WorkspaceFolders: []string{"/Users/x/dev/repo-other"}},
	}

	tests := []struct {
		cwd      string
		wantPort int
		wantOK   bool
	}{
		{"/Users/x/dev/repo/sub/dir", 2, true},   // longest match wins
		{"/Users/x/dev/repo", 2, true},           // exact match
		{"/Users/x/dev/repofoo", 1, true},        // no false prefix match on port 2
		{"/Users/x/dev/repo-other/pkg", 3, true}, // sibling folder
		{"/Users/y/elsewhere", 0, false},
	}
	for _, tt := range tests {
		got, ok := pickLockFile(tt.cwd, locks)
		if ok != tt.wantOK || got.Port != tt.wantPort {
			t.Errorf("pickLockFile(%q) = port %d, ok %v; want port %d, ok %v",
				tt.cwd, got.Port, ok, tt.wantPort, tt.wantOK)
		}
	}
}
