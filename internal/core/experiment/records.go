package experiment

// records.go is a commit's records, read without its working tree: the intent
// store, the specs and the decisions an intent's blockers end at are written
// to a folder of their own, where their readers take them as a checkout, and
// the issue ledger is held as the drain's own reader takes a commit's.

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// maxRecordListing and maxRecordBytes bound the listing of a commit's records
// and the text read from them: a commit past either is refused, not read in
// part.
const (
	maxRecordListing = 16 << 20
	maxRecordBytes   = 64 << 20
)

// records is one commit's records.
type records struct {
	// root is the folder the intents, specs and decisions are written to.
	root   string
	source string
	issues []capture.LedgerFile
}

// clear removes the folder.
func (r records) clear() { os.RemoveAll(r.root) }

// recordsAt reads the records of commit, a full object name.
func recordsAt(repoRoot, commit string) (_ records, err error) {
	dirs := []string{intent.IntentsRelDir, spec.SpecsRelDir, recordid.ADRsRelDir, recordid.IssuesRelDir}
	out, err := gitutil.RunCappedAsStored(repoRoot, maxRecordListing,
		append([]string{"ls-tree", "-r", "-l", "-z", "--full-tree", commit, "--"}, dirs...)...)
	if err != nil {
		return records{}, fmt.Errorf("listing the records of %s: %w", commit[:12], err)
	}
	r := records{source: "commit " + commit[:12]}
	type wanted struct {
		path  string
		issue int
	}
	var objects []string
	var want []wanted
	budget := 0
	for _, line := range strings.Split(out, "\x00") {
		meta, p, ok := strings.Cut(line, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 4 {
			continue
		}
		w := wanted{path: p, issue: -1}
		regular := f[0] == "100644" || f[0] == "100755"
		size, _ := strconv.Atoi(f[3])
		if rest, issue := strings.CutPrefix(p, recordid.IssuesRelDir+"/"); issue {
			folder, name, ok := strings.Cut(rest, "/")
			if !ok || strings.Contains(name, "/") {
				continue
			}
			l := capture.LedgerFile{Folder: folder, Path: p}
			read := folder == string(capture.StateOpen) && strings.HasPrefix(name, "iss-")
			switch {
			case read && !regular:
				l.Unread, read = "it is not a regular file", false
			case read && size > issueschema.RecordReadLimit:
				l.Unread, read = fmt.Sprintf("it is larger than %d bytes", issueschema.RecordReadLimit), false
			}
			w.issue = len(r.issues)
			r.issues = append(r.issues, l)
			if !read {
				continue
			}
		} else if !regular || path.Ext(p) != ".md" || !fsutil.ValidRelPath(p) {
			continue
		}
		objects, want = append(objects, f[2]), append(want, w)
		budget += size + len(f[2]) + 32
	}
	if budget > maxRecordBytes {
		return records{}, fmt.Errorf("the records of %s come to %d bytes, past the %d MiB read at once", commit[:12], budget, maxRecordBytes>>20)
	}
	got, err := gitutil.CatFileBatch(repoRoot, objects, budget)
	if err != nil {
		return records{}, fmt.Errorf("reading the records of %s: %w", commit[:12], err)
	}
	if r.root, err = os.MkdirTemp("", "abcd-experiment-records-"); err != nil {
		return records{}, err
	}
	defer func() {
		if err != nil {
			r.clear()
		}
	}()
	for i, w := range want {
		if got[i].Missing || got[i].Type != "blob" {
			return records{}, fmt.Errorf("reading the records of %s: %s is not there to read", commit[:12], strconv.Quote(w.path))
		}
		if w.issue >= 0 {
			r.issues[w.issue].Text = got[i].Content
			continue
		}
		to := filepath.Join(r.root, filepath.FromSlash(w.path))
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return records{}, err
		}
		if err := os.WriteFile(to, []byte(got[i].Content), 0o600); err != nil {
			return records{}, err
		}
	}
	return r, nil
}

// read is one record's text, by its path in the repository.
func (r records) read(rel string) (string, error) {
	b, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(rel)))
	return string(b), err
}

// ledger is the commit's issue ledger as a drain plans from one.
func (r records) ledger() *capture.TreeLedger {
	return &capture.TreeLedger{Source: r.source, Files: slices.Clone(r.issues),
		Intents: func() (intent.Corpus, error) { return intent.Load(r.root) }}
}

// files answers the drain's question which issues name a file, which only
// orders them: none is said to, so no row's place depends on the working tree.
func (r records) files([]string) (map[string]bool, error) { return nil, nil }
