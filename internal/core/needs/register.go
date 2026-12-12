package needs

// register.go holds what a person's acts write (itd-2611041815429986, step 2
// of spc-2611042207343783): the tool list's new entry, and the home file that
// records, for this computer, where each registered program lives with its
// fingerprint, and each tool waived for one repository. The acts are the
// person's: the front door refuses a caller off a terminal, and the shell
// guard refuses them to an agent. Nothing here decides who is typing, and
// nothing here runs a program, downloads or looks online.
//
// The home file is read under the ownership test rules.json is read under
// (rules.ReadUserLayerFile): a regular file this account owns that no one else
// can write, within its cap, behind no symlinked folder. Any other file fails
// loudly, and no file in a repository can supply a location (adr-2611041815445203,
// rule 3).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// HomeRel is the home file's place below the person's home directory, apart
// from the installed-tools record internal/core/tools keeps.
var HomeRel = abcdhome.Rel("needs.json")

// HomeSchemaVersion is the one version of the home file this build reads.
const HomeSchemaVersion = 1

// maxHomeBytes bounds the home file, as the rules layers are bounded.
const maxHomeBytes = 256 << 10

// homeWhat and homeHolds name the home file in a refusal of it.
const (
	homeWhat  = "the tool registrations"
	homeHolds = "registrations"
)

var (
	// ErrChanged is Register's refusal of a file that is no longer what the
	// person was shown.
	ErrChanged = errors.New("changed since it was shown")
	// ErrListed is AddTool's refusal of a tool the list already holds.
	ErrListed = errors.New("already listed")
)

// Program is one registered program: its name, the path the person named, the
// file that path resolved to, and that file's SHA-256 when it was registered.
type Program struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Target string `json:"target"`
	SHA256 string `json:"sha256"`
}

// Registration is a tool registered on this computer: each program it records
// (go and gofmt for Go, the one file for any other tool) and when.
type Registration struct {
	Tool         string    `json:"tool"`
	Programs     []Program `json:"programs"`
	RegisteredAt time.Time `json:"registered_at"`
}

// Waiver is a tool the person waived for one repository on this computer,
// named by the repository's first commit.
type Waiver struct {
	Tool       string    `json:"tool"`
	Repository string    `json:"repository"`
	WaivedAt   time.Time `json:"waived_at"`
}

// Home is the home file: this computer's registrations and waivers.
type Home struct {
	SchemaVersion int            `json:"schema_version"`
	Registrations []Registration `json:"registrations"`
	Waivers       []Waiver       `json:"waivers"`
}

// Registered is tool's registration on this computer, whichever repository
// lists it: a copy registered once serves every repository.
func (h Home) Registered(tool string) (Registration, bool) {
	for _, r := range h.Registrations {
		if r.Tool == tool {
			return r, true
		}
	}
	return Registration{}, false
}

// Waived reports whether the person waived tool for the repository whose
// first commit is repository.
func (h Home) Waived(tool, repository string) bool {
	return repository != "" && slices.ContainsFunc(h.Waivers, func(w Waiver) bool {
		return w.Tool == tool && w.Repository == repository
	})
}

// programsOf is each program a registration of tool records, with the path it
// is judged at, given the path p the person named: Go's gofmt is the one
// beside the go they named, and any other tool is its one file.
func programsOf(tool, p string) [][2]string {
	if tool == "go" {
		return [][2]string{{"go", p}, {"gofmt", filepath.Join(filepath.Dir(filepath.Clean(p)), "gofmt")}}
	}
	return [][2]string{{tool, p}}
}

// sha256Re is a SHA-256 in lowercase hex.
var sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ReadHome reads this computer's home file under home, the person's home
// directory. An absent file is nothing registered and nothing waived; a file
// that fails the ownership test or the grammar is an error, never a partial
// read.
func ReadHome(home string) (Home, error) {
	if home == "" || !filepath.IsAbs(home) {
		return Home{SchemaVersion: HomeSchemaVersion}, nil
	}
	data, ok, err := rules.ReadUserLayerFile(home, HomeRel, homeWhat, homeHolds, maxHomeBytes)
	if err != nil {
		return Home{}, err
	}
	if !ok {
		return Home{SchemaVersion: HomeSchemaVersion}, nil
	}
	return parseHome(data)
}

// parseHome reads the home file's bytes strictly: no repeated key, no field
// the grammar does not name, and every registration and waiver one a person's
// act could have written.
func parseHome(data []byte) (Home, error) {
	shown := "~/" + HomeRel
	var h Home
	if err := jsonstrict.Decode(data, &h); err != nil {
		return Home{}, fmt.Errorf("%s: %s is not one JSON document of the registrations' shape", homeWhat, shown)
	}
	if h.SchemaVersion != HomeSchemaVersion {
		return Home{}, fmt.Errorf("%s: %s declares schema_version %d; this build reads %d", homeWhat, shown, h.SchemaVersion, HomeSchemaVersion)
	}
	if err := h.check(); err != nil {
		return Home{}, fmt.Errorf("%s: %s: %w", homeWhat, shown, err)
	}
	return h, nil
}

// check holds a home file to what the person's acts write.
func (h Home) check() error {
	seen := map[string]bool{}
	for i, r := range h.Registrations {
		if err := CheckName(r.Tool); err != nil {
			return fmt.Errorf("registrations[%d]: %w", i, err)
		}
		if seen[r.Tool] {
			return fmt.Errorf("registrations[%d]: %s is registered twice", i, r.Tool)
		}
		seen[r.Tool] = true
		want := programsOf(r.Tool, "/")
		if len(r.Programs) != len(want) || r.RegisteredAt.IsZero() {
			return fmt.Errorf("registrations[%d] (%s): a registration records %d program(s) and when", i, r.Tool, len(want))
		}
		for j, p := range r.Programs {
			if p.Name != want[j][0] || !filepath.IsAbs(p.Path) || filepath.Clean(p.Path) != p.Path ||
				filepath.Base(p.Path) != p.Name || !filepath.IsAbs(p.Target) || !sha256Re.MatchString(p.SHA256) {
				return fmt.Errorf("registrations[%d] (%s): programs[%d] is not a program a registration records", i, r.Tool, j)
			}
		}
	}
	waived := map[[2]string]bool{}
	for i, w := range h.Waivers {
		if err := CheckName(w.Tool); err != nil {
			return fmt.Errorf("waivers[%d]: %w", i, err)
		}
		if !gitutil.IsFullSHA(w.Repository) || w.WaivedAt.IsZero() {
			return fmt.Errorf("waivers[%d] (%s): a waiver names a repository by its first commit, and when", i, w.Tool)
		}
		if waived[[2]string{w.Tool, w.Repository}] {
			return fmt.Errorf("waivers[%d] (%s): waived twice for one repository", i, w.Tool)
		}
		waived[[2]string{w.Tool, w.Repository}] = true
	}
	return nil
}

// updateHome reads the home file through the folder it then writes in, hands
// it to change, and writes what change leaves, or nothing when change refuses.
func updateHome(home string, change func(*Home) error) error {
	if home == "" || !filepath.IsAbs(home) {
		return errors.New("this account's home cannot be found, so nothing can be recorded in it")
	}
	if stop := abcdhome.Check(home); stop != nil {
		return errors.New(stop.Line)
	}
	dir, err := fsutil.EnsureHomeDeclarationScope(home, path.Dir(HomeRel), abcdhome.DirMode)
	if err != nil {
		return fmt.Errorf("%s: ~/%s cannot be opened: %w", homeWhat, path.Dir(HomeRel), err)
	}
	defer dir.Close()
	h := Home{SchemaVersion: HomeSchemaVersion}
	data, ok, err := rules.ReadUserLayerFileIn(dir, home, HomeRel, homeWhat, homeHolds, maxHomeBytes)
	if err != nil {
		return err
	}
	if ok {
		if h, err = parseHome(data); err != nil {
			return err
		}
	}
	if err := change(&h); err != nil {
		return err
	}
	slices.SortFunc(h.Registrations, func(a, b Registration) int { return strings.Compare(a.Tool, b.Tool) })
	slices.SortFunc(h.Waivers, func(a, b Waiver) int {
		return strings.Compare(a.Tool+"\x00"+a.Repository, b.Tool+"\x00"+b.Repository)
	})
	if h.Registrations == nil {
		h.Registrations = []Registration{}
	}
	if h.Waivers == nil {
		h.Waivers = []Waiver{}
	}
	if err := h.check(); err != nil {
		return err
	}
	out, err := marshalIndent(h)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomicInRoot(dir, path.Base(HomeRel), out, abcdhome.FileMode)
}

// Fact is what a person is shown before a program is registered, every part
// read from the file system and none from a list, an issue or an agent: the
// program, each step its links pass through after the path, the file's owner,
// and when its contents and its metadata last changed.
type Fact struct {
	Program
	Links    []string
	Owner    string
	Modified time.Time
	Changed  time.Time
}

// Lines is the fact as the confirmation shows it, one line each, every path
// made safe for a terminal.
func (f Fact) Lines() []string {
	out := []string{f.Name + ": " + termsafe.Sanitize(f.Path)}
	for _, l := range f.Links {
		out = append(out, "  which points at "+termsafe.Sanitize(l))
	}
	const stamp = "2006-01-02 15:04:05 MST"
	return append(out,
		"  owner: "+termsafe.Sanitize(f.Owner),
		"  contents last changed: "+f.Modified.UTC().Format(stamp),
		"  metadata last changed: "+f.Changed.UTC().Format(stamp),
		"  SHA-256: "+f.SHA256)
}

// Examine judges each program a registration of tool at p would record and
// reads its facts, the fingerprint among them. It refuses a name outside the
// grammar and a copy the judge refuses (a *Refusal), and runs nothing.
func Examine(rule Rule, tool, p string) ([]Fact, error) {
	if err := CheckName(tool); err != nil {
		return nil, err
	}
	var facts []Fact
	for _, prog := range programsOf(tool, p) {
		v, err := rule.Judge(prog[0], prog[1])
		if err == nil {
			var f Fact
			if f, err = readFact(prog[0], v); err == nil {
				facts = append(facts, f)
				continue
			}
		}
		// A refusal of a program judged beside the one typed (Go's gofmt)
		// says which, since its path is not one the person typed.
		var r *Refusal
		if prog[0] != tool && errors.As(err, &r) {
			r.Beside = prog[0]
		}
		return nil, err
	}
	return facts, nil
}

// readFact reads the facts of the file v admitted, from one open descriptor,
// so the fingerprint and the times are of the same file.
func readFact(name string, v Verdict) (Fact, error) {
	file, err := os.Open(v.Target)
	if err != nil {
		return Fact{}, &Refusal{Kind: Unexaminable, Path: v.Target}
	}
	defer file.Close()
	fi, err := file.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return Fact{}, &Refusal{Kind: NotRegular, Path: v.Target}
	}
	if now, err := os.Stat(v.Target); err != nil || !os.SameFile(fi, now) {
		return Fact{}, &Refusal{Kind: Unexaminable, Path: v.Target}
	}
	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return Fact{}, &Refusal{Kind: Unexaminable, Path: v.Target}
	}
	f := Fact{
		Program:  Program{Name: name, Path: v.Path, Target: v.Target, SHA256: hex.EncodeToString(h.Sum(nil))},
		Links:    v.Links,
		Modified: fi.ModTime(),
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		f.Changed = time.Unix(0, ctimeOf(st))
	}
	f.Owner = ownerName(v.Target, fi)
	return f, nil
}

// ownerName is the file's owner as this computer names the account, with its
// number, or the number alone where no name is found.
func ownerName(p string, fi os.FileInfo) string {
	uid, err := ownerOf(p, fi)
	if err != nil {
		return "unknown"
	}
	id := strconv.FormatUint(uint64(uid), 10)
	if u, err := user.LookupId(id); err == nil && u.Username != "" {
		return u.Username + " (uid " + id + ")"
	}
	return "uid " + id
}

// Register records tool on this computer as the programs the person was shown
// and confirmed, after judging them once more: a file that is no longer what
// was shown is refused with ErrChanged, and nothing is written.
func Register(home string, rule Rule, tool string, shown []Fact, now time.Time) error {
	if len(shown) == 0 {
		return errors.New("nothing was shown, so nothing is registered")
	}
	facts, err := Examine(rule, tool, shown[0].Path)
	if err != nil {
		return err
	}
	if len(facts) != len(shown) {
		return fmt.Errorf("%s: %w", tool, ErrChanged)
	}
	reg := Registration{Tool: tool, RegisteredAt: now.UTC()}
	for i, f := range facts {
		if f.Program != shown[i].Program {
			return fmt.Errorf("%s: %w", f.Name, ErrChanged)
		}
		reg.Programs = append(reg.Programs, f.Program)
	}
	return updateHome(home, func(h *Home) error {
		h.Registrations = slices.DeleteFunc(h.Registrations, func(r Registration) bool { return r.Tool == tool })
		h.Registrations = append(h.Registrations, reg)
		return nil
	})
}

// Waive records that the person waived tool for the repository whose first
// commit is repository, on this computer. A waiver already recorded stands.
func Waive(home, tool, repository string, now time.Time) error {
	if err := CheckName(tool); err != nil {
		return err
	}
	if !gitutil.IsFullSHA(repository) {
		return errors.New("a waiver names a repository by its first commit, and this one has none to name")
	}
	return updateHome(home, func(h *Home) error {
		if !h.Waived(tool, repository) {
			h.Waivers = append(h.Waivers, Waiver{Tool: tool, Repository: repository, WaivedAt: now.UTC()})
		}
		return nil
	})
}

// ErrManyRootCommits is RepositoryKey's answer for a history that holds more
// than one root commit, as one that merged an unrelated history does: no one
// of them names the repository alone.
var ErrManyRootCommits = errors.New("the history holds more than one first commit")

// ErrNoRootCommit is RepositoryKey's answer when the root commit cannot be
// read: the repository has no commit yet, or git did not answer.
var ErrNoRootCommit = errors.New("the first commit cannot be read")

// RepositoryKey is the name a waiver records a repository under and is read
// against: its one root commit as its stored commits record it
// (gitutil.RootCommitAsStored), which no refs/replace entry, graft line or
// commit-graph can move. A shallow checkout, whose first commit is not known
// (gitutil.ErrShallowCheckout), a history with more than one root commit
// (ErrManyRootCommits) and one whose root cannot be read (ErrNoRootCommit)
// have none.
func RepositoryKey(repo string) (string, error) {
	if err := gitutil.RequireFullHistory(repo); err != nil {
		if errors.Is(err, gitutil.ErrShallowCheckout) {
			return "", err
		}
		return "", fmt.Errorf("%w: %w", ErrNoRootCommit, err)
	}
	roots, err := gitutil.RunCappedAsStored(repo, 4096, "rev-list", "-n", "2", "--max-parents=0", "HEAD", "--")
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoRootCommit, err)
	}
	if len(strings.Fields(roots)) > 1 {
		return "", ErrManyRootCommits
	}
	first, err := gitutil.RootCommitAsStored(repo)
	if err != nil || !gitutil.IsFullSHA(first) {
		return "", ErrNoRootCommit
	}
	return first, nil
}

// ReadListFile reads the tool list in the working tree at repo through the
// guarded read the repository's own rules.json gets; ok is false when there is
// none. A list outside the grammar is refused in abcd's own words.
func ReadListFile(repo string) (l List, ok bool, err error) {
	data, ok, err := rules.ReadRepoLayerFile(repo, ListPath, "the tool list", MaxListBytes)
	if err != nil || !ok {
		return List{}, false, err
	}
	l, err = parseList(data)
	return l, err == nil, err
}

// AddTool adds t to the tool list in the working tree at repo, creating the
// list when there is none. A tool the list holds is refused with ErrListed,
// and an entry outside the grammar as the list's own reading refuses it;
// either way the list is left as it was.
func AddTool(repo string, t Tool) error {
	l, ok, err := ReadListFile(repo)
	if err != nil {
		return err
	}
	if !ok {
		l = List{SchemaVersion: SchemaVersion}
	}
	if slices.ContainsFunc(l.Tools, func(x Tool) bool { return x.Name == t.Name }) {
		return fmt.Errorf("%s is %w in %s", t.Name, ErrListed, ListPath)
	}
	for _, err := range []error{CheckName(t.Name), CheckReason(t.Reason), CheckVersionFile(t.Name, t.VersionFile)} {
		if err != nil {
			return err
		}
	}
	l.Tools = append(l.Tools, t)
	out, err := marshalIndent(l)
	if err != nil {
		return err
	}
	if _, err := parseList(out); err != nil {
		return err
	}
	dir := filepath.Join(repo, filepath.Dir(filepath.FromSlash(ListPath)))
	if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return fmt.Errorf("%s is not a folder, so the tool list cannot be written", filepath.Dir(ListPath))
	}
	return fsutil.WriteFileAtomic(filepath.Join(repo, filepath.FromSlash(ListPath)), out, 0o644)
}

// marshalIndent is v as the files abcd writes are: two-space indent and a
// final newline.
func marshalIndent(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Trees are the trees a registered copy may lie in none of, as the judge's
// guards (Rule.Guards): repo, the working tree the act runs from, "" for
// none; its main checkout and every linked worktree, read from the files git
// keeps for them without running git; and the worktree store under home. No
// tree above them is searched (dcn-2611202018390575).
func Trees(repo, home string) []string {
	var out []string
	add := func(p string) {
		if p != "" && filepath.IsAbs(p) && !slices.Contains(out, filepath.Clean(p)) {
			out = append(out, filepath.Clean(p))
		}
	}
	if repo != "" {
		add(repo)
		if common := commonDir(repo); common != "" {
			if filepath.Base(common) == ".git" {
				add(filepath.Dir(common))
			}
			entries, _ := os.ReadDir(filepath.Join(common, "worktrees"))
			for _, e := range entries {
				if gitdir := readSmall(filepath.Join(common, "worktrees", e.Name(), "gitdir")); filepath.IsAbs(gitdir) {
					add(filepath.Dir(gitdir))
				}
			}
		}
	}
	if home != "" {
		add(abcdhome.Path(home, "worktrees"))
	}
	return out
}

// commonDir is the git directory repo's worktrees share, read from repo's .git
// entry: the folder itself, or the file a linked worktree keeps naming its
// own folder, whose commondir names the shared one; "" when neither reads.
func commonDir(repo string) string {
	dotgit := filepath.Join(repo, ".git")
	fi, err := os.Lstat(dotgit)
	switch {
	case err != nil:
		return ""
	case fi.IsDir():
		return dotgit
	case !fi.Mode().IsRegular():
		return ""
	}
	admin, ok := strings.CutPrefix(readSmall(dotgit), "gitdir: ")
	if !ok || admin == "" {
		return ""
	}
	if !filepath.IsAbs(admin) {
		admin = filepath.Join(repo, admin)
	}
	common := readSmall(filepath.Join(admin, "commondir"))
	if common == "" {
		return ""
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(admin, common)
	}
	return filepath.Clean(common)
}

// readSmall is the first line of a small file git keeps, trimmed; "" for one
// that is absent, not a regular file or longer than a path.
func readSmall(p string) string {
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 4096 {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(line)
}

// kindWords is each refusal in words that name no path.
var kindWords = map[Kind]string{
	Relative:     "is a relative path; a copy is named by its absolute path",
	Unresolved:   "does not resolve to a file",
	Unreachable:  "leads through a directory this account cannot enter",
	Unexaminable: "could not be examined",
	Writable:     "is one group or other can write, so whoever can write it chooses what runs",
	Inside:       "lies inside a repository or checkout, and a program there is repository content",
	WrongName:    "is not named for the tool: the path's last part is the tool's name",
	ForeignOwner: "is owned by an account other than this one or root, which chooses what runs; a copy under a folder another account owns can only be waived",
	NotRegular:   "is not a regular file",
}

// Said is the refusal in words a front door may print: it names the refused
// path only when it is the path the person typed, or a folder above it, and
// otherwise says what it is on the way without naming it, since a link's
// target or a folder it passes through may be a path a repository chose.
func (r *Refusal) Said(typed string) string {
	what := "a link on its way, a folder above one, or the file it leads to"
	if typed != "" && filepath.IsAbs(typed) && filepath.IsAbs(r.Path) {
		if t := filepath.Clean(typed); r.Path == t || fsutil.PathWithin(t, r.Path, false) {
			what = termsafe.Sanitize(strconv.Quote(r.Path))
		}
	}
	if r.Kind == Relative || r.Kind == WrongName {
		what = "the path given"
	}
	if r.Beside != "" {
		what = "the " + termsafe.Sanitize(r.Beside) + " judged beside the path typed: " + what
	}
	words, ok := kindWords[r.Kind]
	if !ok {
		words = kindWords[Unexaminable]
	}
	return what + " " + words + " (refused as " + r.Kind.String() + ")"
}
