package repopolicy

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// Repo reads a pull request's range from a clone that holds both the base
// commit and HEAD, the pull request head.
type Repo struct{ Dir string }

// Range is what the pull request changes.
type Range struct {
	Commits []Commit
	Changed []string
	Added   []AddedLine
}

var fullSHA = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// Load reads the commits in base..HEAD and the diff from the merge base of
// base and HEAD. It fails unless base..HEAD holds exactly wantCommits commits.
func (g Repo) Load(base string, wantCommits int) (Range, error) {
	if !fullSHA.MatchString(base) {
		return Range{}, fmt.Errorf("base %q is not a full commit SHA", base)
	}
	log, err := g.git("log", "--format="+logFormat, "--end-of-options", base+"..HEAD")
	if err != nil {
		return Range{}, err
	}
	commits := parseLog(log)
	if len(commits) != wantCommits {
		return Range{}, fmt.Errorf("found %d commits in %s..HEAD but the pull request has %d", len(commits), short(base), wantCommits)
	}
	mergeBase, err := g.git("merge-base", "--end-of-options", base, "HEAD")
	if err != nil {
		return Range{}, err
	}
	mergeBase = strings.TrimSpace(mergeBase)
	names, err := g.git("diff", "--name-only", "-z", "-M", "--end-of-options", mergeBase, "HEAD")
	if err != nil {
		return Range{}, err
	}
	patch, err := g.git("-c", "core.quotePath=false", "diff", "--text", "--no-color", "--no-ext-diff", "--no-textconv",
		"--src-prefix=a/", "--dst-prefix=b/", "-M", "-U0", "--end-of-options", mergeBase, "HEAD")
	if err != nil {
		return Range{}, err
	}
	added, err := ParseAddedLines(strings.NewReader(patch))
	if err != nil {
		return Range{}, err
	}
	return Range{
		Commits: commits,
		Changed: strings.FieldsFunc(names, func(r rune) bool { return r == 0 }),
		Added:   added,
	}, nil
}

func (g Repo) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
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
