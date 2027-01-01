package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitRepo is a temp git repo whose commits each set the plugin version.
type gitRepo struct {
	t   *testing.T
	dir string
}

func newGitRepo(t *testing.T) *gitRepo {
	t.Helper()
	r := &gitRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	return r
}

func (r *gitRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit records a commit with the plugin at version and returns its SHA.
func (r *gitRepo) commit(version string) string {
	r.t.Helper()
	p := filepath.Join(r.dir, versionFile)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"name":"fab","version":"`+version+`"}`), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", "version "+version)
	return r.git("rev-parse", "HEAD")
}

func TestAVersionBumpWithNoTagReleasesTheBumpCommit(t *testing.T) {
	r := newGitRepo(t)
	before, after := r.commit("1.2.14"), r.commit("1.3.0")
	got, err := releaseTag(r.dir, before, after)
	if err != nil || got != "v1.3.0 "+after {
		t.Fatalf("got %q, %v; want %q", got, err, "v1.3.0 "+after)
	}
}

func TestAPushThatLeavesTheVersionReleasesNothingEvenWhenUntagged(t *testing.T) {
	r := newGitRepo(t)
	before, after := r.commit("1.3.0"), r.commit("1.3.0")
	if got, err := releaseTag(r.dir, before, after); err != nil || got != "" {
		t.Fatalf("got %q, %v; want nothing", got, err)
	}
}

func TestABumpWhoseTagExistsReleasesNothing(t *testing.T) {
	r := newGitRepo(t)
	before, after := r.commit("1.2.14"), r.commit("1.3.0")
	r.git("tag", "v1.3.0")
	if got, err := releaseTag(r.dir, before, after); err != nil || got != "" {
		t.Fatalf("got %q, %v; want nothing", got, err)
	}
}

func TestABumpJudgedAgainAfterMainMovedStillNamesTheBumpCommit(t *testing.T) {
	r := newGitRepo(t)
	before, after := r.commit("1.2.14"), r.commit("1.3.0")
	later := r.commit("1.3.0")
	got, err := releaseTag(r.dir, before, after)
	if err != nil || got != "v1.3.0 "+after || strings.Contains(got, later) {
		t.Fatalf("got %q, %v; want %q", got, err, "v1.3.0 "+after)
	}
}

func TestAnUnreadableCommitIsAnErrorNotNothing(t *testing.T) {
	r := newGitRepo(t)
	after := r.commit("1.3.0")
	missing := strings.Repeat("0", 40)
	if got, err := releaseTag(r.dir, missing, after); err == nil {
		t.Fatalf("got %q with no error for an unreadable before commit", got)
	}
	if got, err := releaseTag(r.dir, after, missing); err == nil {
		t.Fatalf("got %q with no error for an unreadable after commit", got)
	}
}

func TestACloneWithoutHistoryAndTagsIsAnError(t *testing.T) {
	r := newGitRepo(t)
	r.commit("1.2.14")
	after := r.commit("1.3.0")
	r.git("tag", "v1.3.0")
	shallow := filepath.Join(t.TempDir(), "shallow")
	cmd := exec.Command("git", "clone", "-q", "--depth", "1", "--no-tags", "file://"+r.dir, shallow)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	if got, err := releaseTag(shallow, after, after); err == nil || !strings.Contains(err.Error(), "full history and tags") {
		t.Fatalf("got %q, %v; want an error asking for full history and tags", got, err)
	}
}
