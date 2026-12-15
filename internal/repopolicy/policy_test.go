package repopolicy

import (
	"slices"
	"strings"
	"testing"
)

// Built by concatenation so this package's own diff adds no bare directive.
const (
	nolintDirective     = "//" + "nolint"
	shellcheckDirective = "# " + "shellcheck disable="
	psDirective         = "[Diagnostics.CodeAnalysis." + "SuppressMessageAttribute("
)

const thisRepo = "xanderwasserman/catsitter"

func ownCommit(sha, msg string) Commit {
	return Commit{SHA: sha, AuthorName: ownerName, AuthorEmail: ownerEmail,
		CommitterName: ownerName, CommitterEmail: ownerEmail, Message: msg}
}

// cleanPR passes every rule.
func cleanPR() PullRequest {
	return PullRequest{
		Author:   ownerLogin,
		HeadRepo: thisRepo,
		BaseRepo: thisRepo,
		Body:     "Pause the cat when the screen locks.\n\nVerified: ran the app on macOS and locked the screen.",
		Commits:  []Commit{ownCommit("a1", "Pause the cat when the screen locks")},
		Changed:  []string{"internal/app/app.go"},
		Added:    []AddedLine{{Path: "internal/app/app.go", Line: 3, Text: "\tpaused = true"}},
	}
}

// dirtyPR breaks every rule once.
func dirtyPR() PullRequest {
	pr := cleanPR()
	pr.Body = strings.Repeat("word ", 200)
	pr.Commits = []Commit{
		{SHA: "b1", AuthorName: "Someone", AuthorEmail: "someone@example.com",
			CommitterName: "Someone", CommitterEmail: "someone@example.com", Message: "Tidy"},
		ownCommit("b2", "Tidy\n\nCo-authored-by: Helper <helper@example.com>"),
	}
	pr.Added = append(pr.Added, AddedLine{Path: "internal/app/app.go", Line: 9, Text: "\tx := f() " + nolintDirective})
	return pr
}

func rules(r Report) []string {
	var out []string
	for _, f := range r.Findings {
		if !slices.Contains(out, f.Rule) {
			out = append(out, f.Rule)
		}
	}
	slices.Sort(out)
	return out
}

func TestIsOwn(t *testing.T) {
	cases := []struct {
		name               string
		author, head, base string
		want               bool
	}{
		{"owner same repo", ownerLogin, thisRepo, thisRepo, true},
		{"owner same repo, other case", ownerLogin, "XanderWasserman/Catsitter", thisRepo, true},
		{"owner from fork", ownerLogin, "xanderwasserman/catsitter-fork", thisRepo, false},
		{"other author same repo", "someone", thisRepo, thisRepo, false},
		{"other author fork", "someone", "someone/catsitter", thisRepo, false},
		{"deleted fork", ownerLogin, "", thisRepo, false},
	}
	for _, c := range cases {
		pr := PullRequest{Author: c.author, HeadRepo: c.head, BaseRepo: c.base}
		if got := pr.IsOwn(); got != c.want {
			t.Errorf("%s: IsOwn() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRunCleanOwnPRPasses(t *testing.T) {
	r := Run(cleanPR(), DefaultChecks())
	if len(r.Findings) != 0 || len(r.Skipped) != 0 || r.Failed() {
		t.Fatalf("clean PR: findings %v, skipped %v", r.Findings, r.Skipped)
	}
}

func TestRunOwnPRAppliesEveryRule(t *testing.T) {
	pr := dirtyPR()
	pr.Body = strings.Repeat("word ", 200) // no Verified: line either
	r := Run(pr, DefaultChecks())
	want := []string{"commit-attribution", "commit-identity", "pr-body-length", "suppression-reason", "verified-note"}
	if got := rules(r); !slices.Equal(got, want) {
		t.Fatalf("rules = %v, want %v", got, want)
	}
	if len(r.Skipped) != 0 {
		t.Fatalf("skipped %v for own PR", r.Skipped)
	}
	if !r.Failed() {
		t.Fatal("Failed() = false")
	}
}

func TestRunOutsideContributionsOnlyGetSuppressionRule(t *testing.T) {
	other := dirtyPR()
	other.Author, other.HeadRepo = "someone", thisRepo
	fork := dirtyPR()
	fork.HeadRepo = "xanderwasserman/catsitter-fork"

	for name, pr := range map[string]PullRequest{"other author": other, "fork": fork} {
		r := Run(pr, DefaultChecks())
		if got := rules(r); !slices.Equal(got, []string{"suppression-reason"}) {
			t.Errorf("%s: rules = %v, want only suppression-reason", name, got)
		}
		wantSkipped := []string{"commit-identity", "commit-attribution", "pr-body-length", "verified-note"}
		if !slices.Equal(r.Skipped, wantSkipped) {
			t.Errorf("%s: skipped = %v, want %v", name, r.Skipped, wantSkipped)
		}
		if !r.Failed() {
			t.Errorf("%s: bare suppression did not fail", name)
		}
	}
}

func TestReportFailedIgnoresWarnings(t *testing.T) {
	r := Report{Findings: []Finding{{Rule: "verified-note", Severity: Warning}}}
	if r.Failed() {
		t.Fatal("a warning failed the report")
	}
}
