package landing

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// timedReceipt is a full receipt with its times, as scripts/preflight-receipt.sh
// mints one.
func timedReceipt(head string) []byte {
	return []byte("commit " + head + "\nminted 2026-11-25T01:00:00Z\nscope full\ntests reuse\nreuse unit 7 of 9\nreuse race 2 of 5\n" +
		"time checked 12m04s\ntime race 8m30s\ntime waited 1m10s\n")
}

// mintBody has the fixture's gate mint body as the receipt for the checkout's
// head.
func (f *fixture) mintBody(body func(head string) []byte) {
	f.gate = func(dir string) error {
		head, err := gitutil.Run(dir, "rev-parse", "HEAD")
		if err != nil {
			return err
		}
		p := filepath.Join(dir, filepath.FromSlash(ReceiptsRelDir), head)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, body(head), 0o644)
	}
}

// reportPath is where the fixture's landing keeps head's report.
func (f *fixture) reportPath(head string) string {
	f.t.Helper()
	root, err := gitutil.RootCommit(f.repo.Root())
	if err != nil || root == "" {
		f.t.Fatalf("root commit: %q, %v", root, err)
	}
	return filepath.Join(ReportsDir(f.home, root), head)
}

// landed lands the fixture with no pull request open and fails the test unless
// the head reached origin.
func (f *fixture) landed() Result {
	f.t.Helper()
	f.forge.prs = "[]"
	res, err := f.land(f.options())
	if err != nil {
		f.t.Fatalf("land: %v", err)
	}
	if f.onOrigin("feat/x") != f.head() {
		f.t.Fatalf("the head did not reach origin: %+v", res)
	}
	return res
}

// noticed is the landing's notice about its report, or "".
func noticed(res Result) string {
	for _, n := range res.Notices {
		if strings.Contains(n, "report was not kept") {
			return n
		}
	}
	return ""
}

// TestLandKeepsTheReceiptItCountedByHead: once the preflight land ran passes,
// the receipt it counted is kept, byte for byte, as the landing's report under
// the account's home, named by the head's full commit id in a folder named by
// the repository's root commit, the folder the account's alone and the file
// read and written by it alone.
func TestLandKeepsTheReceiptItCountedByHead(t *testing.T) {
	f := newFixture(t, "")
	f.mintBody(timedReceipt)
	res := f.landed()
	head := f.head()
	p := f.reportPath(head)
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("no report was kept: %v (notices %q)", err, res.Notices)
	}
	if !bytes.Equal(got, timedReceipt(head)) {
		t.Errorf("the report is %q, want the receipt %q", got, timedReceipt(head))
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != abcdhome.FileMode {
		t.Errorf("the report's mode is %v (%v), want %v", fi.Mode().Perm(), err, abcdhome.FileMode)
	}
	if fi, err := os.Stat(filepath.Dir(p)); err != nil || fi.Mode().Perm() != abcdhome.DirMode {
		t.Errorf("the store's mode is %v (%v), want %v", fi.Mode().Perm(), err, abcdhome.DirMode)
	}
	if n := noticed(res); n != "" {
		t.Errorf("a kept report gave the notice %q", n)
	}
}

// TestLandKeepsAReportWhenTheReceiptStoodBeforeLandRan: a landing whose
// preflight ran before land, which finds only its receipt and skips the gate,
// keeps that receipt as its report just the same.
func TestLandKeepsAReportWhenTheReceiptStoodBeforeLandRan(t *testing.T) {
	f := newFixture(t, "")
	f.mintBody(timedReceipt)
	if err := f.gate(f.repo.Root()); err != nil {
		t.Fatal(err)
	}
	res := f.landed()
	if s := step(t, res, "gate"); s.Status != StatusSkipped {
		t.Fatalf("gate step %+v, want skipped on the receipt that stood", s)
	}
	if got, err := os.ReadFile(f.reportPath(f.head())); err != nil || !bytes.Equal(got, timedReceipt(f.head())) {
		t.Fatalf("the report is %q (%v), want the receipt that stood", got, err)
	}
}

// TestAReportStoreBehindASymlinkIsRefusedAndTheLandingLands: a store reached
// through a symlinked level is never written through, nor is a symlink standing
// at the report's own name; either is a notice, and the landing still lands.
func TestAReportStoreBehindASymlinkIsRefusedAndTheLandingLands(t *testing.T) {
	t.Run("a symlinked store", func(t *testing.T) {
		f := newFixture(t, "")
		f.mintBody(timedReceipt)
		elsewhere := t.TempDir()
		if err := os.MkdirAll(abcdhome.Path(f.home), abcdhome.DirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(elsewhere, abcdhome.Path(f.home, reportsLeaf)); err != nil {
			t.Fatal(err)
		}
		res := f.landed()
		if noticed(res) == "" {
			t.Errorf("a store behind a symlink gave no notice: %q", res.Notices)
		}
		if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
			t.Errorf("the report was written through the symlink: %v", entries)
		}
	})
	t.Run("a symlink at the report's name", func(t *testing.T) {
		f := newFixture(t, "")
		f.mintBody(timedReceipt)
		p := f.reportPath(f.head())
		if err := os.MkdirAll(filepath.Dir(p), abcdhome.DirMode); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "target")
		if err := os.WriteFile(target, []byte("untouched\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p); err != nil {
			t.Fatal(err)
		}
		res := f.landed()
		if noticed(res) == "" {
			t.Errorf("a symlink at the report's name gave no notice: %q", res.Notices)
		}
		if got, _ := os.ReadFile(target); string(got) != "untouched\n" {
			t.Errorf("the symlink's target was written: %q", got)
		}
		if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Errorf("the symlink at the report's name was replaced: %v, %v", fi, err)
		}
	})
}

// TestTheReportStoreKeepsTheNewest: the store keeps the newest reportKeep
// reports, so the oldest goes when a landing adds one, and an entry not named
// as a report is never counted or removed.
func TestTheReportStoreKeepsTheNewest(t *testing.T) {
	f := newFixture(t, "")
	f.mintBody(timedReceipt)
	dir := filepath.Dir(f.reportPath(f.head()))
	if err := os.MkdirAll(dir, abcdhome.DirMode); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	for i := range reportKeep {
		p := filepath.Join(dir, fmt.Sprintf("%040x", i+1))
		if err := os.WriteFile(p, []byte("commit\n"), abcdhome.FileMode); err != nil {
			t.Fatal(err)
		}
		at := old.Add(time.Duration(i) * time.Second)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	stray := filepath.Join(dir, ".tmp-not-a-report")
	if err := os.WriteFile(stray, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(stray, old.Add(-time.Hour), old.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	f.landed()
	if _, err := os.Stat(f.reportPath(f.head())); err != nil {
		t.Fatalf("the new report is not kept: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("%040x", 1))); !os.IsNotExist(err) {
		t.Errorf("the oldest report was not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("%040x", 2))); err != nil {
		t.Errorf("the second oldest report went too: %v", err)
	}
	if _, err := os.Stat(stray); err != nil {
		t.Errorf("an entry not named as a report was removed: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != reportKeep+1 {
		t.Errorf("the store holds %d entries, want the %d newest reports and the stray", len(entries), reportKeep)
	}
}

// TestAnOversizeReceiptIsNotKept: a receipt over reportMax bytes is not
// copied; that is a notice, and the landing lands.
func TestAnOversizeReceiptIsNotKept(t *testing.T) {
	f := newFixture(t, "")
	f.mintBody(func(head string) []byte { return bytes.Repeat([]byte("x"), reportMax+1) })
	res := f.landed()
	if n := noticed(res); !strings.Contains(n, "over the") {
		t.Errorf("an oversize receipt gave the notice %q, want one saying it is over the cap", n)
	}
	if _, err := os.Lstat(f.reportPath(f.head())); !os.IsNotExist(err) {
		t.Errorf("an oversize receipt was kept: %v", err)
	}
}

// TestAFailedGateKeepsNoReport: a preflight that does not pass, or passes and
// mints no receipt, keeps nothing and makes no store.
func TestAFailedGateKeepsNoReport(t *testing.T) {
	for name, gate := range map[string]func(string) error{
		"failing":      func(string) error { return fmt.Errorf("make: *** [preflight] Error 1") },
		"minting none": func(string) error { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, "")
			f.gate = gate
			if _, err := f.land(f.options()); err == nil {
				t.Fatal("the landing went on past a gate that did not pass")
			}
			if _, err := os.Lstat(abcdhome.Path(f.home, reportsLeaf)); !os.IsNotExist(err) {
				t.Errorf("a failed gate made the report store: %v", err)
			}
		})
	}
}

// TestALandingRefusedOverOriginsURLsKeepsNoReport: a preflight that passes and
// mints its receipt, but rewrites origin's URLs as it runs (a push URL, a
// pushInsteadOf), refuses the landing before the push, and a landing refused
// there keeps no report: the gate's checks include origin's URLs as they were
// checked, so the receipt is kept only once they are read again unchanged.
func TestALandingRefusedOverOriginsURLsKeepsNoReport(t *testing.T) {
	for name, rewrite := range map[string]func(f *fixture){
		"a push URL": func(f *fixture) {
			f.repo.Git("remote", "set-url", "--add", "--push", "origin", "https://example.com/someone-else/r")
		},
		"a pushInsteadOf": func(f *fixture) {
			f.repo.Git("config", "url.https://example.com/someone-else/.pushInsteadOf", f.bare)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, "")
			f.gate = func(dir string) error {
				rewrite(f)
				return f.mint(dir)
			}
			_, err := f.land(f.options())
			wantRefusal(t, err, "while the preflight ran")
			if len(f.pushes()) != 0 {
				t.Fatalf("pushed %v", f.pushes())
			}
			if _, err := os.Lstat(abcdhome.Path(f.home, reportsLeaf)); !os.IsNotExist(err) {
				t.Errorf("a landing refused over origin's URLs made the report store: %v", err)
			}
		})
	}
}
