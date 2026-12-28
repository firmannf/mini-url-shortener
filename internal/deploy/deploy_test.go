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

	release := func(env string) error {
		target, err := New(root, env)
		if err != nil {
			t.Fatal(err)
		}
		_, err = target.Release(t.Context(), "HEAD", "")
		return err
	}
	for _, env := range []string{"staging", "prod"} {
		if err := release(env); !errors.Is(err, approval.ErrNotApproved) {
			t.Fatalf("%s without code approval: %v", env, err)
		}
	}
	if _, err := store.ApproveCode(commit, "reviewer", ""); err != nil {
		t.Fatal(err)
	}
	if err := release("prod"); !errors.Is(err, approval.ErrNotApproved) {
		t.Fatalf("prod without a ticket: %v", err)
	}
}

func TestUnknownEnvironment(t *testing.T) {
	if _, err := New(".", "production"); err == nil {
		t.Fatal("unknown environment accepted")
	}
}
