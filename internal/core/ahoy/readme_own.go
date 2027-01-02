package ahoy

import (
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/mdrecord"
)

// Setup leaves out a README part whose job the owner's own text already does
// (iss-2612301119066587). Only that text is read: abcd's marked parts, code
// and comments are blanked first, and a part abcd's mark is already on is not
// judged this way.

// readmeOwnReason is why such a part is left out.
const readmeOwnReason = "README.md already has its own"

// ownLicenceTitle is the words of a licence heading, after any mark or number
// before them. A licence or contents heading is one about that and nothing
// else: "License keys", "License-key setup" and "Contents of the archive" are
// about other things. A licence heading may name a companion of a licence
// ("License and copyright"), and no other subject.
const ownLicenceTitle = `[^A-Za-z<\n]*(?:the )?licen[cs](?:e|es|ing)` +
	`(?:[ \t]+(?:information|terms)|[ \t]*(?:and|&|&amp;)[ \t]*(?:copyright|copying|credits|attribution|notices?|acknowledge?ments?|contribut(?:ing|ions)|trademarks?|warranty|disclaimer))?` +
	`[ \t]*(?:[:(\[|#<–—]|-(?:[ \t]|\r?$)|\r?$)`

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

	// Each is matched against a heading's words (readmeHeadings), and the
	// licence one against what follows an HTML heading's tag too.
	ownLicenceHeadingRe     = regexp.MustCompile(`(?im)^` + ownLicenceTitle)
	ownLicenceHTMLHeadingRe = regexp.MustCompile(`(?im)<h[1-6]\b[^>]*>` + ownLicenceTitle)
	ownContentsRe           = regexp.MustCompile(`(?i)^[^A-Za-z\n]*(?:table of )?contents[ \t]*(?:[:(#]|$)`)
	ownLicenceFileRe        = regexp.MustCompile(`(?i)^(?:licen[cs]e|copying)(?:[._-][a-z0-9.-]+)?$`)
	// ownUpToForgeRe is how a page links a file through the forge's own view
	// of the repository ("../../blob/main/LICENSE").
	ownUpToForgeRe = regexp.MustCompile(`^(?:\.\./)+(?:-/)?(?:blob|raw|tree)/[^/]+/`)
	// ownSectionLinkRe is a link to a heading of the same page, in Markdown or
	// HTML; ownListItemRe opens a list item; ownNavFillerRe is what stands
	// between the links of a line that is nothing but links.
	ownSectionLinkRe = regexp.MustCompile(`(?i)\[[^\]]*\]\(\s*<?(#[^)\s>]*)>?\s*\)|<a\b[^>]*?\bhref\s*=\s*["'](#[^"']*)["'][^>]*>.*?</a>`)
	ownListItemRe    = regexp.MustCompile(`^[ \t]*(?:[-*+]|\d+[.)])[ \t]+`)
	ownNavFillerRe   = regexp.MustCompile(`(?i)</?(?:p|div|nav|center|sub|sup|br|strong|b)\b[^>]*>|&nbsp;|&middot;|[ \t\r·•|/,*_\[\]–—-]+`)
)

// ownLicensedRe is a sentence saying what this project is licensed under: one
// that opens with it, or whose subject is the project, and names a licence.
// "It" is no such subject: it may as well be a font the sentence before names.
// repo is "owner/name" or "".
func ownLicensedRe(repo string) *regexp.Regexp {
	subject := `this[ \t]+(?:project|repository|repo|software|library|tool|code|package|program|work)`
	if _, name, ok := strings.Cut(repo, "/"); ok && name != "" {
		subject += "|" + regexp.QuoteMeta(name)
	}
	return regexp.MustCompile(`(?im)(?:^[ \t>*_-]*|[.!?][ \t]+)(?:(?:` + subject + `)[ \t]+is[ \t]+)?(?:licen[cs]ed|released)[ \t\r\n]+under\b` +
		`[^.\n]{0,60}?(?:licen[cs]e|\b(?:MIT|Apache|BSD|MPL|LGPL|AGPL|GPL|ISC|Unlicense|CC0|CC[ -]BY|EUPL)\b)`)
}

var (
	// ownBlockStartRe opens a line that does not carry on the one above: a
	// heading or the rule under one, a list item, a table row or a tag. A
	// fence opener does not either, and which line is one is mdrecord's to say.
	ownBlockStartRe = regexp.MustCompile(`^(?:#|[-*+][ \t]|[0-9]+[.)][ \t]|[-=]+$|\||<)`)
	// ownBlockEndRe is a line the one below does not carry on: a heading, a
	// line ending in a tag, a rule, or a row of images and badges.
	ownBlockEndRe = regexp.MustCompile(`^(?:#.*|.*>|[-=*_ ]+|\[?!\[.*[)\]])$`)
)

// unwrapped is text with the lines of each paragraph joined, so a sentence
// reads the same wherever its lines break.
func unwrapped(text string) string {
	var b strings.Builder
	prev, quoted := "", false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		body := strings.TrimSpace(line)
		inQuote := strings.HasPrefix(body, ">")
		body = strings.TrimSpace(strings.TrimLeft(body, "> "))
		if prev != "" && body != "" && (quoted || !inQuote) &&
			!ownBlockStartRe.MatchString(body) && !mdrecord.OpensFence(body, mdrecord.TopLevel) &&
			!ownBlockEndRe.MatchString(prev) {
			b.WriteString(" " + body)
		} else {
			b.WriteString("\n" + line)
			quoted = inQuote
		}
		prev = body
	}
	return b.String()
}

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
	live := liveHTML(page)
	blankIndentedCode(live)
	o.text = string(live)
	return o
}

// blankIndentedCode blanks the lines shown as code by their indent: indented
// lines after a blank one, outside a list, whose indented lines are its own
// text.
func blankIndentedCode(content []byte) {
	lines, starts, ends := markerLines(content)
	apart, list, code := true, false, false
	for i, ln := range lines {
		switch {
		case strings.TrimSpace(ln) == "":
			apart = true
			continue
		case indentedCodeRe.MatchString(ln):
			if code = !list && (apart || code); code {
				blankBytes(content, starts[i], ends[i])
			}
		default:
			code = false
			list = ownListItemRe.MatchString(ln) || list && !apart
		}
		apart = false
	}
}

// sameRepo reports whether the address u is about this repository: a relative
// one, or one naming repo ("owner/name") whole, so that acme/tool is not
// acme/tool-docs. With no repository known, any.
func sameRepo(u, repo string) bool {
	if !strings.Contains(u, "://") && !strings.HasPrefix(u, "//") {
		return true
	}
	if repo == "" {
		return true
	}
	return regexp.MustCompile(`(?i)[/:=]` + regexp.QuoteMeta(repo) + `(?:\.(?:git|svg|png))?(?:[/?#&]|$)`).MatchString(u)
}

// ownFile is the path from the repository's root of the file of this
// repository the address u leads to, or "" where it leads elsewhere, or where
// no repository is known to judge an address on a forge by.
func ownFile(u, repo string) string {
	u, _, _ = strings.Cut(u, "#")
	u, _, _ = strings.Cut(u, "?")
	if strings.Contains(u, "://") || strings.HasPrefix(u, "//") {
		if repo == "" {
			return ""
		}
		view := regexp.MustCompile(`(?i)^(?:[a-z][a-z0-9+.-]*:)?//[^/]+/` + regexp.QuoteMeta(repo) +
			`(?:\.git)?/(?:-/)?(?:(?:blob|raw|tree)/)?[^/]+/([^/]+)$`)
		m := view.FindStringSubmatch(u)
		if m == nil {
			return ""
		}
		return m[1]
	}
	u = ownUpToForgeRe.ReplaceAllString(u, "")
	return strings.TrimPrefix(strings.TrimPrefix(u, "./"), "/")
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
	// A definition is a link only where the page uses it.
	prose := strings.ToLower(ownRefDefRe.ReplaceAllString(o.text, ""))
	for name, u := range o.refs() {
		if strings.Contains(prose, "["+name+"]") {
			out = append(out, u)
		}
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
			return sameRepo(u, repo) && ownReleaseLink(u)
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
		return o.heads(ownLicenceHeadingRe) || ownLicenceHTMLHeadingRe.MatchString(o.text) ||
			ownLicensedRe(repo).MatchString(unwrapped(o.text)) ||
			slices.ContainsFunc(o.links(), func(u string) bool {
				// The project's own licence file stands at its root.
				return ownLicenceFileRe.MatchString(ownFile(u, repo))
			}) || slices.ContainsFunc(o.images(), func(i ownImage) bool {
			// A badge that names a licence outright is the owner's statement;
			// one the forge works out is about the repository it names.
			src := strings.ToLower(i.src)
			return containsAny(src, "/badge/license", "/badge/licence") ||
				strings.Contains(src, "/github/license/") && sameRepo(i.src, repo)
		})
	case "links":
		return o.linksAll(repo, body)
	case "contents":
		return o.heads(ownContentsRe) || o.anchorsSections()
	}
	return false
}

// headings is the headings the owner wrote, ATX and setext alike.
func (o readmeOwn) headings() []readmeHeading { return readmeHeadings([]byte(o.text)) }

// heads reports whether re matches the words of one of them.
func (o readmeOwn) heads(re *regexp.Regexp) bool {
	return slices.ContainsFunc(o.headings(), func(h readmeHeading) bool {
		return re.MatchString(strings.ReplaceAll(h.text, "\n", " "))
	})
}

// ownReleaseLink reports whether the address u leads to a repository's
// releases: the page of them, one tag, or the latest. A file under them
// (releases/download/, releases/latest/download/) is a download, which is no
// release badge's target.
func ownReleaseLink(u string) bool {
	u, _, _ = strings.Cut(strings.ToLower(u), "#")
	u, _, _ = strings.Cut(u, "?")
	path := "/" + strings.Trim(u, "/") + "/"
	return strings.Contains(path, "/releases/") &&
		!strings.Contains(path, "/releases/download/") && !strings.Contains(path, "/releases/latest/download/")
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

// listedLinks is the section addresses the page sets out as a list: a link
// opening a list item, or each link of a line holding nothing but links. A
// link within a sentence is a reference, not a table of contents.
func (o readmeOwn) listedLinks() []string {
	var out []string
	for _, line := range strings.Split(o.text, "\n") {
		item := ownListItemRe.ReplaceAllString(line, "")
		found := ownSectionLinkRe.FindAllStringSubmatchIndex(item, -1)
		if len(found) == 0 {
			continue
		}
		opens := item != line && found[0][0] == 0
		bare := ownNavFillerRe.ReplaceAllString(ownSectionLinkRe.ReplaceAllString(item, ""), "") == ""
		if !opens && !bare {
			continue
		}
		for i, m := range found {
			if i > 0 && !bare {
				break
			}
			if m[2] >= 0 {
				out = append(out, item[m[2]:m[3]])
			} else {
				out = append(out, item[m[4]:m[5]])
			}
		}
	}
	return out
}

// anchorsSections reports whether the page lists links to two or more of its
// own level-two headings, which is a table of contents whatever it is headed.
func (o readmeOwn) anchorsSections() bool {
	sections := map[string]bool{}
	for _, h := range o.headings() {
		if h.level == 2 {
			text, unmask := headingText(h.text)
			sections["#"+headingSlug(unmask(text, true))] = true
		}
	}
	linked := map[string]bool{}
	for _, u := range o.listedLinks() {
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
