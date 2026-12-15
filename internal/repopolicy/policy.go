// Package repopolicy checks a pull request's commits, description and diff
// against the repository's contribution rules.
package repopolicy

import "strings"

const (
	ownerLogin = "xanderwasserman"
	ownerName  = "Alexander Wasserman"
	ownerEmail = "61466759+xanderwasserman@users.noreply.github.com"
)

// Commit is one commit in the pull request's range.
type Commit struct {
	SHA            string
	AuthorName     string
	AuthorEmail    string
	CommitterName  string
	CommitterEmail string
	Message        string
}

// AddedLine is a line the pull request adds, with its line number in the new file.
type AddedLine struct {
	Path string
	Line int
	Text string
}

// PullRequest holds everything the checks look at.
type PullRequest struct {
	Author   string
	HeadRepo string
	BaseRepo string
	Body     string
	Commits  []Commit
	Changed  []string
	Added    []AddedLine
}

// IsOwn reports whether the owner opened the pull request from a branch in this repository.
func (pr PullRequest) IsOwn() bool {
	return pr.Author == ownerLogin && pr.HeadRepo != "" && strings.EqualFold(pr.HeadRepo, pr.BaseRepo)
}

// Severity says whether a finding fails the job.
type Severity int

const (
	Error Severity = iota
	Warning
)

// Finding is one rule violation.
type Finding struct {
	Rule     string
	Severity Severity
	File     string
	Line     int
	Commit   string
	Problem  string
	Fix      string
}

// Check is one rule.
type Check interface {
	Rule() string
	// OwnOnly reports whether the rule applies only to the owner's own pull requests.
	OwnOnly() bool
	Check(pr PullRequest) []Finding
}

// DefaultChecks returns every rule the policy job enforces.
func DefaultChecks() []Check {
	return []Check{
		CommitIdentity{},
		CommitAttribution{},
		BodyLength{Limit: 150},
		VerifiedNote{},
		SuppressionReason{},
	}
}

// Report is the outcome of running the checks.
type Report struct {
	Findings []Finding
	Skipped  []string
}

// Failed reports whether any finding is an error.
func (r Report) Failed() bool {
	for _, f := range r.Findings {
		if f.Severity == Error {
			return true
		}
	}
	return false
}

// Run applies the checks, skipping owner-only rules for outside contributions.
func Run(pr PullRequest, checks []Check) Report {
	var r Report
	own := pr.IsOwn()
	for _, c := range checks {
		if c.OwnOnly() && !own {
			r.Skipped = append(r.Skipped, c.Rule())
			continue
		}
		r.Findings = append(r.Findings, c.Check(pr)...)
	}
	return r
}
