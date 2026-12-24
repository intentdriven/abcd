package matrix

// firstcheck.go runs an experiment's declared check once on the frozen commit
// itself, after the person's yes and before anything is paid
// (dcn-2612231231276096). The run is in a fresh copy made as a try's is, with
// no installed packages, no .git and the short list of variables a check keeps,
// so a check that cannot pass there is found before a model is asked. A pass
// does not show that a try's copy can pass: a try may add what needs a package
// the copy lacks.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
)

// firstCheckTask names the one run of the check where a try names its task.
const firstCheckTask = "first-check"

// FirstCheck is how the repository's own check ran on the frozen commit.
type FirstCheck struct {
	// Commit is the frozen commit, and Command the check run on it.
	Commit  string
	Command []string
	Passed  bool
	// Reason is one line saying how the run ended, and Output the end of what
	// the check printed, screened as a try's is.
	Reason string
	Output string
	// Withheld says the check printed something and Output holds none of it.
	Withheld bool
	// Unexported says the check did not run, as a copy of the frozen commit
	// cannot be exported; Reason says what stops it.
	Unexported bool

	// accepted says the person was shown the failure and said to go on.
	accepted bool
}

// Accept records that the person was shown the failure and said to go on.
func (f *FirstCheck) Accept() { f.accepted = true }

// ErrCheckFailedFirst is an experiment not started because its check has not
// passed on the frozen commit and nobody said to go on past that.
var ErrCheckFailedFirst = errors.New("the repository's own check has not passed on the frozen commit, and nobody said to go on past that; nothing is paid for")

// RunFirstCheck runs the declared check of the experiment declaration plans in
// lab labID on the frozen commit, in a fresh copy that is removed again, and is
// nil where the plan declares none. approve is the digest of the plan the
// person said yes to: the check is the repository's code, and runs only for
// that plan. Its error says nothing was learnt of the check: it did not run to
// an end abcd saw.
func RunFirstCheck(ctx context.Context, repoRoot, home, labID string, declaration []byte, approve string, cores int) (*FirstCheck, error) {
	plan, _, err := planIn(repoRoot, labID, lab.DriverExperiment, declaration, cores)
	if err != nil {
		return nil, err
	}
	check := plan.DeclaredCheck
	if check == nil {
		return nil, nil
	}
	if approve != plan.Digest {
		return nil, fmt.Errorf("the approval %s is not the plan's digest %s: it names another plan, so the check is not run", clip(approve), plan.Digest)
	}
	proc, err := lab.OpenProcedureAs(repoRoot, labID, lab.DriverExperiment)
	if err != nil {
		return nil, err
	}
	rootSHA := proc.Entry().RootSHA
	proc.Close()

	var suffix [2]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return nil, err
	}
	run := "mx-" + time.Now().UTC().Format("060102150405") + "-" + hex.EncodeToString(suffix[:])
	store := cloneStore(home, rootSHA)
	clone, err := makeCloneAt(repoRoot, store, filepath.Join(store, run, firstCheckTask), plan.FrozenCommit, "the check's first run")
	if err != nil {
		return nil, fmt.Errorf("the check could not be run on the frozen commit: %w", err)
	}
	defer func() {
		_ = removeTree(filepath.Join(store, run))
		// The export removed itself; its run's directory is left empty.
		_ = os.Remove(filepath.Join(store, exportsDir, run))
	}()
	rules, err := readExportRules(ctx, repoRoot, plan.FrozenCommit)
	if err != nil {
		return nil, fmt.Errorf("the check could not be run on the frozen commit: %w", err)
	}
	defer rules.close()
	digest, why, err := copyTreeDigest(ctx, clone, rules)
	if err != nil {
		return nil, fmt.Errorf("the check could not be run on the frozen commit: %w", err)
	}
	out := &FirstCheck{Commit: plan.FrozenCommit, Command: slices.Clone(check.Command)}
	if why != "" {
		out.Reason, out.Unexported = "a copy of the frozen commit cannot be exported: "+why, true
		return out, nil
	}
	ran, err := runHiddenTests(ctx, hiddenRunInputs{RepoRoot: repoRoot, Store: store, Run: run, Task: firstCheckTask,
		Clone: clone, Frozen: plan.FrozenCommit, TreeDigest: digest, Command: check.Command, Declared: true,
		Deadline: hiddenRunDeadline, KeepTail: true})
	if err != nil {
		return nil, fmt.Errorf("the check did not run to an end on the frozen commit: %w", err)
	}
	out.Passed, out.Reason, out.Output, out.Withheld = ran.Status == StatusPassed, ran.Reason, ran.Output, ran.Withheld
	return out, nil
}

// firstCheckStands refuses a plan with a declared check whose first run, on the
// same commit and command, neither passed nor was accepted.
func firstCheckStands(p Plan, first []*FirstCheck) error {
	c := p.DeclaredCheck
	if c == nil {
		return nil
	}
	for _, f := range first {
		if f != nil && f.Commit == p.FrozenCommit && slices.Equal(f.Command, c.Command) && (f.Passed || f.accepted) {
			return nil
		}
	}
	return ErrCheckFailedFirst
}
