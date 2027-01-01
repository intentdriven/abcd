package runner

import (
	"context"
	"errors"
	"fmt"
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
// project's files as one commit holds them, and an effort and a model named for
// one launch (itd-2612090324132384).

// CodexProjectFolder is the folder below the launch's working folder that a
// review given the project finds it in. Codex loads AGENTS.md, its own
// settings and skills from the folder it starts in and the folders above it up
// to the git root, and that folder is the working folder, so nothing of the
// project's below it is loaded as instructions.
const CodexProjectFolder = "project"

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

// layCodexProject writes the files commit of repo holds into dir, a folder it
// makes: the bytes git stores, read as stored, so that no filter, hook or
// setting of the repository runs and no replacement stands in. A symbolic link
// is written as a plain file holding its target: nothing of the folder leads
// out of it, and the reader sees what the tree holds. A submodule is left out
// and never fetched. A tree over the bounds is refused before a file is
// written. It ends with ctx, whose deadline is the one the launch holds the
// profile to.
func (x *CodexCLI) layCodexProject(ctx context.Context, repo, commit, dir string) (err error) {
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
	files, err := codexTree(ctx, repo, commit, most, mostBytes)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return errors.New("the folder of the project's files could not be made")
	}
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
		got, err := gitutil.CatFileBatchContext(ctx, repo, objects, int(bytes)+128*n)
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
			if err := writeCodexFile(dir, files[i].path, o.Content); err != nil {
				return err
			}
		}
		files = files[n:]
	}
	return nil
}

// codexTree lists the files of commit's tree, refusing a path that would lie
// outside the folder or in a git folder, and a tree over the bounds.
func codexTree(ctx context.Context, repo, commit string, most int, mostBytes int64) ([]codexFile, error) {
	// git is ended at the bound: a small tree can expand to a listing far
	// longer than its objects.
	out, err := gitutil.RunKilledAtCapAsStoredContext(ctx, repo, maxCodexProjectListing,
		"ls-tree", "-r", "-z", "-l", "--full-tree", commit)
	switch {
	case errors.Is(err, gitutil.ErrOutputCapped):
		return nil, fmt.Errorf("the listing of the project's tree at %s is over the bound of %d bytes", commit, maxCodexProjectListing)
	case err != nil:
		return nil, errors.New("the project's tree at " + commit + " could not be listed")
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
		if len(files) == most {
			return nil, fmt.Errorf("the project at %s holds more than %d files", commit, most)
		}
		if bytes += size; bytes > mostBytes || bytes < 0 {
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
// of a tree may name one file on a volume that folds case.
func writeCodexFile(dir, path, content string) error {
	at := filepath.Join(dir, filepath.FromSlash(path))
	err := os.MkdirAll(filepath.Dir(at), 0o700)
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
