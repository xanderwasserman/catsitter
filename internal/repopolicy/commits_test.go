package repopolicy

import "testing"

func TestCommitIdentity(t *testing.T) {
	webFlow := ownCommit("c3", "Merge")
	webFlow.CommitterName, webFlow.CommitterEmail = webFlowName, webFlowEmail

	badAuthor := ownCommit("c4", "Tidy")
	badAuthor.AuthorEmail = "alex@example.com"

	badCommitter := ownCommit("c5", "Tidy")
	badCommitter.CommitterName = "Alex"

	webFlowOtherAuthor := webFlow
	webFlowOtherAuthor.SHA, webFlowOtherAuthor.AuthorName = "c6", "Someone"

	cases := []struct {
		name   string
		commit Commit
		want   int
	}{
		{"owner", ownCommit("c1", "Tidy"), 0},
		{"web-flow committer with owner author", webFlow, 0},
		{"wrong author email", badAuthor, 1},
		{"wrong committer name", badCommitter, 1},
		{"web-flow committer with other author", webFlowOtherAuthor, 2},
	}
	for _, c := range cases {
		got := CommitIdentity{}.Check(PullRequest{Commits: []Commit{c.commit}})
		if len(got) != c.want {
			t.Errorf("%s: %d findings %v, want %d", c.name, len(got), got, c.want)
		}
		for _, f := range got {
			if f.Commit != c.commit.SHA || f.Rule != "commit-identity" {
				t.Errorf("%s: finding %+v", c.name, f)
			}
		}
	}
}

func TestCommitAttribution(t *testing.T) {
	flagged := []string{
		"Tidy\n\nCo-authored-by: Someone <someone@example.com>",
		"Tidy\n\nco-authored-by: Someone <someone@example.com>",
		"Tidy\n\nAI-Assisted: yes",
		"Tidy\n\nAssisted-by: a tool",
		"Tidy\n\nCursor-Agent: v1",
		"Tidy\n\nGenerated-by: a tool",
		"Tidy\n\nGenerated with [Claude Code](https://example.com)",
		"Tidy\n\nMade with Cursor",
		"Tidy\n\nwritten by an AI",
		"Tidy\n\nReported-by: helper-bot@example.com",
		"Tidy\n\nThanks: dependabot[bot]@users.noreply.github.com",
		"Tidy\n\nSee noreply@anthropic.com",
	}
	for _, msg := range flagged {
		got := CommitAttribution{}.Check(PullRequest{Commits: []Commit{ownCommit("d1", msg)}})
		if len(got) != 1 {
			t.Errorf("%q: %d findings, want 1", msg, len(got))
		}
	}

	clean := []string{
		"Close the database cursor after each query",
		"Move the cursor a pixel and back\n\nThe cursor moves made with care keep chat apps awake.",
		"Generated with go generate",
		"Fix: keep the menu open\n\nReviewed-by: Alexander Wasserman <" + ownerEmail + ">",
		"Explain the agent string sent to GitHub",
	}
	for _, msg := range clean {
		if got := (CommitAttribution{}).Check(PullRequest{Commits: []Commit{ownCommit("d2", msg)}}); len(got) != 0 {
			t.Errorf("%q: findings %v, want none", msg, got)
		}
	}
}
