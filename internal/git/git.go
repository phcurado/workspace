// Package git wraps the git queries used by workspace: finding the repository
// root, checking gitignored paths, and listing changed files.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// ErrBaseRequired is returned when ChangedFiles is called with an empty base ref.
var ErrBaseRequired = errors.New("base ref is required")

// RepoRoot resolves the top-level directory of the git repository containing
// startDir. Outside a git repository it returns (absStartDir, false, nil).
func RepoRoot(ctx context.Context, startDir string) (string, bool, error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return "", false, err
	}
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
	cmd.Dir = abs
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return abs, false, nil
		}
		return "", false, err
	}
	root := strings.TrimSpace(out.String())
	if root == "" {
		return abs, false, nil
	}
	return root, true, nil
}

// ChangedFiles returns sorted, repo-relative slash paths that changed.
//
// When head is non-empty, compares `base..head` directly.
// When head is empty, compares the merge-base of `base` and HEAD (falling back
// to `base` if no merge-base exists) against the working tree, including
// untracked non-ignored files.
func ChangedFiles(ctx context.Context, repo, base, head string) ([]string, error) {
	if base == "" {
		return nil, ErrBaseRequired
	}
	seen := make(map[string]bool)
	if head != "" {
		files, err := runNullList(ctx, repo, "diff", "--name-only", "-z", base+".."+head)
		if err != nil {
			return nil, fmt.Errorf("git diff %s..%s: %w", base, head, err)
		}
		for _, f := range files {
			seen[f] = true
		}
	} else {
		ref := mergeBaseOrRef(ctx, repo, base)
		files, err := runNullList(ctx, repo, "diff", "--name-only", "-z", ref)
		if err != nil {
			return nil, fmt.Errorf("git diff %s: %w", ref, err)
		}
		for _, f := range files {
			seen[f] = true
		}
		untracked, err := runNullList(ctx, repo, "ls-files", "--others", "--exclude-standard", "-z")
		if err != nil {
			return nil, fmt.Errorf("git ls-files: %w", err)
		}
		for _, f := range untracked {
			seen[f] = true
		}
	}

	out := make([]string, 0, len(seen))
	for f := range seen {
		out = append(out, filepath.ToSlash(f))
	}
	sort.Strings(out)
	return out, nil
}

// CheckIgnored returns the subset of repo-relative paths ignored by git.
// Returns an empty map without error if repo is not a git repository.
func CheckIgnored(ctx context.Context, repo string, relPaths []string) (map[string]bool, error) {
	ignored := make(map[string]bool)
	if len(relPaths) == 0 {
		return ignored, nil
	}
	var stdin bytes.Buffer
	for _, p := range relPaths {
		stdin.WriteString(filepath.ToSlash(p))
		stdin.WriteByte(0)
	}
	cmd := exec.CommandContext(ctx, "git", "check-ignore", "-z", "--stdin")
	cmd.Dir = repo
	cmd.Stdin = &stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		// Exit code 1 means none of the paths are ignored; 128 means outside a git repo.
		if errors.As(err, &exitErr) && (exitErr.ExitCode() == 1 || exitErr.ExitCode() == 128) {
			return ignored, nil
		}
		return nil, fmt.Errorf("git check-ignore: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	for entry := range bytes.SplitSeq(stdout.Bytes(), []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		ignored[filepath.ToSlash(string(entry))] = true
	}
	return ignored, nil
}

func mergeBaseOrRef(ctx context.Context, repo, base string) string {
	cmd := exec.CommandContext(ctx, "git", "merge-base", base, "HEAD") //nolint:gosec // ref passed to fixed git binary
	cmd.Dir = repo
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return base
	}
	if mb := strings.TrimSpace(out.String()); mb != "" {
		return mb
	}
	return base
}

func runNullList(ctx context.Context, repo string, args ...string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // args passed to fixed git binary
	cmd.Dir = repo
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var out []string
	for entry := range bytes.SplitSeq(stdout.Bytes(), []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		out = append(out, string(entry))
	}
	return out, nil
}
