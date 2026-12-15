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

func (g *gitRepo) commit(name, email, file, content, msg string) string {
	g.t.Helper()
	if err := os.WriteFile(filepath.Join(g.dir, file), []byte(content), 0o644); err != nil {
		g.t.Fatal(err)
	}
	g.tick++
	date := fmt.Sprintf("@%d +0000", 1700000000+g.tick*60)
	g.run("add", file)
	g.runEnv([]string{
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + email, "GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + email, "GIT_COMMITTER_DATE=" + date,
	}, "commit", "-q", "--no-gpg-sign", "-m", msg)
	return g.run("rev-parse", "HEAD")
}

func TestRepoLoadReadsOnlyThePullRequestRange(t *testing.T) {
	origin := newGitRepo(t, t.TempDir())
	origin.commit(ownerName, ownerEmail, "install.sh", shellcheckDirective+"SC2016\n", "Old bare directive")
	origin.commit("Someone", "someone@example.com", "old.go", "package old\n", "Old outside commit")
	origin.run("checkout", "-q", "-b", "feature")
	origin.commit(ownerName, ownerEmail, "x.go", "package x\n\nvar a = f() "+nolintDirective+"\n", "Add x")
	head := origin.commit(ownerName, ownerEmail, "y.go", "package x\n", "Add y")
	origin.run("checkout", "-q", "main")
	origin.commit("Someone", "someone@example.com", "later.go", "package later "+nolintDirective+"\n", "Later on main")

	pr := newGitRepo(t, t.TempDir())
	url := filepath.ToSlash(origin.dir)
	if !strings.HasPrefix(url, "/") {
		url = "/" + url
	}
	url = "file://" + url
	pr.run("fetch", "-q", "--no-tags", "--depth=1", url, head)
	pr.run("checkout", "-q", head)
	pr.run("fetch", "-q", "--no-tags", "--shallow-exclude=refs/heads/main", url, head)
	pr.run("fetch", "-q", "--no-tags", "--deepen=1", url, head)

	rng, err := Repo{Dir: pr.dir}.Load()
	if err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, c := range rng.Commits {
		subjects = append(subjects, strings.TrimSpace(c.Message))
		if c.AuthorEmail != ownerEmail || c.CommitterName != ownerName {
			t.Errorf("commit %s identity %s <%s> / %s", c.SHA, c.AuthorName, c.AuthorEmail, c.CommitterName)
		}
	}
	if !slices.Equal(subjects, []string{"Add y", "Add x"}) {
		t.Errorf("commits %v, want only the two branch commits", subjects)
	}
	if !slices.Equal(rng.Changed, []string{"x.go", "y.go"}) {
		t.Errorf("changed %v, want [x.go y.go]", rng.Changed)
	}
	want := []AddedLine{
		{"x.go", 1, "package x"}, {"x.go", 2, ""}, {"x.go", 3, "var a = f() " + nolintDirective},
		{"y.go", 1, "package x"},
	}
	if !slices.Equal(rng.Added, want) {
		t.Errorf("added %v\nwant %v", rng.Added, want)
	}
}

func TestRepoLoadRefusesFullClone(t *testing.T) {
	g := newGitRepo(t, t.TempDir())
	g.commit(ownerName, ownerEmail, "a.go", "package a\n", "Add a")
	if _, err := (Repo{Dir: g.dir}).Load(); err == nil {
		t.Fatal("Load read a non-shallow repository")
	}
}

func TestNewestCommit(t *testing.T) {
	got, err := newestCommit("1700000100 aaa\n1700000300 ccc\n1700000200 bbb\n")
	if err != nil || got != "ccc" {
		t.Fatalf("newestCommit = %q, %v; want ccc", got, err)
	}
	if _, err := newestCommit(""); err == nil {
		t.Fatal("no error for empty input")
	}
}
