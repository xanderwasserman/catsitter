package repopolicy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type gitRepo struct {
	t      *testing.T
	dir    string
	config string
	tick   int
}

func newGitRepo(t *testing.T, dir string) *gitRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	empty := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	g := &gitRepo{t: t, dir: dir, config: empty}
	g.run("init", "-q", "-b", "main")
	return g
}

func (g *gitRepo) run(args ...string) string {
	g.t.Helper()
	return g.runEnv(nil, args...)
}

func (g *gitRepo) runEnv(env []string, args ...string) string {
	g.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = g.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+g.config, "GIT_CONFIG_NOSYSTEM=1")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		g.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (g *gitRepo) identity(name, email string) []string {
	g.tick++
	date := fmt.Sprintf("@%d +0000", 1700000000+g.tick*60)
	return []string{
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + email, "GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + email, "GIT_COMMITTER_DATE=" + date,
	}
}

func (g *gitRepo) commit(name, email, file, content, msg string) string {
	g.t.Helper()
	if err := os.WriteFile(filepath.Join(g.dir, file), []byte(content), 0o644); err != nil {
		g.t.Fatal(err)
	}
	g.run("add", file)
	g.runEnv(g.identity(name, email), "commit", "-q", "--no-gpg-sign", "-m", msg)
	return g.run("rev-parse", "HEAD")
}

func (g *gitRepo) merge(name, email, branch string) {
	g.t.Helper()
	g.runEnv(g.identity(name, email), "merge", "-q", "--no-ff", "--no-gpg-sign", "-m", "Merge "+branch, branch)
}

// mergedBaseRepo builds a pull request branch that merges main back in, with
// main moving on afterwards:
//
//	main:    c0 - c1 ------------ m1 ----------------- m2
//	                \               \
//	feature:         f1 (other) --- merge --- f2
//
// m1 adds a bare lint suppression on main only, and m2 gives it a reason, so
// a diff from m2 instead of the merge base m1 would show the bare line again.
func mergedBaseRepo(t *testing.T) (g *gitRepo, base string) {
	g = newGitRepo(t, t.TempDir())
	g.commit(ownerName, ownerEmail, "install.sh", shellcheckDirective+"SC2016\n", "Old bare directive")
	g.commit("Someone", "someone@example.com", "old.go", "package old\n", "Old outside commit")
	g.run("checkout", "-q", "-b", "feature")
	g.commit("Someone Else", "else@example.com", "x.go", "package x\n\nvar a = f() "+nolintDirective+"\n", "Add x")
	g.run("checkout", "-q", "main")
	g.commit("Someone", "someone@example.com", "later.sh", "\t"+shellcheckDirective+"SC2034\n", "Later on main")
	g.run("checkout", "-q", "feature")
	g.merge(ownerName, ownerEmail, "main")
	g.commit(ownerName, ownerEmail, "y.go", "package x\n", "Add y")
	g.run("checkout", "-q", "main")
	base = g.commit("Someone", "someone@example.com", "later.sh", "\t"+shellcheckDirective+"SC2034 # unused on purpose\n", "Explain the directive")
	g.run("checkout", "-q", "feature")
	return g, base
}

func TestRepoLoadWithBaseMergedIntoThePullRequest(t *testing.T) {
	g, base := mergedBaseRepo(t)
	rng, err := Repo{Dir: g.dir}.Load(base, 3)
	if err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, c := range rng.Commits {
		subjects = append(subjects, strings.TrimSpace(c.Message))
	}
	if !slices.Equal(subjects, []string{"Add y", "Merge main", "Add x"}) {
		t.Errorf("commits %v, want the two branch commits and the merge", subjects)
	}
	if !slices.Equal(rng.Changed, []string{"x.go", "y.go"}) {
		t.Errorf("changed %v, want [x.go y.go]", rng.Changed)
	}

	pr := PullRequest{Commits: rng.Commits, Added: rng.Added}
	identity := CommitIdentity{}.Check(pr)
	if len(identity) != 2 || identity[0].Commit != short(rng.Commits[2].SHA) {
		t.Errorf("identity findings %v, want author and committer of the commit made before the merge", identity)
	}
	suppressions := SuppressionReason{}.Check(pr)
	if len(suppressions) != 1 || suppressions[0].File != "x.go" || suppressions[0].Line != 3 {
		t.Errorf("suppression findings %v, want only x.go:3", suppressions)
	}
}

func TestRepoLoadFailsOnCommitCountMismatch(t *testing.T) {
	g, base := mergedBaseRepo(t)
	for _, want := range []int{2, 4} {
		_, err := Repo{Dir: g.dir}.Load(base, want)
		if err == nil || !strings.Contains(err.Error(), "found 3 commits") {
			t.Errorf("Load(base, %d) error = %v, want a count mismatch", want, err)
		}
	}
}

func TestRepoLoadRejectsBaseThatIsNotASHA(t *testing.T) {
	g, _ := mergedBaseRepo(t)
	for _, base := range []string{"main", "--all", "", strings.Repeat("g", 40)} {
		if _, err := (Repo{Dir: g.dir}).Load(base, 3); err == nil {
			t.Errorf("Load(%q) read the repository", base)
		}
	}
}

func TestRepoLoadReportsSuppressionHiddenByGitattributes(t *testing.T) {
	g := newGitRepo(t, t.TempDir())
	base := g.commit(ownerName, ownerEmail, "a.go", "package a\n", "Start")
	g.run("checkout", "-q", "-b", "feature")
	g.commit(ownerName, ownerEmail, ".gitattributes", "*.go -diff\n", "Mark Go files binary")
	g.commit(ownerName, ownerEmail, "x.go", "package x\n\nvar a = f() "+nolintDirective+"\n", "Add x")

	rng, err := Repo{Dir: g.dir}.Load(base, 2)
	if err != nil {
		t.Fatal(err)
	}
	got := SuppressionReason{}.Check(PullRequest{Added: rng.Added})
	if len(got) != 1 || got[0].File != "x.go" || got[0].Line != 3 {
		t.Fatalf("findings %v, want the bare directive at x.go:3", got)
	}
}

func TestRepoLoadTreatsARenameAsUnchangedLines(t *testing.T) {
	g := newGitRepo(t, t.TempDir())
	g.run("config", "diff.renames", "false")
	base := g.commit(ownerName, ownerEmail, "old.sh", shellcheckDirective+"SC2016\necho done\n", "Start")
	g.run("checkout", "-q", "-b", "feature")
	g.run("mv", "old.sh", "moved.sh")
	g.runEnv(g.identity(ownerName, ownerEmail), "commit", "-q", "--no-gpg-sign", "-m", "Rename the script")

	rng, err := Repo{Dir: g.dir}.Load(base, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rng.Changed, []string{"moved.sh"}) {
		t.Errorf("changed %v, want only the new name", rng.Changed)
	}
	if len(rng.Added) != 0 {
		t.Errorf("added %v, want none for a pure rename", rng.Added)
	}
}
