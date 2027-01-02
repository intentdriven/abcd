package ahoy

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/mdrecord"
)

// A part the front page already has in the project's own form is neither
// offered nor written (iss-2612301119066587). Only the owner's own words are
// read: abcd's marked parts, code and comments are blanked first, and a part
// abcd's mark is already on is not judged this way.

// readmeOwnReason is why such a part is left out.
const readmeOwnReason = "README.md already has its own"

var (
	ownHTMLCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	// ownImageRe is a Markdown image with an inline address, ownRefImageRe one
	// naming a link reference.
	ownImageRe    = regexp.MustCompile(`!\[([^\]]*)\]\(\s*<?([^)\s>]+)`)
	ownRefImageRe = regexp.MustCompile(`!\[([^\]]*)\]\[([^\]]*)\]`)
	ownRefDefRe   = regexp.MustCompile(`(?m)^ {0,3}\[([^\]]+)\]:[ \t]*<?([^\s>]+)`)
	ownImgTagRe   = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	ownSrcRe      = regexp.MustCompile(`(?i)\bsrc\s*=\s*["']([^"']*)["']`)
	ownAltRe      = regexp.MustCompile(`(?i)\balt\s*=\s*["']([^"']*)["']`)
	// ownLinkedImageRe is a Markdown image that is itself a link, to an inline
	// address or a reference; ownAnchorRe an HTML link and what it holds.
	ownLinkedImageRe = regexp.MustCompile(`\[!\[[^\]]*\](?:\([^)]*\)|\[[^\]]*\])\](?:\(\s*<?([^)\s>]+)|\[([^\]]*)\])`)
	ownAnchorRe      = regexp.MustCompile(`(?is)<a\b[^>]*?\bhref\s*=\s*["']([^"']*)["'][^>]*>(.*?)</a>`)
	ownLinkRe        = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)`)
	ownHrefRe        = regexp.MustCompile(`(?i)\bhref\s*=\s*["']([^"']*)["']`)

	ownLicenceHeadingRe = regexp.MustCompile(`(?im)^ {0,3}#{1,6}[ \t]+[^A-Za-z\n]*(?:the )?licen[cs](?:e|es|ing)\b|<h[1-6]\b[^>]*>[^A-Za-z<]*licen[cs]`)
	ownLicenceFileRe    = regexp.MustCompile(`(?i)^(?:licen[cs]e|copying)(?:[._-][a-z0-9.-]+)?$`)
	ownLicensedRe       = regexp.MustCompile(`(?i)\b(?:licensed|released) under\b`)
	ownContentsRe       = regexp.MustCompile(`(?im)^ {0,3}#{1,6}[ \t]+[^A-Za-z\n]*(?:table of )?contents\b`)
)

// readmeOwn is README.md read for what its owner wrote.
type readmeOwn struct {
	// text is the page with abcd's parts, code and comments blanked.
	text string
	// marked names every part abcd's mark is on.
	marked map[string]bool
}

// blankBytes overwrites b[start:end] with spaces, keeping its line endings.
func blankBytes(b []byte, start, end int) {
	for i := start; i < end && i < len(b); i++ {
		if b[i] != '\n' && b[i] != '\r' {
			b[i] = ' '
		}
	}
}

// liveHTML is content with its fenced code, comment blocks and code spans
// blanked, byte for byte the same length.
func liveHTML(content []byte) []byte {
	out := slices.Clone(content)
	lines, starts, ends := markerLines(content)
	mask := mdrecord.Mask(lines)
	for i, ln := range lines {
		if mask[i] != 0 {
			blankBytes(out, starts[i], ends[i])
			continue
		}
		for _, r := range mdrecord.CodeSpanRanges(ln) {
			blankBytes(out, starts[i]+r[0], starts[i]+r[1])
		}
	}
	for _, m := range ownHTMLCommentRe.FindAllIndex(out, -1) {
		blankBytes(out, m[0], m[1])
	}
	return out
}

func readOwn(content []byte) readmeOwn {
	o := readmeOwn{marked: map[string]bool{}}
	doc := parseReadmeParts(content)
	page := slices.Clone(content)
	for _, p := range doc.parts {
		o.marked[p.Name] = true
		start, end := doc.spanBytes(content, p)
		blankBytes(page, start, end)
	}
	for _, f := range doc.faults {
		o.marked[f.Name] = true
	}
	o.text = string(liveHTML(page))
	return o
}

// sameRepo reports whether the address u is about this repository: a relative
// one, or one naming repo ("owner/name"). With no repository known, any.
func sameRepo(u, repo string) bool {
	if !strings.Contains(u, "://") && !strings.HasPrefix(u, "//") {
		return true
	}
	return repo == "" || strings.Contains(strings.ToLower(u), strings.ToLower(repo))
}

type ownImage struct{ alt, src string }

func (o readmeOwn) refs() map[string]string {
	refs := map[string]string{}
	for _, m := range ownRefDefRe.FindAllStringSubmatch(o.text, -1) {
		refs[strings.ToLower(m[1])] = m[2]
	}
	return refs
}

func (o readmeOwn) images() []ownImage {
	var out []ownImage
	for _, m := range ownImageRe.FindAllStringSubmatch(o.text, -1) {
		out = append(out, ownImage{alt: m[1], src: m[2]})
	}
	refs := o.refs()
	for _, m := range ownRefImageRe.FindAllStringSubmatch(o.text, -1) {
		name := m[2]
		if name == "" {
			name = m[1]
		}
		out = append(out, ownImage{alt: m[1], src: refs[strings.ToLower(name)]})
	}
	for _, tag := range ownImgTagRe.FindAllString(o.text, -1) {
		var img ownImage
		if m := ownSrcRe.FindStringSubmatch(tag); m != nil {
			img.src = m[1]
		}
		if m := ownAltRe.FindStringSubmatch(tag); m != nil {
			img.alt = m[1]
		}
		out = append(out, img)
	}
	return out
}

// imageLinks is the address each linked image leads to.
func (o readmeOwn) imageLinks() []string {
	var out []string
	refs := o.refs()
	for _, m := range ownLinkedImageRe.FindAllStringSubmatch(o.text, -1) {
		if m[1] != "" {
			out = append(out, m[1])
		} else {
			out = append(out, refs[strings.ToLower(m[2])])
		}
	}
	for _, m := range ownAnchorRe.FindAllStringSubmatch(o.text, -1) {
		if strings.Contains(strings.ToLower(m[2]), "<img") {
			out = append(out, m[1])
		}
	}
	return out
}

// links is every address the owner's words link.
func (o readmeOwn) links() []string {
	var out []string
	for _, re := range []*regexp.Regexp{ownLinkRe, ownHrefRe} {
		for _, m := range re.FindAllStringSubmatch(o.text, -1) {
			out = append(out, m[1])
		}
	}
	for _, u := range o.refs() {
		out = append(out, u)
	}
	return out
}

func containsAny(s string, parts ...string) bool {
	return slices.ContainsFunc(parts, func(p string) bool { return strings.Contains(s, p) })
}

// has reports whether the page already carries the part name in the owner's
// own form. repo is "owner/name" on the forge, or "", and body is what abcd
// would write, which the links are compared with.
func (o readmeOwn) has(name, repo, body string) bool {
	if o.marked[name] {
		return false
	}
	switch name {
	case "release-badge":
		return slices.ContainsFunc(o.images(), func(i ownImage) bool {
			return sameRepo(i.src, repo) && containsAny(strings.ToLower(i.src),
				"/github/v/release/", "/github/release/", "/github/v/tag/", "/github/release-date")
		}) || slices.ContainsFunc(o.imageLinks(), func(u string) bool {
			return sameRepo(u, repo) && slices.Contains(strings.Split(strings.ToLower(u), "/"), "releases")
		})
	case "build-badge":
		return slices.ContainsFunc(o.images(), func(i ownImage) bool {
			src := strings.ToLower(i.src)
			workflow := strings.Contains(src, "workflows/") && strings.Contains(src, "badge.svg")
			return sameRepo(i.src, repo) && (workflow || containsAny(src, "/github/actions/workflow/status/",
				"/github/workflow/status/", "/github/checks-status/", "/github/check-runs/", "travis-ci.", "circleci.com/"))
		})
	case "abcd-badge":
		return slices.ContainsFunc(o.images(), func(i ownImage) bool {
			src, alt := strings.ToLower(i.src), strings.ToLower(i.alt)
			return (strings.Contains(src, "/badge/") && strings.Contains(src, "abcd") && strings.Contains(src, "managed")) ||
				containsAny(alt, "managed with abcd", "managed by abcd")
		})
	case "licence":
		return ownLicenceHeadingRe.MatchString(o.text) || ownLicensedRe.MatchString(o.text) ||
			slices.ContainsFunc(o.links(), func(u string) bool {
				file, _, _ := strings.Cut(u, "#")
				return sameRepo(u, repo) && ownLicenceFileRe.MatchString(path.Base(file))
			}) || slices.ContainsFunc(o.images(), func(i ownImage) bool {
			src := strings.ToLower(i.src)
			return containsAny(src, "/badge/license", "/badge/licence", "/github/license/")
		})
	case "links":
		return o.linksAll(repo, body)
	case "contents":
		return ownContentsRe.MatchString(o.text) || o.anchorsSections()
	}
	return false
}

// linksAll reports whether every file body links is already linked.
func (o readmeOwn) linksAll(repo, body string) bool {
	targets := ownLinkRe.FindAllStringSubmatch(body, -1)
	links := o.links()
	for _, t := range targets {
		want := t[1]
		if !slices.ContainsFunc(links, func(u string) bool {
			u, _, _ = strings.Cut(u, "#")
			if strings.Contains(u, "://") {
				return sameRepo(u, repo) && strings.HasSuffix(u, "/"+want)
			}
			return strings.TrimPrefix(strings.TrimPrefix(u, "./"), "/") == want
		}) {
			return false
		}
	}
	return len(targets) > 0
}

// anchorsSections reports whether the page links two or more of its own
// level-two headings, which is a table of contents whatever it is headed.
func (o readmeOwn) anchorsSections() bool {
	sections := map[string]bool{}
	for _, ln := range strings.Split(o.text, "\n") {
		if m := atxHeadingRe.FindStringSubmatch(strings.TrimRight(ln, "\r")); m != nil && len(m[1]) == 2 {
			text, unmask := headingText(m[2])
			sections["#"+headingSlug(unmask(text, true))] = true
		}
	}
	linked := map[string]bool{}
	for _, u := range o.links() {
		if u = strings.ToLower(u); sections[u] {
			linked[u] = true
		}
	}
	return len(linked) > 1
}

// ownPage is the repository's README.md read for its owner's words, once per
// derivation; a README abcd cannot read has none.
func (r *readmeSource) ownPage() readmeOwn {
	if r.own == nil {
		data, err := readInRoot(r.root, readmeFileName)
		if err != nil {
			data = nil
		}
		o := readOwn(data)
		r.own = &o
	}
	return *r.own
}

// repoName is "owner/name" of the origin remote, or "".
func (r *readmeSource) repoName() string {
	f, why := r.forgeRemote()
	if why != "" {
		return ""
	}
	return f.Owner + "/" + f.Name
}

// readmeOwnParts names the parts the page already has in its own form, in the
// fixed order.
func readmeOwnParts(cwd, vis string) []string {
	var out []string
	for _, d := range deriveReadmeParts(cwd, readmeSettings{Parts: readmePartOrder, Visibility: vis}) {
		if d.Own {
			out = append(out, d.Name)
		}
	}
	return out
}

// readmeOwnLead opens the report's sentence about those parts.
const readmeOwnLead = "abcd leaves these out of README.md, which already has them: "

// readmeOwnNote is what the report says of the parts names, left to the page's
// own form, or "".
func readmeOwnNote(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return readmeOwnLead + readmePartPhrase(names) + "."
}

func isOwnNote(s string) bool { return strings.HasPrefix(s, readmeOwnLead) }

// chosenOwnNote is readmeOwnNote over the chosen parts the page already has.
func chosenOwnNote(cwd string, chosen []string, vis string) string {
	return readmeOwnNote(slices.DeleteFunc(readmeOwnParts(cwd, vis), func(name string) bool {
		return !slices.Contains(chosen, name)
	}))
}
