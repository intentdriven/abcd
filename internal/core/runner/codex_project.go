package runner

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex_project.go is what a Review may be given beyond the request: the
// project's files as one commit holds them with files laid over them, and an
// effort and a model named for one launch (itd-2612090324132384). A caller that
// launches no Codex writes the same folder with PlanProject.

// CodexProjectFolder is the folder below the launch's working folder that a
// review given the project finds it in. Codex loads AGENTS.md, its own
// settings and skills from the folder it starts in and the folders above it up
// to the git root, and that folder is the working folder, so nothing of the
// project's below it is loaded as instructions.
const CodexProjectFolder = "project"

// ProjectOverlay is what a folder of a project holds over the commit it is laid
// from.
type ProjectOverlay struct {
	// Gone are paths of the commit that are not laid.
	Gone []string
	// Files are written as given, each in place of whatever the commit holds at
	// its path.
	Files []ProjectFile
}

// ProjectFile is one file of an overlay: its path and its text.
type ProjectFile struct{ Path, Content string }

// CodexEfforts are the reasoning efforts a review may ask for, least first:
// the named levels of ReasoningEffort in codex's source at tag rust-v0.180.0
// (codex-rs/protocol/src/openai_models.rs), ultra and persistent apart. Those
// two change what a run does and not only how hard the model thinks, handing
// work to further agents (core/src/session/multi_agents.rs) and giving a turn a
// budget to keep going on (core/src/session/time_reminder.rs). Which of these a
// model takes is the model's own, and one it does not take fails the run.
var CodexEfforts = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

// The most of a project a review is given. A tree over either is refused before
// anything is sent.
const (
	maxCodexProjectFiles = 50_000
	maxCodexProjectBytes = 512 << 20
)

// MaxCodexProjectFiles is the most files a laid project folder holds, for a
// reader that lists one.
const MaxCodexProjectFiles = maxCodexProjectFiles

const (
	// maxCodexProjectListing bounds git's listing of the tree.
	maxCodexProjectListing = 16 << 20
	// codexProjectBatch is how many bytes of files are read from git at once; a
	// larger file is read alone.
	codexProjectBatch = 32 << 20
	// codexProjectStdout bounds the event stream of a run that reads the
	// project, which holds what each of its commands printed.
	codexProjectStdout = 128 << 20
)

// CodexEffort refuses an effort that is none of CodexEfforts.
func CodexEffort(effort string) error {
	if slices.Contains(CodexEfforts, effort) {
		return nil
	}
	return fmt.Errorf("%q is not an effort codex is asked for; it is one of %s",
		termsafe.Sanitize(layered.BoundKey(effort)), strings.Join(CodexEfforts, ", "))
}

// ModelNamed is the model a review named given, openai/<model> or the bare
// name, asks for, held to what runner.codex.model passes, on the settings as x
// read them.
func (x *CodexCLI) ModelNamed(given string) (string, error) { return codexModelNamed(x.config, given) }

// codexModelNamed is ModelNamed on the settings c holds.
func codexModelNamed(c *Config, given string) (string, error) {
	route := given
	if !strings.Contains(route, "/") {
		route = codexVendor + "/" + route
	}
	// The name stands on codex's command line, where a leading hyphen is a flag.
	model := strings.TrimPrefix(route, codexVendor+"/")
	if strings.HasPrefix(model, "-") {
		return "", errNotPlainRoute
	}
	if err := admitCodexModel(c, codexVendor, route); err != nil {
		return "", err
	}
	return model, nil
}

// codexReviewArgs is codexArgs with the effort a review names.
func codexReviewArgs(work, answer, model, effort string) []string {
	args := codexArgs(work, answer, model)
	if effort != "" {
		args = slices.Insert(args, len(args)-1, "--effort", effort)
	}
	return args
}

// codexFile is one file of the tree to be laid out.
type codexFile struct {
	path, object string
	size         int64
}

// errCodexProjectStopped is a launch given the project whose context ended
// before codex was started.
var errCodexProjectStopped = errors.New("the launch with the project was stopped before codex was started")

// Project is the folder a review is given: the files of one commit with an
// overlay laid on them, listed and within the bounds, and not yet written.
type Project struct {
	repo string
	// files are the commit's files that are laid, and over the overlay's.
	files []codexFile
	over  []ProjectFile
	// sha256Names says the repository names its objects with SHA-256.
	sha256Names bool
}

// PlanProject lists the folder of commit of repo with over laid on it, refusing
// a path that would lie outside the folder and a folder over the bounds.
func PlanProject(ctx context.Context, repo, commit string, over ProjectOverlay) (*Project, error) {
	return planProject(ctx, repo, commit, over, maxCodexProjectFiles, maxCodexProjectBytes)
}

// planProject is PlanProject within most files and mostBytes bytes, the
// overlay's counted with the commit's.
func planProject(ctx context.Context, repo, commit string, over ProjectOverlay, most int, mostBytes int64) (*Project, error) {
	replaced := map[string]bool{}
	for _, path := range over.Gone {
		replaced[path] = true
	}
	var bytes int64
	for _, f := range over.Files {
		if !codexPath(f.Path) {
			return nil, fmt.Errorf("the change holds the path %s, which git would not check out, so the project is not given",
				termsafe.SanitizeLine(f.Path))
		}
		replaced[f.Path] = true
		bytes += int64(len(f.Content))
	}
	if len(over.Files) > most {
		return nil, fmt.Errorf("the project with the change holds more than %d files", most)
	}
	if bytes > mostBytes {
		return nil, fmt.Errorf("the project with the change holds more than %d bytes", mostBytes)
	}
	files, err := codexTree(ctx, repo, commit, replaced, most, most-len(over.Files), mostBytes, mostBytes-bytes)
	if err != nil {
		return nil, err
	}
	return &Project{repo: repo, files: files, over: over.Files, sha256Names: len(commit) == 2*sha256.Size}, nil
}

// Digest names what the folder holds: every path and the name git gives the
// bytes laid there, in the paths' order. Two folders with one digest hold the
// same files.
func (p *Project) Digest() string {
	lines := make([]string, 0, len(p.files)+len(p.over))
	for _, f := range p.files {
		lines = append(lines, f.path+"\x00"+f.object+"\x00")
	}
	for _, f := range p.over {
		var h hash.Hash
		if p.sha256Names {
			h = sha256.New()
		} else {
			h = sha1.New() // #nosec G401 -- git's own name for a blob in a SHA-1 repository
		}
		fmt.Fprintf(h, "blob %d\x00%s", len(f.Content), f.Content)
		lines = append(lines, f.Path+"\x00"+hex.EncodeToString(h.Sum(nil))+"\x00")
	}
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "")))
	return hex.EncodeToString(sum[:])
}

// Lay writes the folder into dir, which it makes: the commit's bytes as git
// stores them, read as stored, so that no filter, hook or setting of the
// repository runs and no replacement stands in, and then the overlay's. A
// symbolic link is written as a plain file holding its target: nothing of the
// folder leads out of it, and the reader sees what the tree holds. A submodule
// is left out and never fetched.
func (p *Project) Lay(ctx context.Context, dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return errors.New("the folder of the project's files could not be made")
	}
	files, made := p.files, map[string]bool{}
	for len(files) > 0 {
		n, bytes := 1, files[0].size
		for n < len(files) && bytes+files[n].size <= codexProjectBatch {
			bytes += files[n].size
			n++
		}
		objects := make([]string, n)
		for i, f := range files[:n] {
			objects[i] = f.object
		}
		// Each answer of the batch adds its header line and a line break.
		got, err := gitutil.CatFileBatchContext(ctx, p.repo, objects, int(bytes)+128*n)
		if err != nil {
			return errors.New("the project's files could not be read from git")
		}
		for i, o := range got {
			if err := ctx.Err(); err != nil {
				return err
			}
			if o.Missing || o.Type != "blob" || int64(len(o.Content)) != files[i].size {
				return fmt.Errorf("git did not give the file %s as its tree lists it", termsafe.SanitizeLine(files[i].path))
			}
			if err := writeCodexFile(dir, files[i].path, o.Content, made); err != nil {
				return err
			}
		}
		files = files[n:]
	}
	for _, f := range p.over {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := writeCodexFile(dir, f.Path, f.Content, made); err != nil {
			return err
		}
	}
	return nil
}

// layCodexProject lays the folder of commit of repo with over on it into dir,
// and returns its digest. A tree over the bounds is refused before a file is
// written. It ends with ctx, whose deadline is the one the launch holds the
// profile to.
func (x *CodexCLI) layCodexProject(ctx context.Context, repo, commit string, over ProjectOverlay, dir string) (digest string, err error) {
	// A git that ctx ended fails as a broken one does, so where ctx has ended
	// that is what is said, whichever step saw it.
	defer func() {
		if err == nil {
			return
		}
		switch ctx.Err() {
		case context.Canceled:
			err = errCodexProjectStopped
		case context.DeadlineExceeded:
			err = errors.New("the project's files were not laid out within the time this launch holds the codex profile for")
		}
	}()
	most, mostBytes := x.projectFiles, x.projectBytes
	if most == 0 {
		most = maxCodexProjectFiles
	}
	if mostBytes == 0 {
		mostBytes = maxCodexProjectBytes
	}
	p, err := planProject(ctx, repo, commit, over, most, mostBytes)
	if err != nil {
		return "", err
	}
	if err := p.Lay(ctx, dir); err != nil {
		return "", err
	}
	return p.Digest(), nil
}

// codexTree lists the files of commit's tree that are not replaced, refusing a
// path that would lie outside the folder or in a git folder, and a tree with
// more of them than room files or roomBytes bytes; most and mostBytes are the
// bounds a refusal names.
func codexTree(ctx context.Context, repo, commit string, replaced map[string]bool, most, room int, mostBytes, roomBytes int64) ([]codexFile, error) {
	// A small tree can expand to a listing far longer than its objects: the
	// bound refuses it, and ctx's deadline is what ends a git still writing one.
	out, err := gitutil.RunCappedBytesAsStoredContext(ctx, repo, "", maxCodexProjectListing,
		"ls-tree", "-r", "-z", "-l", "--full-tree", commit)
	if err != nil {
		return nil, errors.New("the project's tree at " + commit + " could not be listed, or its listing is over the bound")
	}
	var files []codexFile
	var bytes int64
	for _, record := range strings.Split(string(out), "\x00") {
		if record == "" {
			continue
		}
		meta, path, ok := strings.Cut(record, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 4 {
			return nil, errors.New("git listed the project's tree in a form abcd does not read")
		}
		// A submodule is a commit of another repository.
		if fields[1] == "commit" {
			continue
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil || size < 0 || fields[1] != "blob" || !gitutil.IsFullSHA(fields[2]) {
			return nil, errors.New("git listed the project's tree in a form abcd does not read")
		}
		if !codexPath(path) {
			return nil, fmt.Errorf("the tree holds the path %s, which git would not check out, so the project is not given",
				termsafe.SanitizeLine(path))
		}
		if replaced[path] {
			continue
		}
		if len(files) == room {
			return nil, fmt.Errorf("the project at %s holds more than %d files", commit, most)
		}
		if bytes += size; bytes > roomBytes || bytes < 0 {
			return nil, fmt.Errorf("the project at %s holds more than %d bytes", commit, mostBytes)
		}
		files = append(files, codexFile{path: path, object: fields[2], size: size})
	}
	return files, nil
}

// codexPath reports whether a tree's path names a file below the folder and in
// no git folder.
func codexPath(path string) bool {
	if !filepath.IsLocal(path) {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." || strings.EqualFold(part, ".git") {
			return false
		}
	}
	return true
}

// writeCodexFile writes one file below dir, and never over another: two paths
// of a tree may name one file, or one folder, on a volume that folds case. made
// holds the folders this laying made, by the names it made them under: one that
// stands already under a name not in it is another path's folder.
func writeCodexFile(dir, path, content string, made map[string]bool) error {
	at := filepath.Join(dir, filepath.FromSlash(path))
	parts := strings.Split(path, "/")
	var err error
	for i, folder := 0, dir; i < len(parts)-1 && err == nil; i++ {
		folder = filepath.Join(folder, parts[i])
		if !made[folder] {
			err = os.Mkdir(folder, 0o700)
			made[folder] = err == nil
		}
	}
	if err == nil {
		var f *os.File
		f, err = os.OpenFile(at, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- below the launch's own new folder (codexPath)
		if err == nil {
			_, err = f.WriteString(content)
			err = errors.Join(err, f.Close())
		}
	}
	switch {
	case err == nil:
		return nil
	case errors.Is(err, fs.ErrExist) || errors.Is(err, syscall.ENOTDIR):
		return fmt.Errorf("the tree holds two paths that are one file on this volume, %s among them, so the project is not given",
			termsafe.SanitizeLine(path))
	}
	return fmt.Errorf("the project's file %s could not be written", termsafe.SanitizeLine(path))
}
