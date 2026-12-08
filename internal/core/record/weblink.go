package record

import (
	"net/url"
	"strings"

	"github.com/intentdriven/abcd/internal/core/github"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// webForms are the remote URL forms WebLink reads a github.com address from:
// https, and ssh in its URL and scp-like spellings.
var webForms = map[string]bool{"https": true, "ssh": true, "scp": true, "git+ssh": true, "ssh+git": true}

// WebLink is the address of rel, a repo-relative path, on origin's default
// branch at github.com, as this checkout last fetched it, for the record
// view's link. It is "" unless origin's URL is a github.com https or ssh URL
// naming one owner and one repository, the default branch resolves to one of
// origin's remote-tracking refs, and that ref's tree holds rel. It never
// fetches and never writes; every segment it puts in the address is escaped.
func WebLink(root, rel string) string {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, "..") {
		return ""
	}
	raw, err := gitutil.LocalGit(root, "config", "--get", "remote.origin.url")
	if err != nil {
		return ""
	}
	raw = strings.TrimSpace(raw)
	if r, ok := github.SplitRemote(raw); !ok || !r.OnGitHub() || !webForms[r.Form] {
		return ""
	}
	owner, name, err := github.ParseRemote(raw)
	if err != nil {
		return ""
	}
	ref := gitutil.TrackedDefaultBranch(root, "origin")
	branch, ok := strings.CutPrefix(ref, "refs/remotes/origin/")
	if !ok || branch == "" || branch == "HEAD" {
		return ""
	}
	if _, err := gitutil.LocalGit(root, "cat-file", "-e", ref+":"+rel); err != nil {
		return ""
	}
	return "https://" + github.Host + "/" + owner + "/" + name + "/blob/" + escapeSegments(branch) + "/" + escapeSegments(rel)
}

// escapeSegments is p with each slash-separated segment path-escaped.
func escapeSegments(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}
