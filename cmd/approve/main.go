// Command approve is how a person approves protected code and releases.
//
//	approve code                      review and approve the protected code at HEAD
//	approve release -version v1.0.0   authorize a production release
//	approve check -version <commit or tag> [-ticket CHG-0001]
//	approve fingerprint
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/firmannf/mini-url-shortener/internal/approval"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "approve:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: approve code|release|check|fingerprint")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	version := flags.String("version", "HEAD", "commit or tag to approve or check")
	ticket := flags.String("ticket", "", "change ticket, for check")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	store := approval.Store{Root: "."}
	commit, err := store.Resolve(*version)
	if err != nil {
		return err
	}

	switch args[0] {
	case "code":
		return approveCode(store, commit)
	case "release":
		return approveRelease(store, *version, commit)
	case "check":
		return check(store, *version, commit, *ticket)
	case "fingerprint":
		fingerprint, err := store.Fingerprint(commit)
		fmt.Println(fingerprint)
		return err
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func check(store approval.Store, version, commit, ticket string) error {
	record, err := store.CheckCode(commit)
	if err != nil {
		return err
	}
	fmt.Printf("protected code at %s approved by %s\n", commit[:7], record.Approver)
	if ticket == "" {
		return nil
	}
	if record, err = store.CheckRelease(version, ticket); err != nil {
		return err
	}
	fmt.Printf("%s: release of %s approved by %s\n", ticket, version, record.Approver)
	return nil
}

func approveCode(store approval.Store, commit string) error {
	if record, err := store.CheckCode(commit); err == nil {
		fmt.Printf("already approved by %s on %s\n", record.Approver, record.ApprovedAt.Format("2006-01-02"))
		return nil
	}
	paths, err := store.ProtectedPaths(commit)
	if err != nil {
		return err
	}
	if dirty, err := git(append([]string{"status", "--porcelain", "--"}, paths...)...); err != nil {
		return err
	} else if dirty != "" {
		return fmt.Errorf("commit these protected files first, so you approve what will ship:\n%s", dirty)
	}

	base := "main"
	if _, err := git("rev-parse", "--verify", "--quiet", "origin/main"); err == nil {
		base = "origin/main"
	}
	diff, err := git(append([]string{"diff", base + "..." + commit, "--"}, paths...)...)
	if err != nil {
		return err
	}
	fmt.Printf("%s\nProtected changes compared with %s are shown above.\n", diff, base)

	fingerprint, err := store.Fingerprint(commit)
	if err != nil {
		return err
	}
	approver, note, err := confirm("You are approving the redirect and URL safety code.", fingerprint[:6])
	if err != nil {
		return err
	}
	record, err := store.ApproveCode(commit, approver, note)
	if err != nil {
		return err
	}
	fmt.Printf("approved: approvals/code/%s.json. Commit this file with your change.\n", record.Fingerprint)
	return nil
}

func approveRelease(store approval.Store, tag, commit string) error {
	if _, err := store.ResolveTag(tag); err != nil {
		return err
	}
	if _, err := store.CheckCode(commit); err != nil {
		return err
	}
	log, err := git("log", "-5", "--oneline", commit)
	if err != nil {
		return err
	}
	fmt.Printf("%s is commit %s. The commits behind it:\n%s\n", tag, commit[:7], log)
	approver, note, err := confirm("You are authorizing a production release.", tag)
	if err != nil {
		return err
	}
	record, err := store.ApproveRelease(tag, approver, note)
	if err != nil {
		return err
	}
	fmt.Printf("approved: %s covers %s at commit %s only\n", record.Ticket, tag, commit[:7])
	return nil
}

// confirm needs a person at a terminal. It keeps scripts out by accident,
// not on purpose: see the limits in approvals/README.md.
func confirm(message, answer string) (approver, note string, err error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return "", "", err
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		return "", "", errors.New("run this yourself in a terminal")
	}
	input := bufio.NewReader(os.Stdin)
	ask := func(prompt string) (string, error) {
		fmt.Print(prompt)
		line, err := input.ReadString('\n')
		if errors.Is(err, io.EOF) {
			return "", errors.New("cancelled")
		}
		return strings.TrimSpace(line), err
	}

	fmt.Println(message)
	typed, err := ask(fmt.Sprintf("Type %s to approve, or anything else to cancel: ", answer))
	if err != nil {
		return "", "", err
	}
	if typed != answer {
		return "", "", errors.New("cancelled")
	}
	if approver, err = ask("Your name for the record: "); err != nil {
		return "", "", err
	}
	if approver == "" {
		return "", "", errors.New("a name is required")
	}
	note, err = ask("What did you check? ")
	return approver, note, err
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
