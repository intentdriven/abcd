package writewall

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// WorksEnv carries, to what a gate starts under the wall, the checkouts and git
// folders it let through, one to a line, so that the proof inside leaves off the
// list what that gate left off.
const WorksEnv = "ABCD_PROTECT_WORKS"

// CheckoutOf is the checkout that holds dir, with its git folders: its own and
// the one its worktrees share. root is "" where there is none or it could not be
// looked up; an error comes with what was found.
func CheckoutOf(dir string) (root string, gitFolders []string, err error) {
	root, err = gitutil.CheckoutRoot(dir, "the write protection")
	if err != nil {
		if gitutil.RepoShapedRoot(dir) == "" {
			err = nil // no checkout there is no failed lookup
		}
		return "", nil, err
	}
	own, err := gitutil.Run(root, "rev-parse", "--absolute-git-dir")
	if err == nil && own != "" {
		gitFolders = append(gitFolders, own)
	}
	common, lost := gitutil.CommonDir(root)
	if lost == nil && common != "" {
		if !filepath.IsAbs(common) {
			common = filepath.Join(root, common)
		}
		gitFolders = append(gitFolders, common)
	}
	return root, gitFolders, errors.Join(err, lost)
}

// Works is what r lets through, as WorksEnv carries it.
func (r Request) Works() string {
	folders := slices.Concat([]string{r.Checkout}, r.GitFolders, r.Also)
	return strings.Join(slices.DeleteFunc(folders, func(f string) bool { return f == "" }), "\n")
}

// ProofRequest is what the write proof builds its list from, started in dir
// inside a gated run: dir's checkout and its git folders, as the gate takes its
// own, and what the gate says it let through besides (WorksEnv), as the second
// checkout a make -C named. A place left off the list for meeting any of them is
// named by the proof as not tried.
func ProofRequest(dir string, homes []string, homesErr error, getenv func(string) string) Request {
	r := Request{Homes: homes, HomesErr: homesErr, Getenv: getenv}
	// A lookup that fails leaves off less, and a try made at what the gate let
	// through then gets through and is said.
	r.Checkout, r.GitFolders, _ = CheckoutOf(dir)
	if works := r.getenv(WorksEnv); works != "" {
		r.Also = strings.Split(works, "\n")
	}
	return r
}
