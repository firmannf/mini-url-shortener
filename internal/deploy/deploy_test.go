package deploy

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/firmannf/mini-url-shortener/internal/approval"
)

func TestReleaseRefusesWithoutApproval(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{approval.ListFile: "safe/\n", "safe/a": "1"} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	store := approval.Store{Root: root}
	commit, err := store.Resolve("HEAD")
	if err != nil {
		t.Fatal(err)
	}

	if out, err := exec.Command("git", "-C", root, "tag", "v1.0.0").CombinedOutput(); err != nil {
		t.Fatalf("tag: %s", out)
	}
	release := func(env, version string) error {
		target, err := New(root, env)
		if err != nil {
			t.Fatal(err)
		}
		_, err = target.Release(t.Context(), version, "CHG-0001")
		return err
	}
	for _, env := range []string{"staging", "prod"} {
		if err := release(env, "v1.0.0"); !errors.Is(err, approval.ErrNotApproved) {
			t.Fatalf("%s without code approval: %v", env, err)
		}
	}
	if _, err := store.ApproveCode(commit, "reviewer", ""); err != nil {
		t.Fatal(err)
	}
	if err := release("prod", "v1.0.0"); !errors.Is(err, approval.ErrNotApproved) {
		t.Fatalf("prod without a ticket: %v", err)
	}
	if _, err := store.ApproveRelease("v1.0.0", "manager", ""); err != nil {
		t.Fatal(err)
	}
	if err := release("prod", commit); !errors.Is(err, approval.ErrNotApproved) {
		t.Fatalf("prod by commit, not tag: %v", err)
	}
}

func TestUnknownEnvironment(t *testing.T) {
	if _, err := New(".", "production"); err == nil {
		t.Fatal("unknown environment accepted")
	}
}
