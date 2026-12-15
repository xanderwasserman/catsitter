// Command repopolicy checks the pull request described by the PR_* environment
// variables against the repository's contribution rules and prints GitHub
// Actions annotations. It exits non-zero when any rule fails.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/xanderwasserman/catsitter/internal/repopolicy"
)

func main() {
	os.Exit(run())
}

func run() int {
	pr := repopolicy.PullRequest{
		Author:   os.Getenv("PR_AUTHOR"),
		HeadRepo: os.Getenv("PR_HEAD_REPO"),
		BaseRepo: os.Getenv("PR_BASE_REPO"),
		Body:     os.Getenv("PR_BODY"),
	}
	baseSHA := os.Getenv("PR_BASE_SHA")
	commits, err := strconv.Atoi(os.Getenv("PR_COMMITS"))
	if pr.Author == "" || pr.BaseRepo == "" || baseSHA == "" || err != nil {
		fail("PR_AUTHOR, PR_BASE_REPO, PR_BASE_SHA and PR_COMMITS must all be set.", "Run this from the policy workflow, which sets them.")
		return 2
	}
	rng, err := repopolicy.Repo{Dir: "."}.Load(baseSHA, commits)
	if err != nil {
		fail(err.Error()+".", "Re-run the job; the checkout must reach the base commit and the base branch must match the pull request.")
		return 2
	}
	pr.Commits, pr.Changed, pr.Added = rng.Commits, rng.Changed, rng.Added
	fmt.Printf("Checking %d commits and %d changed files.\n", len(pr.Commits), len(pr.Changed))

	report := repopolicy.Run(pr, repopolicy.DefaultChecks())
	for _, rule := range report.Skipped {
		fmt.Printf("Skipping %s: outside contribution (author %q, head repository %q).\n", rule, pr.Author, pr.HeadRepo)
	}
	for _, f := range report.Findings {
		fmt.Println(f.Annotation())
	}
	if report.Failed() {
		return 1
	}
	fmt.Println("All policy checks passed.")
	return 0
}

func fail(problem, fix string) {
	fmt.Println(repopolicy.Finding{Rule: "repopolicy", Problem: problem, Fix: fix}.Annotation())
}
