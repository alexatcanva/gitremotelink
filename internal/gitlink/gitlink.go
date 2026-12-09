// Package gitlink builds remote permalinks (GitHub blob URLs) for local
// files by shelling out to git. Only GitHub-style URLs are implemented
// for now.
package gitlink

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Build returns a permalink like
//
//	https://github.com/Owner/repo/blob/<ref>/<path>#L10-L20
//
// for the given absolute file path. Lines are 1-indexed; endLine <=
// startLine produces a single-line fragment. With useDefaultBranch the
// ref is the repo's default branch (main/master) instead of the HEAD
// commit SHA.
func Build(absPath string, startLine, endLine int, useDefaultBranch bool) (string, error) {
	// git reports physical paths; resolve symlinks (e.g. /tmp on macOS)
	// so filepath.Rel below compares like with like.
	if resolved, err := filepath.EvalSymlinks(absPath); err == nil {
		absPath = resolved
	}
	dir := filepath.Dir(absPath)

	root, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("%s is not inside a git repository: %w", absPath, err)
	}
	rel, err := filepath.Rel(root, absPath)
	if err != nil {
		return "", err
	}

	remote, err := runGit(dir, "remote", "get-url", "origin")
	if err != nil {
		return "", fmt.Errorf("getting origin remote: %w", err)
	}
	host, owner, repo, err := ParseRemote(remote)
	if err != nil {
		return "", err
	}

	var ref string
	if useDefaultBranch {
		ref, err = defaultBranch(dir)
	} else {
		ref, err = runGit(dir, "rev-parse", "HEAD")
	}
	if err != nil {
		return "", err
	}

	u := url.URL{
		Scheme: "https",
		Host:   host,
		Path:   path.Join("/", owner, repo, "blob", ref, filepath.ToSlash(rel)),
	}
	if endLine > startLine {
		u.Fragment = fmt.Sprintf("L%d-L%d", startLine, endLine)
	} else {
		u.Fragment = fmt.Sprintf("L%d", startLine)
	}
	if slices.Contains(
		[]string{".md", ".rst", ".asciidoc", ".adoc"}, filepath.Ext(absPath),
	) {
		q := u.Query()
		q.Add("plain", "1")
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

// ParseRemote extracts host, owner and repo from a git remote URL in
// scp-like (git@github.com:Owner/repo.git), ssh:// or https:// form.
func ParseRemote(remote string) (host, owner, repo string, err error) {
	remote = strings.TrimSpace(remote)
	var repoPath string

	switch {
	case strings.Contains(remote, "://"):
		u, perr := url.Parse(remote)
		if perr != nil {
			return "", "", "", fmt.Errorf("parsing remote %q: %w", remote, perr)
		}
		host = u.Hostname()
		repoPath = u.Path
	case strings.Contains(remote, ":"):
		// scp-like syntax: [user@]host:path
		hostPart, pathPart, _ := strings.Cut(remote, ":")
		if _, h, ok := strings.Cut(hostPart, "@"); ok {
			hostPart = h
		}
		host = hostPart
		repoPath = pathPart
	default:
		return "", "", "", fmt.Errorf("unrecognized remote URL %q", remote)
	}

	repoPath = strings.TrimSuffix(strings.Trim(repoPath, "/"), ".git")
	parts := strings.Split(repoPath, "/")
	if host == "" || len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", "", fmt.Errorf("cannot derive owner/repo from remote %q", remote)
	}
	return host, parts[0], parts[1], nil
}

// defaultBranch resolves the remote's default branch, falling back to
// whichever of main/master exists locally.
func defaultBranch(dir string) (string, error) {
	if ref, err := runGit(dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		return strings.TrimPrefix(ref, "origin/"), nil
	}
	for _, b := range []string{"main", "master"} {
		if _, err := runGit(dir, "show-ref", "--verify", "refs/heads/"+b); err == nil {
			return b, nil
		}
	}
	return "", errors.New("could not determine default branch (tried origin/HEAD, main, master)")
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}
