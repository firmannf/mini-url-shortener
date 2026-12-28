// Package approval records and checks human approvals.
//
// A code approval covers the exact contents of the protected files at a
// commit. Changing any of them changes the fingerprint, so the approval no
// longer applies. A release approval covers one version tag and the commit it
// pointed to, so moving the tag ends the approval.
package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ListFile names the protected paths. It is always protected itself.
const ListFile = "approvals/protected-paths.txt"

// ErrNotApproved means no matching approval exists.
var ErrNotApproved = errors.New("not approved")

var (
	ticketPattern = regexp.MustCompile(`^CHG-[0-9]{4}$`)
	tagPattern    = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
)

// Record is one approval.
type Record struct {
	Ticket      string    `json:"ticket,omitempty"`
	Fingerprint string    `json:"fingerprint,omitempty"`
	Tag         string    `json:"tag,omitempty"`
	Version     string    `json:"version"`
	Approver    string    `json:"approver"`
	Note        string    `json:"note,omitempty"`
	ApprovedAt  time.Time `json:"approved_at"`
}

// Store reads and writes approvals in the repository at Root.
type Store struct {
	Root string
}

// Resolve turns a branch, tag or short SHA into a full commit SHA.
func (s Store) Resolve(version string) (string, error) {
	out, err := s.git("rev-parse", "--verify", "--quiet", "--end-of-options", version+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("unknown version %q", version)
	}
	return strings.TrimSpace(out), nil
}

// ResolveTag returns the commit behind a version tag such as v1.2.0.
func (s Store) ResolveTag(tag string) (string, error) {
	if !tagPattern.MatchString(tag) {
		return "", fmt.Errorf("%w: production releases need a version tag such as v1.2.0, not %q", ErrNotApproved, tag)
	}
	return s.Resolve("refs/tags/" + tag)
}

// ProtectedPaths returns the paths protected at commit.
func (s Store) ProtectedPaths(commit string) ([]string, error) {
	list, err := s.git("show", commit+":"+ListFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ListFile, err)
	}
	paths := []string{ListFile}
	for line := range strings.Lines(list) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			paths = append(paths, line)
		}
	}
	return paths, nil
}

// Fingerprint identifies the contents of every protected file at commit.
func (s Store) Fingerprint(commit string) (string, error) {
	paths, err := s.ProtectedPaths(commit)
	if err != nil {
		return "", err
	}
	tree, err := s.git(append([]string{"ls-tree", "-r", "--full-tree", commit, "--"}, paths...)...)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(tree))
	return hex.EncodeToString(sum[:])[:16], nil
}

// CheckCode returns the approval for the protected files at commit.
func (s Store) CheckCode(commit string) (Record, error) {
	fingerprint, err := s.Fingerprint(commit)
	if err != nil {
		return Record{}, err
	}
	record, err := s.read("code", fingerprint)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && record.Fingerprint != fingerprint) {
		return Record{}, fmt.Errorf("%w: protected code at %s has no human approval (fingerprint %s). "+
			"A person must review it and run `make approve`", ErrNotApproved, commit[:7], fingerprint)
	}
	return record, err
}

// CheckRelease returns the release approval that ticket gives tag.
func (s Store) CheckRelease(tag, ticket string) (Record, error) {
	commit, err := s.ResolveTag(tag)
	if err != nil {
		return Record{}, err
	}
	if !ticketPattern.MatchString(ticket) {
		return Record{}, fmt.Errorf("%w: production needs an approved change ticket such as CHG-0001. "+
			"A person must run `make approve-release VERSION=%s`", ErrNotApproved, tag)
	}
	record, err := s.read("releases", ticket)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && (record.Ticket != ticket || record.Tag != tag || record.Version != commit)) {
		return Record{}, fmt.Errorf("%w: %s does not approve %s at commit %s. "+
			"A person must run `make approve-release VERSION=%s`", ErrNotApproved, ticket, tag, commit[:7], tag)
	}
	return record, err
}

// ApproveCode stores an approval for the protected files at commit.
func (s Store) ApproveCode(commit, approver, note string) (Record, error) {
	fingerprint, err := s.Fingerprint(commit)
	if err != nil {
		return Record{}, err
	}
	record := Record{Fingerprint: fingerprint, Version: commit, Approver: approver, Note: note, ApprovedAt: now()}
	return record, s.write("code", fingerprint, record)
}

// ApproveRelease stores a release approval for tag under the next free ticket.
func (s Store) ApproveRelease(tag, approver, note string) (Record, error) {
	commit, err := s.ResolveTag(tag)
	if err != nil {
		return Record{}, err
	}
	for number := 1; number <= 9999; number++ {
		ticket := fmt.Sprintf("CHG-%04d", number)
		record := Record{Ticket: ticket, Tag: tag, Version: commit, Approver: approver, Note: note, ApprovedAt: now()}
		err := s.write("releases", ticket, record)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return record, err
	}
	return Record{}, errors.New("no free ticket number")
}

func now() time.Time { return time.Now().UTC().Truncate(time.Second) }

func (s Store) file(kind, name string) string {
	return filepath.Join(s.Root, "approvals", kind, name+".json")
}

func (s Store) read(kind, name string) (Record, error) {
	var record Record
	data, err := os.ReadFile(s.file(kind, name))
	if err != nil {
		return record, err
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return record, fmt.Errorf("read approval %s: %w", name, err)
	}
	return record, nil
}

// write never replaces an existing approval.
func (s Store) write(kind, name string, record Record) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	path := s.file(kind, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(append(data, '\n'))
	return errors.Join(writeErr, file.Close())
}

func (s Store) git(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", s.Root}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return string(out), nil
}
