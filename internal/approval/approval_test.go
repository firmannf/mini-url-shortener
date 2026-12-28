package approval

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func newRepo(t *testing.T) (Store, func(path, content string) string) {
	t.Helper()
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com",
			"-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	store := Store{Root: root}
	commit := func(path, content string) string {
		t.Helper()
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		run("add", "--", path)
		run("commit", "-q", "-m", "change")
		sha, err := store.Resolve("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		return sha
	}
	commit(ListFile, "# comment\nsafe/\n")
	return store, commit
}

func TestCodeApprovalEndsWhenProtectedCodeChanges(t *testing.T) {
	store, commit := newRepo(t)
	reviewed := commit("safe/a.go", "one")
	if _, err := store.CheckCode(reviewed); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("before approval: %v", err)
	}
	if _, err := store.ApproveCode(reviewed, "reviewer", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CheckCode(commit("other/b.go", "free")); err != nil {
		t.Fatalf("unprotected change ended the approval: %v", err)
	}
	if _, err := store.CheckCode(commit("safe/a.go", "two")); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("changed protected code: %v", err)
	}
}

func TestEmptyingTheListNeedsApproval(t *testing.T) {
	store, commit := newRepo(t)
	if _, err := store.ApproveCode(commit("safe/a.go", "one"), "reviewer", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CheckCode(commit(ListFile, "")); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("emptied list: %v", err)
	}
}

func TestReleaseApprovalCoversOneTagAtOneCommit(t *testing.T) {
	store, commit := newRepo(t)
	tag := func(name, sha string) {
		t.Helper()
		if _, err := store.git("tag", "-f", name, sha); err != nil {
			t.Fatal(err)
		}
	}
	first := commit("a", "1")
	tag("v1.0.0", first)
	tag("v1.0.1", first)
	record, err := store.ApproveRelease("v1.0.0", "manager", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CheckRelease("v1.0.0", record.Ticket); err != nil {
		t.Fatal(err)
	}
	for _, ticket := range []string{"", "CHG-9999", "../code/x"} {
		if _, err := store.CheckRelease("v1.0.0", ticket); !errors.Is(err, ErrNotApproved) {
			t.Fatalf("ticket %q: %v", ticket, err)
		}
	}
	for _, version := range []string{"v1.0.1", first, "HEAD", "v1.0", "v01.0.0"} {
		if _, err := store.CheckRelease(version, record.Ticket); !errors.Is(err, ErrNotApproved) {
			t.Fatalf("version %q: %v", version, err)
		}
	}
	tag("v1.0.0", commit("a", "2"))
	if _, err := store.CheckRelease("v1.0.0", record.Ticket); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("moved tag: %v", err)
	}
}
