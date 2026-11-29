package remask

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
)

const lane = "0123456789abcdef0123456789abcdef01234567"

// useHome points HOME at home, outside any walled stage, and returns it.
func useHome(t *testing.T, home string) string {
	t.Helper()
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv(abcdhome.PersonHomeEnv, "")
	t.Setenv(abcdhome.StageHomeEnv, "")
	return home
}

// declare writes the home-scoped declaration that pulls checkout's
// transcripts into its own local tier, as the person writes it.
func declare(t *testing.T, home, checkout string) {
	t.Helper()
	p := abcdhome.Path(home, "local-transcript-roots")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(checkout+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// declaredCheckout is a git checkout the person has declared, under the
// HOME in force.
func declaredCheckout(t *testing.T, home string) string {
	t.Helper()
	root := gittest.NewRepo(t).Root()
	declare(t, home, root)
	return root
}

// plantAt is one record each covered store holds, relative to the home or to
// the checkout.
type plantAt struct {
	store    string
	checkout bool
	rel      string
}

// records is one record in every store the sweep covers.
var records = []plantAt{
	{store: "transcripts", rel: abcdhome.Rel("transcripts", lane, "records", "20261101T000000.000000000Z-s1.md")},
	{store: "transcripts (earlier location)", rel: abcdhome.Rel("history", lane, "transcripts", "20260901T000000.000000000Z-s0.md")},
	{store: "transcripts (checkout)", checkout: true, rel: ".abcd/.work.local/transcripts/" + lane + "/records/20261101T000000.000000000Z-s2.md"},
	{store: "findings", rel: abcdhome.Rel("findings", lane, "open", "aa.json")},
	{store: "findings", rel: abcdhome.Rel("findings", lane, "private", "bb.json")},
	{store: "findings", rel: abcdhome.Rel("findings", lane, "settled", "cc.json")},
	{store: "ideas", rel: abcdhome.Rel("ideas", lane, "2026-11-01-ideate-x.md")},
	{store: "memory notes", rel: abcdhome.Rel("memory.json")},
}

func (p plantAt) path(home, checkout string) string {
	if p.checkout {
		return filepath.Join(checkout, filepath.FromSlash(p.rel))
	}
	return filepath.Join(home, filepath.FromSlash(p.rel))
}

func write(t *testing.T, p, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// snapshot is every file under dir: its bytes, mode and modification time,
// and every link's target.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		key := strings.TrimPrefix(p, dir)
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, _ := os.Readlink(p)
			out[key] = "link " + target
		case info.Mode().IsRegular():
			b, _ := os.ReadFile(p)
			out[key] = info.Mode().String() + " " + info.ModTime().Format(time.RFC3339Nano) + " " + string(b)
		default:
			out[key] = info.Mode().String()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameSnapshot(t *testing.T, before, after map[string]string) {
	t.Helper()
	for k, v := range before {
		if after[k] != v {
			t.Errorf("%s changed:\n before %q\n after  %q", k, v, after[k])
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			t.Errorf("%s appeared", k)
		}
	}
}

// fileIn finds path in the report of store.
func fileIn(res Result, store, path string) (File, bool) {
	for _, s := range res.Stores {
		if s.Store != store {
			continue
		}
		for _, f := range s.Files {
			if f.Path == path {
				return f, true
			}
		}
	}
	return File{}, false
}

func skippedIn(res Result, store, path string) (Skipped, bool) {
	for _, s := range res.Stores {
		if s.Store != store {
			continue
		}
		for _, k := range s.Skipped {
			if k.Path == path {
				return k, true
			}
		}
	}
	return Skipped{}, false
}

// storeRel is a planted record's path inside its store, as a report names it.
func storeRel(t *testing.T, p plantAt) string {
	t.Helper()
	for _, s := range stores("") {
		if s.Name != p.store || (s.Base == BaseCheckout) != p.checkout {
			continue
		}
		if rel, ok := strings.CutPrefix(p.rel, s.Dir+"/"); ok {
			return rel
		}
	}
	t.Errorf("no store named %q holds %s", p.store, p.rel)
	return p.rel
}

// spellingCase is one spelling of the home a record can carry: the home to
// set, and the text a record holds with it in.
type spellingCase struct {
	name string
	// setup makes the home under base and returns it.
	setup func(t *testing.T, base string) string
	// text is the record's text, written with the home in this spelling.
	text func(home string) string
	// gone is what the masked text must no longer hold.
	gone func(home string) []string
	// masked is what the masked text holds in its place.
	masked string
}

func plainHome(t *testing.T, base string) string {
	return useHome(t, filepath.Join(base, "dev-me"))
}

var spellings = []spellingCase{
	{
		name:   "as written",
		setup:  plainHome,
		text:   func(h string) string { return "cd " + h + "/proj && go test\n" },
		gone:   func(h string) []string { return []string{h} },
		masked: "~/proj",
	},
	{
		name: "unclean, as written",
		setup: func(t *testing.T, base string) string {
			useHome(t, filepath.Join(base, "dev-me"))
			raw := base + "//dev-me/."
			t.Setenv("HOME", raw)
			return raw
		},
		text:   func(h string) string { return "open " + h + "/proj/x.go\n" },
		gone:   func(h string) []string { return []string{h, filepath.Clean(h)} },
		masked: "~/proj",
	},
	{
		name: "unclean, cleaned",
		setup: func(t *testing.T, base string) string {
			useHome(t, filepath.Join(base, "dev-me"))
			raw := base + "//dev-me/."
			t.Setenv("HOME", raw)
			return raw
		},
		text:   func(h string) string { return "open " + filepath.Clean(h) + "/proj/x.go\n" },
		gone:   func(h string) []string { return []string{filepath.Clean(h)} },
		masked: "~/proj",
	},
	{
		name: "symlink-resolved",
		setup: func(t *testing.T, base string) string {
			real := filepath.Join(base, "volume-a")
			if err := os.MkdirAll(real, 0o755); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(base, "dev-me")
			if err := os.Symlink(real, link); err != nil {
				t.Fatal(err)
			}
			return useHome(t, link)
		},
		text: func(h string) string {
			real, _ := filepath.EvalSymlinks(h)
			return "wrote " + real + "/proj/out.txt\n"
		},
		gone: func(h string) []string {
			real, _ := filepath.EvalSymlinks(h)
			return []string{real}
		},
		masked: "~/proj",
	},
	{
		name: "other Unicode normal form",
		setup: func(t *testing.T, base string) string {
			return useHome(t, filepath.Join(base, norm.NFC.String("dév-me")))
		},
		text:   func(h string) string { return "path " + norm.NFD.String(h) + "/proj\n" },
		gone:   func(h string) []string { return []string{norm.NFD.String(h), norm.NFC.String(h)} },
		masked: "~/proj",
	},
	{
		name:  "JSON-escaped",
		setup: plainHome,
		text: func(h string) string {
			return `{"cwd":"` + strings.ReplaceAll(h, "/", `\/`) + `\/proj"}` + "\n"
		},
		gone:   func(h string) []string { return []string{strings.ReplaceAll(h, "/", `\/`)} },
		masked: `"~\/proj"`,
	},
	{
		name:  "account name in a home folder",
		setup: plainHome,
		text: func(h string) string {
			return "elsewhere /Users/" + filepath.Base(h) + "/build and /home/" + filepath.Base(h) + "/src\n"
		},
		gone: func(h string) []string {
			return []string{"/Users/" + filepath.Base(h), "/home/" + filepath.Base(h)}
		},
		masked: "/Users/[redacted-user]/build",
	},
}

// TestResweepMasksEverySpelling holds the sweep to every spelling of the home
// the writers mask, in every store it covers: the practice run names each
// record with the spans it would mask and changes nothing, and --apply masks
// them.
func TestResweepMasksEverySpelling(t *testing.T) {
	for _, sc := range spellings {
		t.Run(sc.name, func(t *testing.T) {
			base := t.TempDir()
			home := sc.setup(t, base)
			checkout := declaredCheckout(t, home)
			text := sc.text(home)
			for _, p := range records {
				write(t, p.path(home, checkout), text, 0o600)
			}
			opts := Options{Home: home, Checkout: checkout}

			before := snapshot(t, base)
			beforeCheckout := snapshot(t, checkout)
			dry, err := Run(opts)
			if err != nil {
				t.Fatalf("practice run: %v", err)
			}
			sameSnapshot(t, before, snapshot(t, base))
			sameSnapshot(t, beforeCheckout, snapshot(t, checkout))
			if dry.Applied {
				t.Error("a practice run says it applied")
			}
			for _, p := range records {
				f, ok := fileIn(dry, p.store, storeRel(t, p))
				if !ok {
					t.Errorf("practice run does not name %s in %s: %+v", p.rel, p.store, dry)
					continue
				}
				if f.Spans < 1 || f.Wrote {
					t.Errorf("practice run on %s: %+v", p.rel, f)
				}
			}
			if dry.Files != len(records) {
				t.Errorf("practice run counts %d files, want %d", dry.Files, len(records))
			}

			opts.Apply = true
			res, err := Run(opts)
			if err != nil {
				t.Fatalf("apply: %v", err)
			}
			if !res.Applied || res.Wrote != len(records) {
				t.Errorf("apply: applied=%v wrote=%d, want %d", res.Applied, res.Wrote, len(records))
			}
			for _, p := range records {
				got := read(t, p.path(home, checkout))
				for _, g := range sc.gone(home) {
					if strings.Contains(got, g) {
						t.Errorf("%s still holds the home after --apply: %q", p.rel, got)
					}
				}
				if !strings.Contains(got, sc.masked) {
					t.Errorf("%s does not hold %q after --apply: %q", p.rel, sc.masked, got)
				}
				if f, ok := fileIn(res, p.store, storeRel(t, p)); !ok || !f.Wrote {
					t.Errorf("apply does not report %s written: %+v", p.rel, f)
				}
			}
		})
	}
}

// TestResweepPracticeRunChangesNoByte holds the default run to reading only,
// whatever the stores hold.
func TestResweepPracticeRunChangesNoByte(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	checkout := declaredCheckout(t, home)
	for _, p := range records {
		write(t, p.path(home, checkout), "at "+home+"/x\n", 0o640)
	}
	write(t, abcdhome.Path(home, "transcripts", lane, "records", "clean.md"), "nothing here\n", 0o600)
	before, beforeCheckout := snapshot(t, base), snapshot(t, checkout)
	for range 2 {
		if _, err := Run(Options{Home: home, Checkout: checkout}); err != nil {
			t.Fatal(err)
		}
	}
	sameSnapshot(t, before, snapshot(t, base))
	sameSnapshot(t, beforeCheckout, snapshot(t, checkout))
}

// TestResweepSecondApplyChangesNothing holds --apply to idempotence: a second
// run finds nothing and rewrites nothing.
func TestResweepSecondApplyChangesNothing(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	checkout := declaredCheckout(t, home)
	for _, p := range records {
		write(t, p.path(home, checkout), "at "+home+"/x and /Users/"+filepath.Base(home)+"/y\n", 0o600)
	}
	first, err := Run(Options{Home: home, Checkout: checkout, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if first.Wrote != len(records) {
		t.Fatalf("first apply wrote %d, want %d", first.Wrote, len(records))
	}
	before, beforeCheckout := snapshot(t, base), snapshot(t, checkout)
	second, err := Run(Options{Home: home, Checkout: checkout, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if second.Files != 0 || second.Wrote != 0 || second.Spans != 0 {
		t.Errorf("second apply: files=%d wrote=%d spans=%d, want all zero", second.Files, second.Wrote, second.Spans)
	}
	sameSnapshot(t, before, snapshot(t, base))
	sameSnapshot(t, beforeCheckout, snapshot(t, checkout))
}

// TestResweepKeepsPermissions holds a rewrite to the file's own mode.
func TestResweepKeepsPermissions(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	modes := map[string]os.FileMode{"a.md": 0o600, "b.md": 0o640, "c.md": 0o444}
	for name, mode := range modes {
		write(t, abcdhome.Path(home, "ideas", lane, name), home+"/x\n", mode)
	}
	if _, err := Run(Options{Home: home, Apply: true}); err != nil {
		t.Fatal(err)
	}
	for name, mode := range modes {
		p := abcdhome.Path(home, "ideas", lane, name)
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("%s: mode %v after the rewrite, want %v", name, info.Mode().Perm(), mode)
		}
		if strings.Contains(read(t, p), home) {
			t.Errorf("%s was not rewritten", name)
		}
	}
}

// TestResweepFollowsNoSymlinkOutOfTheStore holds the sweep inside each store:
// a linked record, a linked directory and a linked store are each reported
// and never followed, and what they point at keeps every byte.
func TestResweepFollowsNoSymlinkOutOfTheStore(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	outside := t.TempDir()
	victim := filepath.Join(outside, "victim.md")
	write(t, victim, "keep "+home+"/x\n", 0o600)
	write(t, filepath.Join(outside, "dir", "victim.md"), "keep "+home+"/x\n", 0o600)
	write(t, filepath.Join(outside, "ideas", lane, "victim.md"), "keep "+home+"/x\n", 0o600)

	records := abcdhome.Path(home, "transcripts", lane, "records")
	if err := os.MkdirAll(records, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(records, "linked.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abcdhome.Path(home, "findings"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "dir"), abcdhome.Path(home, "findings", lane)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "ideas"), abcdhome.Path(home, "ideas")); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, outside)

	for _, apply := range []bool{false, true} {
		res, err := Run(Options{Home: home, Apply: apply})
		if err != nil {
			t.Fatal(err)
		}
		if k, ok := skippedIn(res, "transcripts", lane+"/records/linked.md"); !ok || !strings.Contains(k.Reason, "symlink") {
			t.Errorf("apply=%v: the linked record is not reported as a symlink: %+v", apply, res)
		}
		if k, ok := skippedIn(res, "findings", lane); !ok || !strings.Contains(k.Reason, "symlink") {
			t.Errorf("apply=%v: the linked directory is not reported as a symlink: %+v", apply, res)
		}
		var refused bool
		for _, s := range res.Stores {
			if s.Store == "ideas" && strings.Contains(s.Refused, "symlink") {
				refused = true
			}
		}
		if !refused {
			t.Errorf("apply=%v: the linked store is not refused: %+v", apply, res)
		}
		if res.Wrote != 0 {
			t.Errorf("apply=%v: wrote %d through a link", apply, res.Wrote)
		}
	}
	sameSnapshot(t, before, snapshot(t, outside))
}

// TestResweepSkipsWhatIsNotText holds the sweep to text it can vouch for: a
// record with a NUL byte or bytes that are not UTF-8 is reported and kept.
func TestResweepSkipsWhatIsNotText(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	dir := abcdhome.Path(home, "transcripts", lane, "records")
	write(t, filepath.Join(dir, "nul.md"), "head\x00"+home+"/x\n", 0o600)
	write(t, filepath.Join(dir, "latin1.md"), "caf\xe9 "+home+"/x\n", 0o600)
	before := snapshot(t, base)
	for _, apply := range []bool{false, true} {
		res, err := Run(Options{Home: home, Apply: apply})
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"nul.md", "latin1.md"} {
			k, ok := skippedIn(res, "transcripts", lane+"/records/"+name)
			if !ok || !strings.Contains(k.Reason, "not text") {
				t.Errorf("apply=%v: %s is not reported as not text: %+v", apply, name, res)
			}
			if _, ok := fileIn(res, "transcripts", lane+"/records/"+name); ok {
				t.Errorf("apply=%v: %s is listed for a rewrite", apply, name)
			}
		}
	}
	sameSnapshot(t, before, snapshot(t, base))
}

// TestResweepLeavesWhatIsNotARecord holds the sweep to the records whose
// writers mask the home: the raw staging beside the transcript records, the
// notes archive (whose manifest holds each file's digest) and the launch
// ledger (whose writer keeps the repository's path whole) are not its to
// rewrite.
func TestResweepLeavesWhatIsNotARecord(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	write(t, abcdhome.Path(home, "transcripts", lane, "staging", "x.raw"), home+"/x\n", 0o600)
	write(t, abcdhome.Path(home, "notes", lane, "entry", "NEXT.md"), home+"/x\n", 0o600)
	write(t, abcdhome.Path(home, "agents", "lch-261101000000000000-00000000.json"), `{"repo":"`+home+`/proj"}`+"\n", 0o600)
	before := snapshot(t, base)
	res, err := Run(Options{Home: home, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Files != 0 {
		t.Errorf("listed %d files outside the records: %+v", res.Files, res)
	}
	sameSnapshot(t, before, snapshot(t, base))
}

// TestResweepReportNeverNamesTheHome holds the report to tilde and
// store-relative names, in every spelling of the home.
func TestResweepReportNeverNamesTheHome(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	checkout := declaredCheckout(t, home)
	for _, p := range records {
		write(t, p.path(home, checkout), "at "+home+"/x\n", 0o600)
	}
	write(t, abcdhome.Path(home, "transcripts", lane, "records", "bin.md"), "\x00"+home, 0o600)
	if err := os.Symlink(home, abcdhome.Path(home, "transcripts", lane, "records", "home.md")); err != nil {
		t.Fatal(err)
	}
	for _, apply := range []bool{false, true} {
		res, err := Run(Options{Home: home, Checkout: checkout, Apply: apply})
		if err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		for _, sp := range append(fsutil.HomeSpellings(home), checkout) {
			if strings.Contains(string(out), sp) {
				t.Errorf("apply=%v: the report names %q: %s", apply, sp, out)
			}
		}
		if len(res.Stores) == 0 {
			t.Fatalf("apply=%v: no stores reported", apply)
		}
		for _, s := range res.Stores {
			if !strings.HasPrefix(s.Where, "~/") && !strings.HasPrefix(s.Where, ".abcd/") {
				t.Errorf("store %s is named %q, not in tilde or checkout form", s.Store, s.Where)
			}
		}
	}
}

// checkoutRecord is a transcript record's path in checkout's local tier.
func checkoutRecord(checkout, name string) string {
	return filepath.Join(checkout, ".abcd", ".work.local", "transcripts", lane, "records", name)
}

// TestResweepLeavesAnUndeclaredCheckout holds the checkout's local tier to
// the writer's own rule: only a checkout the person declared in
// ~/.abcd.noindex/local-transcript-roots keeps transcripts there, so in any
// other checkout a file at that path is not a record abcd wrote, and --apply
// leaves it byte for byte.
func TestResweepLeavesAnUndeclaredCheckout(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	repo := gittest.NewRepo(t)
	checkout := repo.Root()
	rec := checkoutRecord(checkout, "20261101T000000.000000000Z-s2.md")
	write(t, rec, "cd "+home+"/proj\n", 0o600)
	before := snapshot(t, checkout)
	for _, apply := range []bool{false, true} {
		res, err := Run(Options{Home: home, Checkout: checkout, Apply: apply})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range res.Stores {
			if s.Store != "transcripts (checkout)" {
				continue
			}
			if len(s.Files) != 0 || s.Read != 0 {
				t.Errorf("apply=%v: an undeclared checkout's tier was swept: %+v", apply, s)
			}
			if !strings.Contains(s.Refused, "local-transcript-roots") {
				t.Errorf("apply=%v: the report does not say the checkout is undeclared: %+v", apply, s)
			}
		}
	}
	sameSnapshot(t, before, snapshot(t, checkout))
}

// TestResweepLeavesATrackedRecord holds the sweep off every file git tracks,
// even in a declared checkout: a committed file is git's, not the store's.
// An untracked record beside it is still masked.
func TestResweepLeavesATrackedRecord(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	repo := gittest.NewRepo(t)
	checkout := repo.Root()
	declare(t, home, checkout)
	tracked := checkoutRecord(checkout, "20261101T000000.000000000Z-tracked.md")
	write(t, tracked, "cd "+home+"/proj\n", 0o644)
	repo.Git("add", "-f", "--", ".abcd")
	repo.Git("commit", "-m", "fixture")
	untracked := checkoutRecord(checkout, "20261102T000000.000000000Z-untracked.md")
	write(t, untracked, "cd "+home+"/proj\n", 0o600)
	want := read(t, tracked)

	for _, apply := range []bool{false, true} {
		res, err := Run(Options{Home: home, Checkout: checkout, Apply: apply})
		if err != nil {
			t.Fatal(err)
		}
		rel := lane + "/records/20261101T000000.000000000Z-tracked.md"
		if k, ok := skippedIn(res, "transcripts (checkout)", rel); !ok || !strings.Contains(k.Reason, "tracked") {
			t.Errorf("apply=%v: the tracked record is not reported as tracked: %+v", apply, res)
		}
		if _, ok := fileIn(res, "transcripts (checkout)", rel); ok {
			t.Errorf("apply=%v: the tracked record is listed for a rewrite", apply)
		}
		if got := read(t, tracked); got != want {
			t.Fatalf("apply=%v: the tracked record changed: %q", apply, got)
		}
	}
	if got := read(t, untracked); strings.Contains(got, home) {
		t.Errorf("the untracked record beside it was not masked: %q", got)
	}
}

// TestResweepKeepsAFileChangedBeforeItsRewrite holds --apply off a file a
// writer replaced after the sweep read it: the rewrite is skipped and says
// so, and the writer's bytes stay.
func TestResweepKeepsAFileChangedBeforeItsRewrite(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	checkout := declaredCheckout(t, home)
	for _, p := range records {
		write(t, p.path(home, checkout), "at "+home+"/x\n", 0o600)
	}
	const written = "a writer's newer record\n"
	byRel := map[string]plantAt{}
	for _, p := range records {
		byRel[p.store+"\x00"+storeRel(t, p)] = p
	}
	prev := beforeReread
	beforeReread = func(store, rel string) {
		p, ok := byRel[store+"\x00"+rel]
		if !ok {
			t.Errorf("rewrite of an unplanted %s in %s", rel, store)
			return
		}
		if err := os.WriteFile(p.path(home, checkout), []byte(written), 0o600); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { beforeReread = prev })

	res, err := Run(Options{Home: home, Checkout: checkout, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote != 0 {
		t.Errorf("wrote %d files a writer had replaced", res.Wrote)
	}
	for _, p := range records {
		if got := read(t, p.path(home, checkout)); got != written {
			t.Errorf("%s: the writer's bytes were replaced: %q", p.rel, got)
		}
		k, ok := skippedIn(res, p.store, storeRel(t, p))
		if !ok || !strings.Contains(k.Reason, "changed") {
			t.Errorf("%s: not reported as changed: %+v", p.rel, k)
		}
	}
}

// TestResweepHoldsEachWritersLock holds each rewrite under the lock its
// store's writer takes: while the rewrite runs, that lock cannot be had.
func TestResweepHoldsEachWritersLock(t *testing.T) {
	base := t.TempDir()
	home := plainHome(t, base)
	checkout := declaredCheckout(t, home)
	for _, p := range records {
		write(t, p.path(home, checkout), "at "+home+"/x\n", 0o600)
	}
	tryLock := map[string]func(rel string) error{
		"transcripts": func(rel string) error {
			return fsutil.WithFileLock(filepath.Join(abcdhome.Path(home, "transcripts"), filepath.Dir(filepath.FromSlash(rel)), ".lock"), 0, func() error { return nil })
		},
		"transcripts (checkout)": func(rel string) error {
			return fsutil.WithFileLock(filepath.Join(checkout, ".abcd", ".work.local", "transcripts", filepath.Dir(filepath.FromSlash(rel)), ".lock"), 0, func() error { return nil })
		},
		"findings": func(rel string) error {
			return fsutil.WithFileLock(abcdhome.Path(home, "findings", strings.Split(rel, "/")[0], ".lock"), 0, func() error { return nil })
		},
		"memory notes": func(string) error {
			return fsutil.WithDirLock(abcdhome.Path(home), 0, func() error { return nil })
		},
	}
	held := map[string]bool{}
	prev := beforeReread
	beforeReread = func(store, rel string) {
		try, ok := tryLock[store]
		if !ok {
			return
		}
		if err := try(rel); errors.Is(err, fsutil.ErrLockContention) {
			held[store] = true
		} else {
			t.Errorf("%s: the writer's lock was free during the rewrite of %s (%v)", store, rel, err)
		}
	}
	t.Cleanup(func() { beforeReread = prev })
	if _, err := Run(Options{Home: home, Checkout: checkout, Apply: true}); err != nil {
		t.Fatal(err)
	}
	for store := range tryLock {
		if !held[store] {
			t.Errorf("%s: no rewrite ran under its writer's lock", store)
		}
	}
}
