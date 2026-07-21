package gitlink

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBuild(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}

	git("init", "-b", "master")
	git("remote", "add", "origin", "git@github.com:Canva/infrastructure.git")
	file := filepath.Join(dir, "configs", "cloud net.yaml")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("a: 1\nb: 2\nc: 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	git("commit", "-m", "init")
	var sha string
	{
		out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
		if err != nil {
			t.Fatal(err)
		}
		sha = string(out[:len(out)-1])
	}

	got, err := Build(file, 2, 3, false)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	want := fmt.Sprintf("https://github.com/Canva/infrastructure/blob/%s/configs/cloud%%20net.yaml#L2-L3", sha)
	if got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}

	got, err = Build(file, 2, 2, true)
	if err != nil {
		t.Fatalf("Build(--main): %v", err)
	}
	want = "https://github.com/Canva/infrastructure/blob/master/configs/cloud%20net.yaml#L2"
	if got != want {
		t.Errorf("Build(--main) = %q, want %q", got, want)
	}
}

func TestParseRemote(t *testing.T) {
	tests := []struct {
		remote              string
		wantHost, wantOwner string
		wantRepo            string
		wantErr             bool
	}{
		{"git@github.com:Canva/infrastructure.git", "github.com", "Canva", "infrastructure", false},
		{"git@github.com:Canva/infrastructure", "github.com", "Canva", "infrastructure", false},
		{"https://github.com/Canva/infrastructure.git", "github.com", "Canva", "infrastructure", false},
		{"https://github.com/Canva/infrastructure", "github.com", "Canva", "infrastructure", false},
		{"ssh://git@github.com/Canva/infrastructure.git", "github.com", "Canva", "infrastructure", false},
		{"/local/path/repo.git", "", "", "", true},
		{"github.com", "", "", "", true},
	}
	for _, tt := range tests {
		host, owner, repo, err := ParseRemote(tt.remote)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseRemote(%q): want error, got %s/%s/%s", tt.remote, host, owner, repo)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseRemote(%q): %v", tt.remote, err)
			continue
		}
		if host != tt.wantHost || owner != tt.wantOwner || repo != tt.wantRepo {
			t.Errorf("ParseRemote(%q) = %s/%s/%s; want %s/%s/%s",
				tt.remote, host, owner, repo, tt.wantHost, tt.wantOwner, tt.wantRepo)
		}
	}
}
