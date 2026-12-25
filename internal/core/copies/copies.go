// Package copies knows every copy of abcd on one computer, compares them, and
// plans the host commands that bring the plugin copies level
// (itd-2611251834407931, widened by dcn-2612041806159538 and
// dcn-2612041812481804).
//
// It is transport-agnostic: it reads the disk and returns an inventory, and
// never writes to a stream, runs a command or asks the network. The front door
// resolves where the copies live through the ladders abcd already has (the
// plugin-root ladder, the PATH scan, the dogfood plan) and hands them in as
// Sources; this package reads the rest: the host's record of what it installed
// at each scope, each recorded root's own manifest, and a binary's digest and
// build revision matched against the download records that name a release.
//
// Nothing is guessed. A version comes from a manifest or a download record or
// the running binary's own stamp, never from a folder's name; what could not be
// read is named, and the comparison then says it is partial. It says whether
// the copies agree or differ among what is installed, and never which release
// is the newest one published: no release is looked for.
package copies

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// HostRecordRel is where the host records the plugins it installed, under its
// configuration folder.
const HostRecordRel = "plugins/installed_plugins.json"

// hostRecordVersion is the one shape of that record this package reads.
const hostRecordVersion = 2

// ManifestRel is a plugin root's own manifest.
const ManifestRel = ".claude-plugin/plugin.json"

// ModulePath is abcd's module, which a release build names as its main module.
const ModulePath = "github.com/intentdriven/abcd"

// PluginName is the name abcd's plugin carries in the host's ids
// (name@marketplace) and in its manifest.
const PluginName = "abcd"

const (
	maxRecordBytes   = 1 << 20
	maxManifestBytes = 64 << 10
	maxMetaBytes     = 4 << 10
	maxBinaryBytes   = 512 << 20
)

// Kind is what a copy is.
type Kind string

const (
	KindPluginUser    Kind = "plugin-user"
	KindPluginProject Kind = "plugin-project"
	KindPluginLocal   Kind = "plugin-local"
	KindPluginManaged Kind = "plugin-managed"
	// KindPluginByPath is a plugin root the host's record does not name,
	// found because it is the one answering (a plugin loaded from a folder).
	KindPluginByPath Kind = "plugin-by-path"
	KindPathBinary   Kind = "path-binary"
	KindSourceBuild  Kind = "source-build"
	KindDogfoodBuild Kind = "dogfood-build"
	// KindRunning is the binary answering when it is none of the above.
	KindRunning Kind = "running"
)

// Plugin reports whether the kind is a plugin copy the host recorded.
func (k Kind) Plugin() bool {
	return k == KindPluginUser || k == KindPluginProject || k == KindPluginLocal || k == KindPluginManaged
}

// Verdict is the comparison's outcome.
type Verdict string

const (
	// Agree: every copy whose release was read stands at one version.
	Agree Verdict = "agree"
	// Differ: at least two versions, or a root whose binary is another
	// release than its manifest.
	Differ Verdict = "differ"
	// Unknown: no copy's release could be read.
	Unknown Verdict = "unknown"
)

// Copy is one copy of abcd.
type Copy struct {
	Kind Kind `json:"kind"`
	// What names it for a person: "plugin, user scope".
	What string `json:"what"`
	// Scope and PluginID are the host's, for a plugin copy it recorded.
	Scope    string `json:"scope,omitempty"`
	PluginID string `json:"plugin_id,omitempty"`
	// Version is the release it is, "v" and a release number, "" when not
	// read or when it is a build from source.
	Version string `json:"version,omitempty"`
	// Commit is the commit a build from source stands for, when known.
	Commit string `json:"commit,omitempty"`
	// Path is where it is, in tilde form.
	Path string `json:"path,omitempty"`
	// Answering marks the copy answering this command or hook.
	Answering bool `json:"answering"`
	// Release says it takes part in the comparison of releases.
	Release bool `json:"release"`
	// Differs: its version is not the newest one installed.
	Differs bool `json:"differs"`
	// BinaryVersion is a plugin root's binary's release when it is not the
	// one its manifest names: the root differs from itself.
	BinaryVersion string `json:"binary_version,omitempty"`
	// Unread says why its version could not be read.
	Unread string `json:"unread,omitempty"`
	// Orphaned: the host has marked this recorded root as orphaned.
	Orphaned bool `json:"orphaned,omitempty"`
	// Declared: a project or local scope copy its project's committed
	// settings enable, so the repository declares it and it is no gap
	// (dcn-2612071544547822).
	Declared bool `json:"declared,omitempty"`
	// Step is what mends it, as WithSteps sets it: copyStep's words.
	Step string `json:"step,omitempty"`

	// project is the folder a project or local scope copy belongs to, the
	// folder its host command runs in; root is the copy's folder.
	project string
	root    string
}

// Project is the folder a project or local scope copy belongs to.
func (c Copy) Project() string { return c.project }

// Inventory is every copy found, and how they compare.
type Inventory struct {
	Copies []Copy `json:"copies"`
	// OtherProjects counts the copies at project or local scope for other
	// projects: counted, never named.
	OtherProjects int     `json:"other_projects"`
	Verdict       Verdict `json:"verdict"`
	// Version is the one version the copies agree at.
	Version string `json:"version,omitempty"`
	// Newest is the newest release installed, when they differ.
	Newest string `json:"newest,omitempty"`
	// Partial names what could not be read; non-empty means the comparison
	// is partial.
	Partial []string `json:"partial,omitempty"`
	// ProjectOlder: this project's copy is older than the user-scope copy.
	ProjectOlder bool `json:"project_older"`
	// HostRecord is the record read, in tilde form.
	HostRecord string `json:"host_record,omitempty"`
	// running is the binary answering, for the title alone (TitleSuffix);
	// unexported, so no output carries it. Answering keeps meaning the plugin
	// the host loaded.
	running running
}

// running is what the binary answering says of itself: the release it names,
// or that it is a build from source and, when known, the commit it stands for.
type running struct {
	release string
	source  bool
	commit  string
}

// readRunning asks the binary's own version and revision first. A dogfood or
// source build is compiled without a revision stamp, so where the running file
// is one of those it counts as built from source, and the commit recorded for
// that build fills the gap. The zero value says nothing is known of it.
func readRunning(src Sources) running {
	if v := Normalize(src.RunningVersion); v != "" {
		return running{release: v}
	}
	commit, built := shortCommit(src.RunningRevision), false
	for _, b := range []struct{ path, commit string }{
		{src.DogfoodBuild, src.DogfoodCommit}, {src.SourceBuild, src.SourceCommit},
	} {
		if b.path != "" && sameFile(b.path, src.Executable) {
			built = true
			if commit == "" {
				commit = shortCommit(b.commit)
			}
		}
	}
	return running{source: built || commit != "" || src.RunningVersion != "", commit: commit}
}

// Sources is what the front door resolved.
type Sources struct {
	// ConfigDir is the host's configuration folder; "" when none resolved.
	ConfigDir string
	// Projects are the folders this command or session counts as its
	// project: the working folder's checkout and the checkout it belongs to.
	Projects []string
	// AnswerRoot is the plugin root a hook was handed, "" outside a hook.
	AnswerRoot string
	// Executable is the running binary; RunningVersion its stamped version
	// ("dev" or "" when unstamped) and RunningRevision its build revision.
	Executable      string
	RunningVersion  string
	RunningRevision string
	// ExecutableInfo is the running binary's identity as the process started,
	// so a file swapped in at its path since is read as the file it is, not
	// as the binary running. Read stats Executable when it is nil.
	ExecutableInfo os.FileInfo
	// DataDirOK holds a plugin data folder a recorded root's .data-dir names
	// to the rule every reader of that folder keeps; nil admits none.
	DataDirOK func(dir string) bool
	// PathBinary is the first abcd on the command path, "" when none.
	PathBinary string
	// SourceBuild is the source checkout's own build, SourceCommit the commit
	// its checkout stands at; DogfoodBuild and DogfoodCommit the build the
	// person opted into for the hooks.
	SourceBuild, SourceCommit   string
	DogfoodBuild, DogfoodCommit string
	// DownloadRecords are key=value records a download wrote (release_tag,
	// release_sha, binary_sha256), already held to the shape their readers
	// require.
	DownloadRecords []string
	// Committed returns the bytes of the file at rel (slash-separated) as
	// committed at HEAD in the project folder, nil when it is not committed
	// or could not be read. The front door asks git; nil declares nothing.
	Committed func(project, rel string) []byte
}

// SettingsRel is the host's settings file a project keeps for each scope a
// plugin copy is recorded at for it.
var SettingsRel = map[string]string{"project": ".claude/settings.json", "local": ".claude/settings.local.json"}

// PluginIDShape is the plugin id abcd reads from the host's record: its own
// name and a marketplace name of a plain shape. Any other id under abcd's
// name is an unread copy.
var PluginIDShape = regexp.MustCompile(`^abcd@[A-Za-z0-9._-]{1,64}$`)

// MarketplaceID is the one plugin id abcd levels with the host's command: its
// own marketplace's. A copy from another marketplace is levelled in words.
const MarketplaceID = "abcd@abcd-marketplace"

// maxRootPath bounds a recorded folder abcd reads.
const maxRootPath = 1024

// plainRoot reports whether a recorded folder is one abcd reads: absolute,
// clean, bounded, valid UTF-8 and free of control characters.
func plainRoot(p string) bool {
	if p == "" || len(p) > maxRootPath || !filepath.IsAbs(p) || filepath.Clean(p) != p || !utf8.ValidString(p) {
		return false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return false
		}
	}
	return true
}

// releaseShape is a release number as abcd's tags carry it.
var releaseShape = regexp.MustCompile(`^v(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})(-[0-9A-Za-z.]{1,32})?$`)

// Normalize returns v as a release ("v" prefixed), or "" when v is not one.
func Normalize(v string) string {
	v = strings.TrimSpace(v)
	if v != "" && v[0] >= '0' && v[0] <= '9' {
		v = "v" + v
	}
	if !releaseShape.MatchString(v) {
		return ""
	}
	return v
}

// older reports whether release a is older than release b. Both must be
// normalized releases; a prerelease is older than its release.
func older(a, b string) bool {
	return compare(a, b) < 0
}

func compare(a, b string) int {
	ma, mb := releaseShape.FindStringSubmatch(a), releaseShape.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		return strings.Compare(a, b)
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(ma[i])
		y, _ := strconv.Atoi(mb[i])
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	switch pa, pb := ma[4], mb[4]; {
	case pa == pb:
		return 0
	case pa == "":
		return 1
	case pb == "":
		return -1
	default:
		return comparePre(pa[1:], pb[1:])
	}
}

// comparePre compares two prereleases by their dot-separated identifiers, as
// semantic versioning orders them: numbers numerically and below words, words
// lexically, and a shorter list first when the other extends it.
func comparePre(a, b string) int {
	xa, xb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(xa) && i < len(xb); i++ {
		na, ea := strconv.Atoi(xa[i])
		nb, eb := strconv.Atoi(xb[i])
		switch {
		case ea == nil && eb == nil:
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
		case ea == nil:
			return -1
		case eb == nil:
			return 1
		default:
			if c := strings.Compare(xa[i], xb[i]); c != 0 {
				return c
			}
		}
	}
	switch {
	case len(xa) < len(xb):
		return -1
	case len(xa) > len(xb):
		return 1
	}
	return 0
}

// hostRecord is the host's record, in the one shape read.
type hostRecord struct {
	Version int                    `json:"version"`
	Plugins map[string][]hostEntry `json:"plugins"`
}

type hostEntry struct {
	Scope       string `json:"scope"`
	InstallPath string `json:"installPath"`
	ProjectPath string `json:"projectPath"`
}

// ExecutablePath is the running binary's path as os.Executable gave it,
// without the " (deleted)" Linux appends once an update has unlinked the file
// that started the process: trimmed only on Linux, and only when no file
// carries the untrimmed name.
func ExecutablePath(p string) string {
	if !linuxNames || !strings.HasSuffix(p, deletedSuffix) {
		return p
	}
	if _, err := os.Lstat(p); err == nil {
		return p
	}
	return strings.TrimSuffix(p, deletedSuffix)
}

const deletedSuffix = " (deleted)"

// linuxNames: the kernel names an unlinked running binary this way. A
// variable so a test on another system can stand in for Linux.
var linuxNames = runtime.GOOS == "linux"

// Read takes the inventory. It writes nothing.
func Read(src Sources) Inventory {
	inv := Inventory{Copies: []Copy{}}
	dates := readDownloadRecords(src)
	if src.RunningRevision != "" && Normalize(src.RunningVersion) != "" {
		dates.byRevision[src.RunningRevision] = Normalize(src.RunningVersion)
	}
	src.Executable = ExecutablePath(src.Executable)
	if src.ExecutableInfo == nil && src.Executable != "" {
		if fi, err := os.Stat(src.Executable); err == nil {
			src.ExecutableInfo = fi
		}
	}
	r := &reader{src: src, dates: dates}
	inv.running = readRunning(src)

	r.readPlugins(&inv)
	r.readAnswerRoot(&inv)
	// Each root's binary is dated once every root's records are in, so the
	// order the host recorded them in changes nothing.
	for _, i := range r.pending {
		c := &inv.Copies[i]
		if bv := r.binaryVersion(filepath.Join(c.root, PluginName)); bv != "" && bv != c.Version {
			c.BinaryVersion = bv
		}
	}
	r.readPathBinary(&inv)
	if src.SourceBuild != "" && isFile(src.SourceBuild) {
		inv.Copies = append(inv.Copies, Copy{Kind: KindSourceBuild, What: "build from source",
			Commit: shortCommit(src.SourceCommit), Path: fsutil.DisplayPath(src.SourceBuild),
			Answering: sameFile(src.SourceBuild, src.Executable) && src.AnswerRoot == ""})
	}
	if src.DogfoodBuild != "" && isFile(src.DogfoodBuild) {
		inv.Copies = append(inv.Copies, Copy{Kind: KindDogfoodBuild, What: "dogfood build",
			Commit: shortCommit(src.DogfoodCommit), Path: fsutil.DisplayPath(src.DogfoodBuild),
			Answering: sameFile(src.DogfoodBuild, src.Executable) && src.AnswerRoot == ""})
	}
	r.markRunning(&inv)
	compareCopies(&inv)
	if r.capped {
		inv.Partial = append(inv.Partial, "more binaries than abcd reads in one look ("+strconv.Itoa(maxBinaries)+"), so the rest were not dated")
	}
	return inv
}

type reader struct {
	src   Sources
	dates dates
	// pending are the plugin copies whose root holds a binary to date.
	pending []int
	// binaries counts the binaries read, held to maxBinaries; capped says
	// one was left unread for it.
	binaries int
	capped   bool
}

func (r *reader) readPlugins(inv *Inventory) {
	if r.src.ConfigDir == "" {
		inv.Partial = append(inv.Partial, "the host's configuration folder could not be resolved, so no plugin copy was read")
		return
	}
	path := filepath.Join(r.src.ConfigDir, filepath.FromSlash(HostRecordRel))
	inv.HostRecord = fsutil.DisplayPath(path)
	raw, err := fsutil.ReadGuarded(path, maxRecordBytes)
	if err != nil {
		if os.IsNotExist(err) {
			inv.Partial = append(inv.Partial, "the host's record of installed plugins ("+inv.HostRecord+") is absent, so no plugin copy was read")
		} else {
			inv.Partial = append(inv.Partial, "the host's record of installed plugins ("+inv.HostRecord+") could not be read, so no plugin copy was read")
		}
		return
	}
	var rec hostRecord
	if err := json.Unmarshal(raw, &rec); err != nil || rec.Plugins == nil {
		inv.Partial = append(inv.Partial, "the host's record of installed plugins ("+inv.HostRecord+") is not in a shape abcd reads, so no plugin copy was read")
		return
	}
	if rec.Version != hostRecordVersion {
		inv.Partial = append(inv.Partial, "the host's record of installed plugins ("+inv.HostRecord+") is version "+strconv.Itoa(rec.Version)+
			", which abcd does not read, so no plugin copy was read")
		return
	}
	ids := make([]string, 0, len(rec.Plugins))
	for id := range rec.Plugins {
		if name, _, ok := strings.Cut(id, "@"); ok && name == PluginName {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		if !PluginIDShape.MatchString(id) {
			// Its id is not one abcd prints: one unread copy per entry, with
			// neither its id nor its folder carried.
			for range rec.Plugins[id] {
				inv.Copies = append(inv.Copies, Copy{What: "plugin under an id abcd does not read", Release: true,
					Unread: "the host recorded it under an id abcd does not read"})
			}
			continue
		}
		for _, e := range rec.Plugins[id] {
			c := Copy{Scope: e.Scope, PluginID: id}
			switch e.Scope {
			case "user":
				c.Kind, c.What = KindPluginUser, "plugin, user scope"
			case "managed":
				c.Kind, c.What = KindPluginManaged, "plugin, managed scope"
			case "project", "local":
				ours := r.ourProject(e.ProjectPath)
				if ours == "" {
					inv.OtherProjects++
					continue
				}
				c.Kind, c.What = KindPluginProject, "plugin, project scope"
				if e.Scope == "local" {
					c.Kind, c.What = KindPluginLocal, "plugin, local scope"
				}
				c.project = ours
				c.Declared = r.declared(ours, e.Scope, id)
			default:
				inv.Partial = append(inv.Partial, "a plugin copy at a scope abcd does not know was not read")
				continue
			}
			if r.readRoot(&c, e.InstallPath) {
				r.pending = append(r.pending, len(inv.Copies))
			}
			inv.Copies = append(inv.Copies, c)
		}
	}
}

// ourProject is this command's own folder a recorded project folder names,
// "" when it names none of them.
func (r *reader) ourProject(p string) string {
	if !plainRoot(p) {
		return ""
	}
	for _, q := range r.src.Projects {
		if q != "" && samePath(p, q) {
			return q
		}
	}
	return ""
}

// declared reports whether the settings file the scope names, as committed
// in project, enables the plugin id with true.
func (r *reader) declared(project, scope, id string) bool {
	rel := SettingsRel[scope]
	if rel == "" || r.src.Committed == nil {
		return false
	}
	raw := r.src.Committed(project, rel)
	if len(raw) == 0 || len(raw) > maxRecordBytes {
		return false
	}
	var s struct {
		EnabledPlugins map[string]any `json:"enabledPlugins"`
	}
	if json.Unmarshal(raw, &s) != nil {
		return false
	}
	on, _ := s.EnabledPlugins[id].(bool)
	return on
}

// readRoot fills a plugin copy from its root: the manifest's version, the
// orphan marker, and the download records that date binaries. It reports
// whether the root holds a binary still to date.
func (r *reader) readRoot(c *Copy, root string) bool {
	c.Release = true
	if root == "" {
		c.Unread = "the host recorded no folder for it"
		return false
	}
	if !plainRoot(root) {
		c.Unread = "the host recorded a folder abcd does not read"
		return false
	}
	c.Path, c.root = fsutil.DisplayPath(root), root
	if r.src.AnswerRoot != "" && samePath(root, r.src.AnswerRoot) {
		c.Answering = true
	}
	if _, err := os.Lstat(filepath.Join(root, ".orphaned_at")); err == nil {
		c.Orphaned = true
	}
	v, why := manifestVersion(root)
	if why != "" {
		c.Unread = why
		return false
	}
	c.Version = v
	r.dates.add(filepath.Join(root, ".binary-meta"))
	if data := readMeta(filepath.Join(root, ".data-dir"))["data_dir"]; plainRoot(data) && r.src.DataDirOK != nil && r.src.DataDirOK(data) {
		r.dates.add(filepath.Join(data, "cache", "binary-meta"))
	}
	return isFile(filepath.Join(root, PluginName))
}

// manifestVersion reads a root's manifest version, or why it could not.
func manifestVersion(root string) (string, string) {
	raw, err := fsutil.ReadGuarded(filepath.Join(root, filepath.FromSlash(ManifestRel)), maxManifestBytes)
	if err != nil {
		if os.IsNotExist(err) {
			if _, serr := os.Stat(root); serr != nil {
				return "", "its folder is gone"
			}
		}
		return "", "its folder holds no manifest abcd can read"
	}
	var m struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", "its manifest is not in a shape abcd reads"
	}
	if m.Name != PluginName {
		return "", "its manifest names another plugin"
	}
	v := Normalize(m.Version)
	if v == "" {
		return "", "its manifest names no release abcd reads"
	}
	return v, ""
}

// readAnswerRoot adds the root a hook was handed when the host's record does
// not name it.
func (r *reader) readAnswerRoot(inv *Inventory) {
	if r.src.AnswerRoot == "" || slices.ContainsFunc(inv.Copies, func(c Copy) bool { return c.Answering }) {
		return
	}
	c := Copy{Kind: KindPluginByPath, What: "plugin, loaded from its folder", Release: true,
		Path: fsutil.DisplayPath(r.src.AnswerRoot), Answering: true}
	if v, why := manifestVersion(r.src.AnswerRoot); why != "" {
		c.Unread = why
	} else {
		c.Version = v
	}
	inv.Copies = append(inv.Copies, c)
}

func (r *reader) readPathBinary(inv *Inventory) {
	p := r.src.PathBinary
	if p == "" {
		return
	}
	c := Copy{Kind: KindPathBinary, What: "binary on the command path", Path: fsutil.DisplayPath(p), Release: true}
	if r.src.AnswerRoot == "" && sameFile(p, r.src.Executable) {
		c.Answering = true
	}
	switch v := r.binaryVersion(p); {
	case v != "":
		c.Version = v
	case c.Answering:
		// The running binary is a build no release stamped.
		c.Release, c.Kind, c.What = false, KindRunning, "binary on the command path, unstamped"
		c.Commit = shortCommit(r.src.RunningRevision)
	default:
		c.Unread = "its build names no release, no download record names it, and abcd does not run it to ask"
	}
	inv.Copies = append(inv.Copies, c)
}

// markRunning names the binary answering when no copy found claims it.
func (r *reader) markRunning(inv *Inventory) {
	if slices.ContainsFunc(inv.Copies, func(c Copy) bool { return c.Answering }) {
		return
	}
	if r.src.Executable == "" {
		return
	}
	// A binary running from inside a recorded root answers for that copy.
	exe := resolve(r.src.Executable)
	for i, c := range inv.Copies {
		if c.Kind.Plugin() && c.root != "" && strings.HasPrefix(exe, resolve(c.root)+string(filepath.Separator)) {
			inv.Copies[i].Answering = true
			return
		}
	}
	c := Copy{Kind: KindRunning, What: "binary answering", Path: fsutil.DisplayPath(r.src.Executable), Answering: true}
	if v := Normalize(r.src.RunningVersion); v != "" {
		c.Version, c.Release = v, true
	} else {
		c.Commit = shortCommit(r.src.RunningRevision)
	}
	inv.Copies = append(inv.Copies, c)
}

// compareCopies sets the verdict and each copy's Differs.
func compareCopies(inv *Inventory) {
	var newest string
	versions := map[string]bool{}
	selfDiffers := false
	for _, c := range inv.Copies {
		if c.Unread != "" {
			inv.Partial = append(inv.Partial, "the version of the "+c.What+" copy could not be read: "+c.Unread)
		}
		if !c.Release || c.Version == "" {
			continue
		}
		versions[c.Version] = true
		if newest == "" || older(newest, c.Version) {
			newest = c.Version
		}
		if c.BinaryVersion != "" {
			selfDiffers = true
		}
	}
	switch {
	case len(versions) == 0:
		inv.Verdict = Unknown
	case len(versions) == 1 && !selfDiffers:
		inv.Verdict, inv.Version = Agree, newest
	default:
		inv.Verdict, inv.Newest = Differ, newest
	}
	var user, project string
	for i, c := range inv.Copies {
		if c.Release && c.Version != "" && len(versions) > 1 && c.Version != newest {
			inv.Copies[i].Differs = true
		}
		switch c.Kind {
		case KindPluginUser:
			user = c.Version
		case KindPluginProject, KindPluginLocal:
			project = c.Version
		}
	}
	inv.ProjectOlder = user != "" && project != "" && older(project, user)
}

// Answering is the copy answering, when one was found.
func (inv Inventory) Answering() (Copy, bool) {
	for _, c := range inv.Copies {
		if c.Answering {
			return c, true
		}
	}
	return Copy{}, false
}

// Outdated reports whether the release the session title names is older than
// another installed copy.
func (inv Inventory) Outdated() bool {
	v, newest := inv.titleRelease(), inv.Newest
	if newest == "" {
		newest = inv.Version
	}
	return v != "" && newest != "" && older(v, newest)
}

// titleRelease is the release the session title names: the running binary's,
// else the answering copy's; "" when neither names one.
func (inv Inventory) titleRelease() string {
	if inv.running.release != "" {
		return inv.running.release
	}
	if c, ok := inv.Answering(); ok && c.Release {
		return c.Version
	}
	return ""
}

// newestCopy is a copy standing at the newest version, preferring a plugin.
func (inv Inventory) newestCopy() (Copy, bool) {
	var found Copy
	ok := false
	for _, c := range inv.Copies {
		if c.Release && c.Version == inv.Newest && inv.Newest != "" {
			if !ok || (c.Kind.Plugin() && !found.Kind.Plugin()) {
				found, ok = c, true
			}
		}
	}
	return found, ok
}

// copyOf is the first copy of kind k.
func (inv Inventory) copyOf(k ...Kind) (Copy, bool) {
	for _, c := range inv.Copies {
		if slices.Contains(k, c.Kind) {
			return c, true
		}
	}
	return Copy{}, false
}

// LevelCommand is the one command that levels the copies.
const LevelCommand = "abcd update"

// TitleSuffix is what the session title carries after the name, for the abcd
// that is running: its release, " (v0.18.1)", with ", outdated" when it is
// older than another installed copy, or " (dev <commit>)" for a build from
// source. The running binary says which, since a plugin's manifest can name
// another release than its binary and a build answers beside a plugin root;
// where nothing is known of it, the copy answering does. "" when no version was
// read.
func TitleSuffix(inv Inventory) string {
	if r := inv.running; r.source {
		return devSuffix(r.commit)
	}
	if v := inv.titleRelease(); v != "" {
		if inv.Outdated() {
			return " (" + v + ", outdated)"
		}
		return " (" + v + ")"
	}
	if c, ok := inv.Answering(); ok && !c.Release {
		return devSuffix(c.Commit)
	}
	return ""
}

// devSuffix is the title's suffix for a build from source.
func devSuffix(commit string) string {
	if commit != "" {
		return " (dev " + commit + ")"
	}
	return " (dev)"
}

// Summary is the comparison's sentence. It never calls a version current or
// the newest published.
func Summary(inv Inventory) string {
	partial := ""
	if len(inv.Partial) > 0 {
		partial = "; the comparison is partial"
	}
	switch inv.Verdict {
	case Agree:
		return "the copies agree at " + inv.Version + partial + "; no release was looked for"
	case Differ:
		return "the copies differ; the newest installed is " + inv.Newest + partial + "; no release was looked for"
	default:
		return "no copy's version could be read; the comparison is partial"
	}
}

// dates maps what a download record names to the release it is.
type dates struct {
	bySHA256   map[string]string
	byRevision map[string]string
}

func readDownloadRecords(src Sources) dates {
	d := dates{bySHA256: map[string]string{}, byRevision: map[string]string{}}
	for _, p := range src.DownloadRecords {
		d.add(p)
	}
	return d
}

// add reads one key=value download record into d; an absent or malformed one
// adds nothing.
func (d dates) add(path string) {
	kv := readMeta(path)
	tag := Normalize(kv["release_tag"])
	if tag == "" {
		return
	}
	if s := strings.ToLower(kv["binary_sha256"]); len(s) == 64 {
		d.bySHA256[s] = tag
	}
	if s := strings.ToLower(kv["release_sha"]); len(s) == 40 {
		d.byRevision[s] = tag
	}
}

// readMeta reads a key=value record, the first value for each key; nil when
// it cannot be read.
func readMeta(path string) map[string]string {
	raw, err := fsutil.ReadGuarded(path, maxMetaBytes)
	if err != nil {
		return nil
	}
	kv := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			if _, seen := kv[k]; !seen {
				kv[k] = v
			}
		}
	}
	return kv
}

// maxBinaries bounds the binaries one Read opens: the roots the host
// recorded for this computer and the one on the command path come well under
// it.
const maxBinaries = 8

// binaryVersion is the release a binary on disk is, from the running binary's
// own stamp, its build's own release, or a download record naming its digest
// or its build revision; "" when nothing dates it. The binary is read, never
// run, and at most maxBinaries are read in one Read.
func (r *reader) binaryVersion(path string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return ""
	}
	f, fi, err := fsutil.OpenRegular(resolved)
	if err != nil {
		return ""
	}
	defer f.Close()
	if fi.Size() > maxBinaryBytes {
		return ""
	}
	// The binary running, as it was when the process started: a file swapped
	// in at its path since is another file, and is read as one.
	if r.src.ExecutableInfo != nil && os.SameFile(fi, r.src.ExecutableInfo) {
		if v := Normalize(r.src.RunningVersion); v != "" {
			return v
		}
	}
	if r.binaries >= maxBinaries {
		r.capped = true
		return ""
	}
	r.binaries++
	facts := readBinaryFacts(f, fi, len(r.dates.bySHA256) > 0, len(r.dates.byRevision) > 0)
	if facts.release != "" {
		return facts.release
	}
	if v := r.dates.bySHA256[facts.sha256]; facts.sha256 != "" && v != "" {
		return v
	}
	if facts.revision != "" {
		return r.dates.byRevision[strings.ToLower(facts.revision)]
	}
	return ""
}

// binaryFacts is what one read of a binary file gave: its build's own
// release, its digest and its build revision, each "" when not read.
type binaryFacts struct {
	release, sha256, revision string
	hashed, revised           bool
}

// fileKey is a file's identity and state: a file changed in place, or another
// file at the same path, is another key.
type fileKey struct {
	dev, ino uint64
	size     int64
	mtime    int64
	ctime    int64
}

// binaryMemo holds what this process already read of each binary file, so a
// command that takes the inventory more than once reads each file once.
var binaryMemo sync.Map

func keyOf(fi os.FileInfo) (fileKey, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fileKey{}, false
	}
	return fileKey{dev: uint64(st.Dev), ino: st.Ino, size: fi.Size(), mtime: fi.ModTime().UnixNano(), ctime: ctimeOf(st)}, true
}

// readBinaryFacts reads f once for what is asked and not yet held.
func readBinaryFacts(f *os.File, fi os.FileInfo, hash, revision bool) binaryFacts {
	key, keyed := keyOf(fi)
	var facts binaryFacts
	if keyed {
		if v, ok := binaryMemo.Load(key); ok {
			facts = v.(binaryFacts)
			if facts.release != "" || ((!hash || facts.hashed) && (!revision || facts.revised)) {
				return facts
			}
		}
	}
	if bi, err := buildinfo.Read(f); err == nil {
		facts.release = releaseOf(bi)
	}
	if facts.release == "" && hash && !facts.hashed {
		if _, err := f.Seek(0, io.SeekStart); err == nil {
			h := sha256.New()
			if _, err := io.Copy(h, io.LimitReader(f, maxBinaryBytes)); err == nil {
				facts.sha256 = hex.EncodeToString(h.Sum(nil))
			}
		}
		facts.hashed = true
	}
	if facts.release == "" && revision && !facts.revised {
		if _, err := f.Seek(0, io.SeekStart); err == nil {
			if cur, err := vintage.OfReader(f); err == nil {
				facts.revision = cur.Revision
			}
		}
		facts.revised = true
	}
	if keyed {
		binaryMemo.Store(key, facts)
	}
	return facts
}

// coreVersionFlag is how the release build stamps abcd's version.
var coreVersionFlag = regexp.MustCompile(`-X[= ]['"]?` + regexp.QuoteMeta(ModulePath+"/internal/core.Version") + `=([^\s'"]+)`)

// releaseOf is the release a build of abcd names for itself: the version its
// -ldflags stamped where the build recorded them, else the main module's
// version, which Go takes from the release tag the build stood at. A build
// with local changes, and a pseudo-version, name none. Release builds use
// -trimpath, which leaves -ldflags out of the build record, so the main
// module's version is what they carry (`go version -m` on v0.18.1 shows
// `mod github.com/intentdriven/abcd v0.18.1` and no -ldflags setting).
func releaseOf(bi *debug.BuildInfo) string {
	if bi == nil || bi.Main.Path != ModulePath {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.modified" && s.Value == "true" {
			return ""
		}
	}
	for _, s := range bi.Settings {
		if s.Key == "-ldflags" {
			if m := coreVersionFlag.FindStringSubmatch(s.Value); m != nil {
				if v := Normalize(m[1]); v != "" {
					return v
				}
			}
		}
	}
	return Normalize(bi.Main.Version)
}

func shortCommit(s string) string {
	s = strings.TrimSpace(s)
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return ""
		}
	}
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}

func resolve(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

func samePath(a, b string) bool {
	if a == b {
		return true
	}
	if resolve(a) == resolve(b) {
		return true
	}
	fa, ea := os.Stat(a)
	fb, eb := os.Stat(b)
	return ea == nil && eb == nil && os.SameFile(fa, fb)
}

func sameFile(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	fa, ea := os.Stat(a)
	fb, eb := os.Stat(b)
	return ea == nil && eb == nil && os.SameFile(fa, fb)
}
