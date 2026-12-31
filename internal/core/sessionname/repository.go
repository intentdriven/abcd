package sessionname

// repository.go says which repository a session's title names
// (iss-2612300933133935).

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// labelMax is the most of a folder's name a title carries, so that the session
// name and the version after it stay in sight. titleRepository holds a title to
// the same length.
const labelMax = 24

// label is a folder's name as a title carries it: made safe, since other
// sessions' models read titles in the session list (termsafe.PlainName), and
// cut short. "" when nothing of the name is left.
func label(folder string) string {
	return strings.TrimRight(termsafe.PlainName(folder, labelMax), "._-")
}

// Repository is the label of the main checkout's folder of the repository dir
// lies in, so a session in a linked worktree is named after the repository and
// not after the worktree. It is "" outside a git checkout, in a worktree with no
// main checkout to name (a bare repository's), and where git has not answered
// when ctx ends. It asks no remote.
func Repository(ctx context.Context, dir string) string {
	if dir == "" {
		return ""
	}
	top, err := gitutil.ToplevelContext(ctx, dir)
	if err != nil {
		return ""
	}
	if main, linked := gitutil.LinkedWorktree(top); linked {
		if main == "" {
			return ""
		}
		top = main
	}
	return label(filepath.Base(top))
}
