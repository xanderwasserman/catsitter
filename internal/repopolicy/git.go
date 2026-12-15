package repopolicy

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Repo reads a pull request's range from a shallow fetch of its head that
// stops at the merge base, as made by the policy workflow:
//
//	git fetch --shallow-exclude=refs/heads/<base> origin <head>
//	git fetch --deepen=1 origin <head>
//
// The shallow boundary is then the merge base, so nothing older is read.
type Repo struct{ Dir string }

// Range is what the pull request changes.
type Range struct {
	Commits []Commit
	Changed []string
	Added   []AddedLine
}

// Load reads the commits from the merge base to HEAD and the diff between them.
func (g Repo) Load() (Range, error) {
	bases, err := g.shallowBoundary()
	if err != nil {
		return Range{}, err
	}
	log, err := g.git(append([]string{"log", "--format=" + logFormat, "HEAD", "--not"}, bases...)...)
	if err != nil {
		return Range{}, err
	}
	stamps, err := g.git(append([]string{"log", "--no-walk", "--format=%ct %H"}, bases...)...)
	if err != nil {
		return Range{}, err
	}
	base, err := newestCommit(stamps)
	if err != nil {
		return Range{}, err
	}
	names, err := g.git("diff", "--name-only", "-z", "-M", base, "HEAD")
	if err != nil {
		return Range{}, err
	}
	patch, err := g.git("-c", "core.quotePath=false", "diff", "--no-color", "--no-ext-diff", "--no-textconv",
		"--src-prefix=a/", "--dst-prefix=b/", "-M", "-U0", base, "HEAD")
	if err != nil {
		return Range{}, err
	}
	added, err := ParseAddedLines(strings.NewReader(patch))
	if err != nil {
		return Range{}, err
	}
	return Range{
		Commits: parseLog(log),
		Changed: strings.FieldsFunc(names, func(r rune) bool { return r == 0 }),
		Added:   added,
	}, nil
}

func (g Repo) shallowBoundary() ([]string, error) {
	path, err := g.git("rev-parse", "--git-path", "shallow")
	if err != nil {
		return nil, err
	}
	path = strings.TrimSpace(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(g.Dir, path)
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(bytes.TrimSpace(data)) == 0) {
		return nil, errors.New("the repository is not a shallow fetch of the pull request range, so the merge base is unknown")
	}
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(data)), nil
}

func (g Repo) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

const logFormat = "%H%x1f%an%x1f%ae%x1f%cn%x1f%ce%x1f%B%x1e"

func parseLog(out string) []Commit {
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		f := strings.SplitN(strings.TrimLeft(rec, "\n"), "\x1f", 6)
		if len(f) < 6 {
			continue
		}
		commits = append(commits, Commit{
			SHA: f[0], AuthorName: f[1], AuthorEmail: f[2],
			CommitterName: f[3], CommitterEmail: f[4], Message: f[5],
		})
	}
	return commits
}

// newestCommit picks the latest-committed of "<unix time> <sha>" lines.
func newestCommit(stamps string) (string, error) {
	best, bestTime := "", int64(-1)
	for _, line := range strings.Split(strings.TrimSpace(stamps), "\n") {
		ts, sha, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		t, err := strconv.ParseInt(ts, 10, 64)
		if err != nil {
			return "", fmt.Errorf("bad commit time %q", line)
		}
		if t > bestTime {
			best, bestTime = sha, t
		}
	}
	if best == "" {
		return "", errors.New("no merge base found")
	}
	return best, nil
}
