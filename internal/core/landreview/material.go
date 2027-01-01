package landreview

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// material.go turns the branch's range into the review's input. Most touched
// files appear in full. One larger than MaxFileBytes, or marked
// linguist-generated at the base, appears as excerpts around its hunks, and
// while the input is bigger than MaxMaterialBytes further files give way to
// excerpts, biggest first (iss-2612241043273192). The diff is never shortened.

const (
	// MaxReadBytes and maxReadTotalBytes bound what is read from the head,
	// for one file and for all of them together. The checks inspect an
	// excerpted file from end to end, so it is read in full, and one file is
	// one text of the embargo check, which reads no more than this.
	MaxReadBytes      = embargo.MaxTextBytes
	maxReadTotalBytes = 16 << 20
	// maxOldBytes and maxOldTotalBytes bound the texts as they stood before
	// the change, which are read to be scanned for secrets.
	maxOldBytes      = 4 << 20
	maxOldTotalBytes = 16 << 20
)

// partContexts is how many unchanged lines a part carries each side of a
// change, tried in order: the second only where the first cannot be made to
// fit.
var partContexts = []int{20, 5}

// material is one run's review input.
type material struct {
	// sent is what goes to the provider, before its secrets are blanked.
	sent string
	// commits is each commit message and diff the diff, as sent holds them.
	commits []string
	diff    string
	// parts are the files sent in part, in the material's order.
	parts []filePart
	// files is every touched file whole as the head holds it, and old the
	// text before the change of each file whose lines the diff shows: the
	// checks and the scanner judge these whatever is sent of them.
	files, old []fileWhole
	// names is every path the change touches, a moved file's two included;
	// addedNames is every file a list of parts adds whose name is sent.
	names, addedNames []string
	// places is where in sent each thing begins, in line order.
	places []placed
	// context is the caller's own texts, as sent holds them.
	context []Part
	// gone is every path the change touches that a folder laid from the base
	// must not take from it, set where the files stand apart in one.
	gone []string
}

// placed is the line of sent at which what name calls begins.
type placed struct {
	line int
	name string
	// path is the file the place is, or "" where it is no file.
	path string
}

// fileWhole is one file's whole text: a touched one's, or with added one a
// list of parts adds, which the range does not touch.
type fileWhole struct {
	path, shown, text string
	added             bool
	// unshown says the file has text at the head and the diff shows no line of
	// it, set where the files stand apart in a folder.
	unshown bool
}

// filePart is a touched file sent in part: its path and the lines of it that
// are sent.
type filePart struct {
	path   string
	ranges []lineRange
}

// lineRange is the lines from through to of a file, 1-based, both sent.
type lineRange struct{ from, to int }

// sends reports whether line n is in one of the ranges.
func (p filePart) sends(n int) bool {
	return slices.ContainsFunc(p.ranges, func(r lineRange) bool { return n >= r.from && n <= r.to })
}

// touched is a file the change touches and does not delete.
type touched struct {
	path, shown, text string
	lines             []string
	// reduce says the file is never sent whole where it can be cut: it is
	// over MaxFileBytes, or generated.
	reduce bool
	// change is its entry of the diff.
	change *change
}

// section is one touched file as the material holds it.
type section struct {
	text string
	part *filePart
}

// unshownMark opens the section of the files the diff shows no line of as the
// head has them, and emptyMark names one of them that holds no text.
const (
	unshownMark = "FILES THE DIFF SHOWS NO LINE OF"
	emptyMark   = "EMPTY FILE "
)

// unshownHead is the opening of that section.
func unshownHead(tok string) string {
	return "=== " + tok + " " + unshownMark + " ===\n" +
		"The DIFF above shows no line of these files as they read at the head, so each is printed here whole.\n"
}

func whole(tok string, f *touched) section {
	return section{text: fmt.Sprintf("=== %s FILE %s ===\n%s\n=== %s END FILE %s ===\n", tok, f.shown, f.text, tok, f.shown)}
}

// reduced is f in the smaller form, with around lines each side of a change:
// its changed parts, or, where the diff already holds its every line, one line
// saying so. Where the parts are the whole file, it is f whole.
func reduced(tok string, f *touched, around int) section {
	// Where the diff shows none of a changed file, no part of it stands for
	// the rest, so it goes whole or the run is refused.
	if f.change.silent() {
		return whole(tok, f)
	}
	n := len(f.lines)
	if n > 0 && f.change.shown >= n {
		return section{text: fmt.Sprintf("=== %s FILE NOT REPEATED %s (every line of it is in the DIFF above) ===\n", tok, f.shown)}
	}
	var ranges []lineRange
	for _, h := range f.change.changed {
		from, to := h.from, h.to
		if to < from {
			// Lines were only removed, after line from-1.
			from, to = to, from
		}
		r := lineRange{max(1, from-around), min(n, to+around)}
		if r.to < r.from {
			continue
		}
		if last := len(ranges) - 1; last >= 0 && r.from <= ranges[last].to+1 {
			ranges[last].to = max(ranges[last].to, r.to)
			continue
		}
		ranges = append(ranges, r)
	}
	if len(ranges) == 1 && ranges[0] == (lineRange{1, n}) {
		return whole(tok, f)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "=== %s PART OF FILE %s (%d lines; only its changed parts are shown, the lines between them are unchanged and not sent) ===\n", tok, f.shown, n)
	switch {
	case len(ranges) > 0:
	case len(f.change.changed) > 0:
		b.WriteString("(no line of it is left; the DIFF above shows what was removed)\n")
	default:
		b.WriteString("(no line of its text is changed)\n")
	}
	for _, r := range ranges {
		fmt.Fprintf(&b, "--- %s lines %d-%d ---\n%s\n", tok, r.from, r.to, strings.Join(f.lines[r.from-1:r.to], "\n"))
	}
	fmt.Fprintf(&b, "=== %s END PART OF FILE %s ===\n", tok, f.shown)
	return section{text: b.String(), part: &filePart{path: f.path, ranges: ranges}}
}

// scanSettings are the files of the repository that the scanner takes its
// settings from, and maxSettingBytes the most it reads of one.
var scanSettings = []string{".abcd/config/pii.json", ".abcd/config/gitleaks.json"}

const maxSettingBytes = 256 * 1024

// linkedSettingFolder is the first folder above one of scanSettings that is a
// symbolic link, on disk or in the base commit, or "". A setting is compared by
// its path, so each folder on that path must be a folder.
func linkedSettingFolder(ctx context.Context, root, base string) string {
	for _, setting := range scanSettings {
		parts := strings.Split(setting, "/")
		for i := 1; i < len(parts); i++ {
			folder := strings.Join(parts[:i], "/")
			if info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(folder))); err == nil && info.Mode()&os.ModeSymlink != 0 {
				return folder
			}
			// A read that fails here fails for the setting itself too, which
			// changedSetting refuses.
			entry, _ := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxSettingBytes, "ls-tree", "--full-tree", base, "--", folder)
			if bytes.HasPrefix(entry, []byte("120000 ")) {
				return folder
			}
		}
	}
	return ""
}

// changedSetting is the first of scanSettings that does not stand on disk,
// under the name the scan opens, byte for byte as the base commit holds it, or
// "". Absent from both is equal; one that cannot be read to compare differs.
func changedSetting(ctx context.Context, root, base string) string {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return scanSettings[0]
	}
	defer dir.Close()
	git := func(args ...string) ([]byte, error) {
		return gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxSettingBytes, args...)
	}
	for _, path := range scanSettings {
		disk, err := fsutil.ReadGuardedInRoot(dir, filepath.FromSlash(path), maxSettingBytes)
		onDisk := err == nil
		if err != nil && !os.IsNotExist(err) {
			return path
		}
		entry, err := git("ls-tree", "--full-tree", base, "--", path)
		if err != nil || (len(entry) > 0) != onDisk {
			return path
		}
		if !onDisk {
			continue
		}
		if held, err := git("cat-file", "blob", base+":"+path); err != nil || !bytes.Equal(disk, held) {
			return path
		}
	}
	return ""
}

// untold is a touched path whose section would not be a true account of what
// is sent of it, or "". Each path with a text at the head is sent whole, or in
// parts that hold every changed line, or left to the diff, which then holds its
// every line. A path with no text at the head is the diff's alone to tell.
func untold(tok string, changes []*change, files []*touched, sections map[*touched]section) string {
	of := map[*change]*touched{}
	for _, f := range files {
		of[f.change] = f
	}
	for _, c := range changes {
		if c.newMode == noMode {
			continue
		}
		f, ok := of[c]
		if !ok {
			return c.path
		}
		switch s := sections[f]; {
		case s.text == whole(tok, f).text:
		case c.silent():
			return c.path
		case s.part != nil:
			for _, h := range c.changed {
				for n := h.from; n <= h.to; n++ {
					i, _ := slices.BinarySearchFunc(s.part.ranges, n, func(r lineRange, n int) int { return cmp.Compare(r.to, n) })
					if i == len(s.part.ranges) || s.part.ranges[i].from > n {
						return c.path
					}
				}
			}
		case s.text == "" || c.shown < len(f.lines):
			return c.path
		}
	}
	return ""
}

// generated is which of paths commit's .gitattributes marks
// linguist-generated: not the branch's own, and not this checkout's
// info/attributes or the account's attribute file, so two checkouts cut the
// same files. The question is put to an empty repository that borrows this
// one's objects. A git too old to read a commit's attributes marks none, so
// each file is then sent by its size alone.
func generated(ctx context.Context, root, commit string, paths []string) map[string]bool {
	marked := map[string]bool{}
	if len(paths) == 0 {
		return marked
	}
	bare, err := borrowingRepository(root)
	if bare != "" {
		defer os.RemoveAll(bare)
	}
	if err != nil {
		return marked
	}
	out, err := gitutil.RunCappedBytesAsStoredContext(ctx, bare, strings.Join(paths, "\x00")+"\x00", MaxMaterialBytes,
		"-c", "core.attributesFile="+os.DevNull, "check-attr", "--source="+commit, "-z", "--stdin", "linguist-generated")
	if err != nil {
		return marked
	}
	// Three fields a path: the path, the attribute and its value.
	for f := strings.Split(string(out), "\x00"); len(f) >= 3; f = f[3:] {
		if f[2] == "set" || f[2] == "true" {
			marked[f[0]] = true
		}
	}
	return marked
}

// borrowingRepository makes a bare repository holding nothing but a pointer at
// root's objects. The caller removes the directory returned, error or not.
func borrowingRepository(root string) (string, error) {
	objects, err := gitutil.Run(root, "rev-parse", "--git-path", "objects")
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(objects) {
		objects = filepath.Join(root, objects)
	}
	format, err := gitutil.Run(root, "rev-parse", "--show-object-format")
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "abcd-review-attributes-*")
	if err != nil {
		return "", err
	}
	config := "[core]\n\trepositoryformatversion = 0\n\tbare = true\n"
	if format != "sha1" {
		config = "[core]\n\trepositoryformatversion = 1\n\tbare = true\n[extensions]\n\tobjectformat = " + format + "\n"
	}
	for _, d := range []string{filepath.Join("objects", "info"), "refs"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return dir, err
		}
	}
	for name, text := range map[string]string{
		"HEAD": "ref: refs/heads/none\n", "config": config,
		filepath.Join("objects", "info", "alternates"): objects + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			return dir, err
		}
	}
	return dir, nil
}

// forged refuses material that holds this run's section-marker token: the
// token is made for the run, so text that already holds it was made to forge a
// marker, and none of it is sent.
func forged() *Refusal {
	return refuse(1, "the change holds this run's section-marker token, so its text cannot be told from the markers; nothing was sent; run the review again")
}

// assemble builds the review input: commit messages, the full diff and each
// touched file, whole or in part. Past MaxMaterialBytes it says so. Every read
// is of history as stored, as the landing's own checks read it, so a replace
// ref cannot send the reviewer other text than a push carries.
func assemble(ctx context.Context, root, base, head, tok string) (material, error) {
	return assembleWithin(ctx, root, base, head, tok, frame{})
}

// assembleWithin is assemble with the caller's context before the commit
// messages, and held to the caller's size limit.
func assembleWithin(ctx context.Context, root, base, head, tok string, fr frame) (material, error) {
	var m material
	limit := fr.most()
	// A read that ran past the cap is told by git's own overflow, never by the
	// length of what was kept: a cut inside a run of blanks leaves text that
	// looks small enough.
	// A caller that asks for kinds reads further, so that a change too large to
	// go is still looked through for what keeps it at home.
	readCap := materialLimit
	if fr.found != nil {
		readCap = maxReadTotalBytes
	}
	gitRead := func(root string, args ...string) (string, error) {
		out, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", readCap, args...)
		if err != nil && strings.Contains(err.Error(), "exceeded the") {
			// With kinds asked for, the reading goes on without this text, so
			// that the rules that need none of it are still judged.
			if err := fr.pass(inChange(refuse(2, "the review material is over the cap of %d bytes; nothing was sent", materialLimit))); err != nil {
				return "", err
			}
			return "", errPastRead
		}
		return string(out), err
	}
	failed := func(err error, what string) error {
		if r, ok := err.(*Refusal); ok {
			return r
		}
		return refuse(2, "%s cannot be read: %s", what, termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	var b strings.Builder
	over := func(n int) *Refusal {
		return inChange(refuse(2, "the review material is at least %d bytes, over the cap of %d; nothing was sent", n, limit))
	}
	var places []placed
	for _, p := range fr.context {
		if strings.Contains(p.Name, tok) || strings.Contains(p.Text, tok) {
			return m, forged()
		}
		places = append(places, placed{line: strings.Count(b.String(), "\n") + 1, name: p.Name})
		fmt.Fprintf(&b, "=== %s CONTEXT: %s ===\n%s\n=== %s END CONTEXT: %s ===\n\n", tok, p.Name, p.Text, tok, p.Name)
	}
	m.context = fr.context
	logOut, err := gitRead(root, "log", "--reverse", "--no-color", "--format=commit %H%n%n%B%n", base+".."+head)
	if err != nil && err != errPastRead {
		return m, failed(err, "the commit messages")
	}
	if strings.Contains(logOut, tok) {
		return m, forged()
	}
	// What the person's settings keep out, the caller's own texts first.
	leftOut := slices.Clone(fr.leftOut)
	if fr.allowed.commitMessages() {
		places = append(places, placed{line: strings.Count(b.String(), "\n") + 1, name: "commit messages"})
		fmt.Fprintf(&b, "=== %s COMMIT MESSAGES (%s..%s) ===\n%s\n\n", tok, base, head, logOut)
		if b.Len() > limit {
			if err := fr.pass(over(b.Len())); err != nil {
				return m, err
			}
		}
	} else {
		leftOut = append(leftOut, "the commit messages")
		places = append(places, placed{line: strings.Count(b.String(), "\n") + 1, name: "the diff"})
	}
	// Each message again by itself, to be read for secrets one at a time.
	each, err := gitRead(root, "log", "--reverse", "--no-color", "--format=%B%x00", base+".."+head)
	if err != nil && err != errPastRead {
		return m, failed(err, "the commit messages")
	}
	m.commits = strings.Split(strings.TrimRight(each, "\x00\n"), "\x00\n")
	changes, diff, err := readChange(root, base, head, gitRead)
	if err != nil && err != errPastRead {
		// git's words for a command that was stopped repeat its paths, which
		// the names check has not judged.
		if ctx.Err() != nil {
			return m, stopped(ctx.Err())
		}
		return m, failed(err, "the diff")
	}
	if strings.Contains(diff, tok) {
		return m, forged()
	}
	// The diff's entries, in the order git gave them, begin on the line after
	// its marker.
	m.places = places
	line := strings.Count(b.String(), "\n") + 2
	for _, c := range changes {
		m.places = append(m.places, placed{line: line, name: strconv.Quote(c.path), path: c.path})
		line += strings.Count(c.diff, "\n")
	}
	fmt.Fprintf(&b, "=== %s DIFF (%s..%s) ===\n%s\n\n", tok, base, head, diff)
	m.diff = diff
	if fr.form {
		m.places = append(m.places, placed{line: strings.Count(b.String(), "\n") + 1, name: "the section to fill in"})
		writeForm(&b, tok, changes)
	}
	if b.Len() > limit {
		if err := fr.pass(over(b.Len())); err != nil {
			return m, err
		}
	}
	// Every path the change touches, deleted ones and both ends of a move
	// included, is judged by its name before anything is read for sending.
	var secret []string
	trusted := fr.trustedAt(base)
	fixtures := declaredFixtures(ctx, root, trusted)
	for _, c := range changes {
		for _, path := range []string{c.from, c.path} {
			if !slices.Contains(m.names, path) {
				m.names = append(m.names, path)
			}
		}
	}
	slices.Sort(m.names)
	// What is scanned for is not for the branch under review to say.
	if folder := linkedSettingFolder(ctx, root, trusted); folder != "" {
		return m, atHome(refuse(1, "%s, a folder of the scan settings, is a symbolic link in this checkout or in the branch's base commit, "+
			"so the settings cannot be compared; nothing was sent", folder))
	}
	if path := changedSetting(ctx, root, trusted); path != "" {
		if ctx.Err() != nil {
			return m, stopped(ctx.Err())
		}
		return m, atHome(refuse(1, "the scan setting %s on disk in this checkout is not what the branch's base commit holds, "+
			"an untracked or ignored copy included; nothing was sent", path))
	}
	for _, path := range m.names {
		if secretName(path, fixtures) {
			secret = append(secret, named(root, path))
		}
	}
	if len(secret) > 0 {
		return m, atHome(refuse(1, "the change touches %s, named like a file that holds a secret; nothing was sent; "+
			"a scanner catches only vendor-shaped tokens, so split it out of this branch or review it by hand; "+
			"a test key passes only where the repository's base .abcd/config.json lists it under land_review.fixture_paths",
			strings.Join(secret, ", ")))
	}
	if r := fr.allowed.withholds(root, m.names); r != nil {
		if err := fr.pass(r); err != nil {
			return m, err
		}
	}
	// One file, one section: where a file gave way to a folder, two readings of
	// the diff can each list the same entry.
	slices.SortStableFunc(changes, func(a, b *change) int { return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.status, b.status)) })
	changes = slices.CompactFunc(changes, func(a, b *change) bool { return a.path == b.path && a.status == b.status })
	var paths []string
	for _, c := range changes {
		if c.newMode != noMode {
			paths = append(paths, c.path)
		}
	}
	marked := generated(ctx, root, trusted, paths)
	var files []*touched
	var unsent []string
	causeInChange := false
	read := 0
	for _, c := range changes {
		if c.newMode == noMode {
			continue
		}
		path := c.path
		text, skip := fileText(ctx, root, head, path)
		if skip != "" {
			unsent = append(unsent, fmt.Sprintf("%s (%s)", named(root, path), skip))
			// A submodule has no blob to read; any other blob not given is a
			// read that failed, not the change.
			causeInChange = causeInChange || skip != unreadable || c.newMode == gitlinkMode
			continue
		}
		if read += len(text); read > maxReadTotalBytes {
			if err := fr.pass(inChange(refuse(2, "the touched files are over %d bytes in all, too much to check; nothing was sent", maxReadTotalBytes))); err != nil {
				return m, err
			}
			break
		}
		shown := markName(path)
		if strings.Contains(text, tok) || strings.Contains(shown, tok) {
			return m, forged()
		}
		lines := strings.Split(text, "\n")
		if lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		files = append(files, &touched{path: path, shown: shown, text: text, lines: lines,
			reduce: marked[path] || len(text) > printLimit, change: c})
	}
	if len(unsent) > 0 {
		r := refuse(1, "the review would judge less than the change: %s not sent as text; nothing was sent; "+
			"a file the model cannot be given is a file no review covers, so split it out of this branch or review it by hand",
			strings.Join(unsent, ", "))
		r.InChange = causeInChange
		if err := fr.pass(r); err != nil {
			return m, err
		}
	}
	before := 0
	for _, c := range changes {
		// A side whose lines the diff does not show leaves nothing of itself.
		if c.oldMode == noMode || c.oldMode == gitlinkMode || !strings.Contains(c.diff, "\n@@ ") {
			continue
		}
		raw, err := gitutil.RunCappedBytesAsStoredContext(ctx, root, "", maxOldBytes, "cat-file", "blob", c.oldID)
		if before += len(raw); err != nil || before > maxOldTotalBytes {
			r := refuse(1, "the text of %s before the change cannot be read whole to be scanned, and the diff shows lines of it; nothing was sent",
				named(root, c.from))
			r.InChange = err == nil || strings.Contains(err.Error(), "exceeded the")
			if err := fr.pass(r); err != nil {
				return m, err
			}
			continue
		}
		m.old = append(m.old, fileWhole{path: c.from, text: string(raw)})
	}
	// Where a folder holds the touched files, whole, none is printed here. Each
	// is still read, scanned and checked as a printed one is.
	if fr.apart {
		// The text of a file the diff shows no line of is printed, so that no
		// reader needs the folder, a tool or a name it can be asked by to have
		// it.
		line = strings.Count(b.String(), "\n") + 1
		headed := false
		for _, f := range files {
			m.files = append(m.files, fileWhole{path: f.path, shown: f.shown, text: f.text,
				unshown: f.text != "" && !f.change.headShown()})
			if f.change.headShown() {
				continue
			}
			if !headed {
				headed = true
				head := unshownHead(tok)
				b.WriteString(head)
				line += strings.Count(head, "\n")
			}
			s := whole(tok, f).text
			if f.text == "" {
				s = fmt.Sprintf("=== %s %s%s ===\n", tok, emptyMark, f.shown)
			}
			m.places = append(m.places, placed{line: line, name: strconv.Quote(f.path), path: f.path})
			line += strings.Count(s, "\n")
			b.WriteString(s)
		}
		if headed && b.Len() > limit {
			if err := fr.pass(over(b.Len())); err != nil {
				return m, err
			}
		}
		for _, c := range changes {
			m.gone = append(m.gone, c.path)
			// A moved file's old path is gone, a copied one's is not.
			if strings.HasPrefix(c.status, "R") {
				m.gone = append(m.gone, c.from)
			}
		}
		m.sent = b.String() + leftOutSection(tok, leftOut)
		return m, nil
	}
	b.WriteString("=== " + tok + " TOUCHED FILES, TEXT AT THE HEAD ===\n")
	head0 := b.String()
	list, err := fr.allowed.addable(ctx, root, head, m.names)
	if err != nil {
		if ctx.Err() != nil {
			return m, stopped(ctx.Err())
		}
		if err := fr.pass(err.(*Refusal)); err != nil {
			return m, err
		}
	}
	// The files are cut to fit room, which leaves spare besides; only what
	// does not fit in most is refused. The note of the listed files left out is
	// part of the request, so its smallest form is kept back first.
	note := list.noteRoom(tok, leftOut)
	most := limit - len(fr.instruct(head, tok)) - len(head0) - len(leftOutSection(tok, leftOut)) - note
	room := most - fr.spare

	// The largest go first, a tie by path, so the same branch is cut the same
	// way every time.
	bySize := slices.Clone(files)
	slices.SortFunc(bySize, func(x, y *touched) int {
		return cmp.Or(cmp.Compare(len(y.text), len(x.text)), cmp.Compare(x.path, y.path))
	})
	var sections map[*touched]section
	total := 0
	for _, around := range partContexts {
		sections, total = map[*touched]section{}, 0
		for _, f := range files {
			s := whole(tok, f)
			if f.reduce {
				s = reduced(tok, f, around)
			}
			sections[f] = s
			total += len(s.text)
		}
		for _, f := range bySize {
			if total <= room {
				break
			}
			if f.reduce {
				continue
			}
			if s := reduced(tok, f, around); len(s.text) < len(sections[f].text) {
				total += len(s.text) - len(sections[f].text)
				sections[f] = s
			}
		}
		if total <= room {
			break
		}
	}
	if total > most {
		r := refuse(2, "the review material is %d bytes, over the cap of %d, even with every touched file that can be cut sent as its changed parts; nothing was sent",
			limit-most+total, limit)
		if total <= most+note {
			r = refuse(2, "the change leaves no room under the cap of %d bytes to say which files the list of parts names are left out; nothing was sent",
				limit)
		}
		if err := fr.pass(inChange(r)); err != nil {
			return m, err
		}
	}
	// A reading already refused leaves files out, which this would report over
	// again as a cause of its own.
	if !fr.passed() {
		if path := untold(tok, changes, files, sections); path != "" {
			if err := fr.pass(inChange(refuse(2, "what is sent of %s cannot be said truly; nothing was sent", named(root, path)))); err != nil {
				return m, err
			}
		}
	}
	var sent strings.Builder
	sent.WriteString(head0)
	line = strings.Count(head0, "\n") + 1
	for _, f := range files {
		s := sections[f]
		m.places = append(m.places, placed{line: line, name: strconv.Quote(f.path), path: f.path})
		line += strings.Count(s.text, "\n")
		sent.WriteString(s.text)
		m.files = append(m.files, fileWhole{path: f.path, shown: f.shown, text: f.text})
		if s.part != nil {
			m.parts = append(m.parts, *s.part)
		}
	}
	// What the list adds takes only the room the change's own files left.
	more, err := addedFiles(ctx, root, head, tok, list, fixtures, room-total)
	if err != nil {
		if ctx.Err() != nil {
			return m, stopped(ctx.Err())
		}
		if err := fr.pass(err.(*Refusal)); err != nil {
			return m, err
		}
	}
	for i, f := range more.files {
		m.places = append(m.places, placed{line: line, name: strconv.Quote(f.path), path: f.path})
		line += strings.Count(more.sections[i], "\n")
		sent.WriteString(more.sections[i])
		m.files = append(m.files, f)
		m.addedNames = append(m.addedNames, f.path)
	}
	// The names of the added files left out are part of the request: where they
	// do not fit, a count stands in their place, before anything is judged too
	// large for them.
	left := leftOutSection(tok, append(slices.Clone(leftOut), more.left...))
	if more.count > 0 && total+more.bytes()+len(left)-len(leftOutSection(tok, leftOut)) > room+note {
		left = leftOutSection(tok, append(slices.Clone(leftOut), namesAsCount(more.count)))
	} else {
		m.addedNames = append(m.addedNames, more.paths...)
	}
	if left != "" {
		m.places = append(m.places, placed{line: line, name: "what was left out"})
		sent.WriteString(left)
	}
	m.sent = sent.String()
	return m, nil
}
