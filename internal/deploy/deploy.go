// Package deploy simulates release, status and rollback on this machine. Each
// environment is a real process with its own port, database and log.
package deploy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/firmannf/mini-url-shortener/internal/approval"
	"github.com/firmannf/mini-url-shortener/internal/traffic"
)

var ports = map[string]int{"dev": 8081, "staging": 8082, "prod": 8083}

// Environment is one simulated deployment target.
type Environment struct {
	Name string
	root string
	port int
}

// State records what an environment is running.
type State struct {
	Current    string    `json:"current"`
	Previous   string    `json:"previous,omitempty"`
	PID        int       `json:"pid"`
	ReleasedAt time.Time `json:"released_at"`
}

// Status is the health of an environment under a short burst of traffic.
type Status struct {
	Environment string  `json:"environment"`
	Version     string  `json:"version"`
	URL         string  `json:"url"`
	Requests    int64   `json:"requests"`
	ErrorRate   float64 `json:"redirect_error_rate_percent"`
	P95         float64 `json:"redirect_p95_ms"`
}

// New returns the named environment for the repository at root.
func New(root, name string) (*Environment, error) {
	port, ok := ports[name]
	if !ok {
		return nil, fmt.Errorf("unknown environment %q: use dev, staging or prod", name)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	// Lets the release rehearsal run beside environments that are already up.
	if raw := os.Getenv("DEPLOY_PORT_OFFSET"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil {
			return nil, fmt.Errorf("parse DEPLOY_PORT_OFFSET: %w", err)
		}
		port += offset
	}
	return &Environment{Name: name, root: absolute, port: port}, nil
}

// URL is where the environment listens.
func (e *Environment) URL() string { return fmt.Sprintf("http://localhost:%d", e.port) }

// Dir holds the environment's database, log and state.
func (e *Environment) Dir() string { return filepath.Join(e.root, "var", "envs", e.Name) }

// Release builds version, checks its approvals and makes it live. Staging
// needs approved protected code; production also needs a
// version tag and a change ticket for it.
func (e *Environment) Release(ctx context.Context, version, ticket string) (State, error) {
	store := approval.Store{Root: e.root}
	commit, err := store.Resolve(version)
	if err != nil {
		return State{}, err
	}
	if err := e.authorize(store, version, commit, ticket); err != nil {
		return State{}, err
	}
	if err := e.build(ctx, commit); err != nil {
		return State{}, err
	}
	old, err := e.State()
	if err != nil {
		return State{}, err
	}
	next := State{Current: commit, Previous: old.Current}
	if old.Current == commit {
		next.Previous = old.Previous
	}
	live, err := e.swap(ctx, old, next)
	if err != nil && old.Current != "" {
		if _, restoreErr := e.swap(ctx, State{}, old); restoreErr != nil {
			return State{}, errors.Join(err, fmt.Errorf("restore %s: %w", old.Current[:7], restoreErr))
		}
		return State{}, fmt.Errorf("%w; %s is live again", err, old.Current[:7])
	}
	return live, err
}

func (e *Environment) authorize(store approval.Store, version, commit, ticket string) error {
	if e.Name == "dev" {
		return nil
	}
	if _, err := store.CheckCode(commit); err != nil {
		return err
	}
	if e.Name == "prod" {
		_, err := store.CheckRelease(version, ticket)
		return err
	}
	return nil
}

// Rollback makes the previous version live. It needs no approval, so it is
// always available during an incident.
func (e *Environment) Rollback(ctx context.Context) (State, error) {
	old, err := e.State()
	if err != nil {
		return State{}, err
	}
	if old.Previous == "" {
		return State{}, fmt.Errorf("%s has no previous version to roll back to", e.Name)
	}
	return e.swap(ctx, old, State{Current: old.Previous, Previous: old.Current})
}

// Status sends the smoke test traffic and reports the result.
func (e *Environment) Status(ctx context.Context) (Status, error) {
	state, err := e.State()
	if err != nil {
		return Status{}, err
	}
	if state.Current == "" {
		return Status{}, fmt.Errorf("nothing is released to %s", e.Name)
	}
	profile, err := traffic.LoadProfile(filepath.Join(e.root, "ops", "traffic", "smoke.json"))
	if err != nil {
		return Status{}, err
	}
	seen, err := traffic.Run(ctx, e.URL(), profile, 1)
	if err != nil {
		return Status{}, fmt.Errorf("%s is not healthy: %w", e.Name, err)
	}
	return Status{
		Environment: e.Name, Version: state.Current[:7], URL: e.URL(),
		Requests: seen.Requests, ErrorRate: seen.ErrorRate(), P95: seen.P95(),
	}, nil
}

// Stop ends the environment's process and keeps its data.
func (e *Environment) Stop(ctx context.Context) error {
	state, err := e.State()
	if err != nil {
		return err
	}
	return e.stop(ctx, state)
}

// State reads what the environment is running. It is zero before a release.
func (e *Environment) State() (State, error) {
	var state State
	data, err := os.ReadFile(filepath.Join(e.Dir(), "state.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	return state, json.Unmarshal(data, &state)
}

func (e *Environment) releaseDir(commit string) string {
	return filepath.Join(e.root, "var", "releases", commit)
}

// build compiles commit from Git, never from uncommitted files.
func (e *Environment) build(ctx context.Context, commit string) error {
	target := e.releaseDir(commit)
	if _, err := os.Stat(target); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(target), "build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	archive, err := command(ctx, e.root, nil, "git", "archive", "--format=tar", commit).Output()
	if err != nil {
		return fmt.Errorf("export %s: %w", commit[:7], err)
	}
	extract := command(ctx, work, nil, "tar", "-xf", "-")
	extract.Stdin = bytes.NewReader(archive)
	if out, err := extract.CombinedOutput(); err != nil {
		return fmt.Errorf("extract %s: %w\n%s", commit[:7], err, out)
	}
	if out, err := command(ctx, work, nil, "go", "build", "-buildvcs=false",
		"-ldflags", "-X main.version="+commit[:7], "-o", "bin/", "./cmd/rest", "./cmd/migrate", "./cmd/seed").CombinedOutput(); err != nil {
		return fmt.Errorf("build %s: %w\n%s", commit[:7], err, out)
	}
	return os.Rename(work, target)
}

// swap stops one version and starts another.
func (e *Environment) swap(ctx context.Context, from, to State) (State, error) {
	if err := e.stop(ctx, from); err != nil {
		return State{}, err
	}
	if err := os.MkdirAll(e.Dir(), 0o755); err != nil {
		return State{}, err
	}

	dir := e.releaseDir(to.Current)
	settings := []string{
		fmt.Sprintf("ADDR=localhost:%d", e.port),
		"BASE_URL=" + e.URL(),
		"DATABASE_PATH=" + filepath.Join(e.Dir(), "app.db"),
	}
	for _, tool := range []string{"migrate", "seed"} {
		if out, err := command(ctx, dir, settings, filepath.Join(dir, "bin", tool)).CombinedOutput(); err != nil {
			return State{}, fmt.Errorf("%s: %w\n%s", tool, err, out)
		}
	}

	log, err := os.OpenFile(filepath.Join(e.Dir(), "app.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return State{}, err
	}
	defer log.Close()
	server := command(context.WithoutCancel(ctx), dir, settings, filepath.Join(dir, "bin", "rest"))
	server.Stdout, server.Stderr = log, log
	server.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // outlives this command
	if err := server.Start(); err != nil {
		return State{}, err
	}
	exited := make(chan error, 1)
	go func() { exited <- server.Wait() }()

	if err := e.waitHealthy(ctx, server.Process.Pid, exited); err != nil {
		_ = server.Process.Kill()
		return State{}, fmt.Errorf("%s did not become healthy: %w", to.Current[:7], err)
	}
	to.PID, to.ReleasedAt = server.Process.Pid, time.Now().UTC().Truncate(time.Second)
	data, err := json.MarshalIndent(to, "", "  ")
	if err != nil {
		return State{}, err
	}
	return to, os.WriteFile(filepath.Join(e.Dir(), "state.json"), append(data, '\n'), 0o644)
}

func (e *Environment) waitHealthy(ctx context.Context, pid int, exited <-chan error) error {
	deadline := time.After(10 * time.Second)
	for {
		if e.livePID(ctx) == pid {
			return nil
		}
		select {
		case err := <-exited:
			return fmt.Errorf("it exited, see %s: %v", filepath.Join(e.Dir(), "app.log"), err)
		case <-deadline:
			return errors.New("timed out")
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// stop signals the process only if it answers with the ID we started, so it
// never touches an unrelated program.
func (e *Environment) stop(ctx context.Context, state State) error {
	if state.PID == 0 || e.livePID(ctx) != state.PID {
		return nil
	}
	if err := syscall.Kill(state.PID, syscall.SIGTERM); err != nil {
		return fmt.Errorf("stop %s: %w", e.Name, err)
	}
	for range 100 {
		if syscall.Kill(state.PID, 0) != nil || e.livePID(ctx) == 0 {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("%s did not stop", e.Name)
}

func (e *Environment) livePID(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, e.URL()+"/-/health", nil)
	if err != nil {
		return 0
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0
	}
	defer response.Body.Close()
	var health struct {
		PID int `json:"pid"`
	}
	_ = json.NewDecoder(response.Body).Decode(&health)
	return health.PID
}

func command(ctx context.Context, dir string, extra []string, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extra...)
	return cmd
}
