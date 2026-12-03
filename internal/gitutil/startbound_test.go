package gitutil_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// stalledAnswer is call's answer while every bounded start stalls under a
// 100ms start bound (procgroup.StallStartsForTest), failing the test when it
// has not answered within 5s: a call whose git start is not bounded waits on
// a stalled start, and one that starts git some other way answers as git did.
func stalledAnswer(t *testing.T, call func() error) error {
	t.Helper()
	release := procgroup.StallStartsForTest(100 * time.Millisecond)
	t.Cleanup(release)
	answer := make(chan error, 1)
	go func() { answer <- call() }()
	select {
	case err := <-answer:
		release()
		return err
	case <-time.After(5 * time.Second):
		release()
		t.Fatal("the call had not returned 5s after its git start stalled")
		return nil
	}
}

// TestCatFileBatchAbandonsAStalledStart: the drain's ledger read starts its
// cat-file batch through the bounded start, so a start that never returns is
// abandoned at its bound and answered as procgroup.ErrStartStalled rather than
// holding the drain (iss-2612022354309162).
func TestCatFileBatchAbandonsAStalledStart(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	a := strings.TrimSpace(repo.Git("hash-object", "-w", "--", "a.txt"))
	err := stalledAnswer(t, func() error {
		_, err := gitutil.CatFileBatch(repo.Root(), []string{a}, 1<<10)
		return err
	})
	if !errors.Is(err, procgroup.ErrStartStalled) {
		t.Errorf("CatFileBatch = %v; want procgroup.ErrStartStalled", err)
	}
}

// TestRunAbandonsAStalledStart: Run, which the drain's plan reaches through
// the release-tag listing, starts git through the bounded start, so a start
// that never returns is abandoned at its bound and answered as
// procgroup.ErrStartStalled rather than waited on.
func TestRunAbandonsAStalledStart(t *testing.T) {
	repo := gittest.NewRepo(t)
	err := stalledAnswer(t, func() error {
		_, err := gitutil.Run(repo.Root(), "tag", "--list", "v*")
		return err
	})
	if !errors.Is(err, procgroup.ErrStartStalled) {
		t.Errorf("Run = %v; want procgroup.ErrStartStalled", err)
	}
}
