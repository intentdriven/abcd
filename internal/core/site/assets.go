package site

// Pictures.
//
// adr-47 decision 2: every picture is a committed asset under `docs/assets/img/`,
// referenced from a docs page like any other image, and **the build never
// draws**. So this file does two things and refuses a third. An SVG is INLINED,
// because its colours are written as `var(--token, fallback)` and inlining is
// what lets them follow the reader's theme; the width and height of its ROOT
// element are stripped so the stylesheet sizes it, and every inner element's
// size is left alone, because that size is the drawing. A raster is COPIED
// VERBATIM into the output tree and referenced — no re-encoding, because
// optimisation would mean a dependency and a decision nobody has made yet.
//
// An image the page names but the repository does not carry is a build error.
// The alternative is a broken image on a published page, which nobody notices
// until a reader does.
//
// Two refusals guard the pair of holes an image reference opens, and both are
// about the same thing: this file turns repository CONTENT into published
// OUTPUT, and repository content is written by whoever can land a pull request.
//
//  1. A reference is a PATH, and a path read out of prose will name whatever it
//     is pointed at. `![x](../../.git/config)` is a perfectly ordinary-looking
//     image reference that publishes git's config — which on a CI runner carries
//     the checkout token — into a public directory, under a name nobody reads
//     twice, in a tree git never reports as changed. So a reference must resolve
//     inside the asset root and carry a picture's extension, and anything else
//     is refused by name.
//
//  2. An SVG is INLINED, which is the whole point of committing drawings as SVG
//     — but inlining means its bytes become markup. A `<script>` element or an
//     `on*` attribute inside one is executable code on the site's own origin,
//     reached with no click, in a file that is not code and that no reviewer
//     reads as code. So an SVG is parsed and held to an allowlist of the
//     elements and attributes a drawing is made of — a CLOSED list on both
//     sides, because the attribute that matters is the one nobody thought of.
//     `style` and `class` carry no script and are still not a drawing's: inline
//     CSS on the root beats `.svgasset svg` and `.card .icon svg`, neither of
//     which is `!important`, and a child that positions itself `fixed` covers
//     the page it was drawn into. The drawings' theme colours ride on the paint
//     attributes as `var(--token, fallback)` values, so nothing legitimate is
//     lost by refusing both.

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// maxAssetBytes bounds one asset read.
const maxAssetBytes = 16 << 20

// assetOutDir is where copied rasters land in the output tree, and the prefix
// the page references them by. It is relative, so the page works from any mount
// point.
const assetOutDir = "assets/img"

// assetRootPrefix is the only directory a picture may come from. adr-47
// decision 2 says every picture is a committed asset under `docs/assets/img/`,
// referenced from a docs page like any other image; this is that sentence made
// enforceable.
const assetRootPrefix = "docs/assets/"

// pictureExts is what a picture's file name ends in. It is a closed list rather
// than a "not one of these dangerous ones" list, because the dangerous set is
// the whole rest of the repository.
var pictureExts = map[string]bool{
	".svg": true, ".png": true, ".jpg": true, ".jpeg": true,
	".gif": true, ".webp": true, ".avif": true,
}

// svgSizeRe matches the width/height attributes the stylesheet replaces. It is
// applied to the ROOT <svg> start tag alone (stripRootSize) — never to the
// document, where the same two attribute names mean something entirely
// different. `stroke-width` and `markerWidth` are not matched: the leading
// `\s` is what keeps a hyphenated or prefixed name out.
//
// The value stays `\d+` — the form every committed drawing writes. A wider
// class would match across a single-quoted attribute value holding a stray
// `"`, taking the value's closing quote from the NEXT attribute and rewriting
// the tag; digits cannot contain a quote, so this class cannot.
var svgSizeRe = regexp.MustCompile(`\s(width|height)="\d+"`)

// stripRootSize removes the ROOT <svg> element's width and height, so the
// stylesheet sizes the drawing, and leaves every other element's alone.
//
// On any other element those two attributes ARE the drawing, not its page size.
// A <rect> is a box of that size and collapses to nothing without it; an
// <image> panel is a raster framed to that size and clipped to it, and without
// it falls back to the intrinsic pixel size of the raster it embeds, bursting
// out of the clip path that framed it; a <use>, <pattern>, <mask> or <symbol>
// establishes a region of that size.
//
// The span of the root start tag comes from the same decoder that vetted the
// document, rather than from a search for the first `>` — an attribute value
// may contain one, and a size stripped out of the wrong span is exactly the
// class of bug this function exists to end. A document that does not parse
// (which checkInlinableSVG has already refused) is returned untouched.
//
// A match takes the whitespace before the attribute with it, so where the byte
// after the match is not whitespace or the end of the tag, one space is put
// back: the attributes either side of a removed one stay separate, and the
// element name stays the element name.
func stripRootSize(svg string) string {
	start, end, _, ok := rootStartTag(svg)
	if !ok {
		return svg
	}
	tag := svg[start:end]
	var b strings.Builder
	b.WriteString(svg[:start])
	last := 0
	for _, m := range svgSizeRe.FindAllStringIndex(tag, -1) {
		b.WriteString(tag[last:m[0]])
		if m[1] < len(tag) && !isTagSeparator(tag[m[1]]) {
			b.WriteByte(' ')
		}
		last = m[1]
	}
	b.WriteString(tag[last:])
	b.WriteString(svg[end:])
	return b.String()
}

// isTagSeparator reports whether a byte may follow an element name or an
// attribute inside a start tag without joining the two: XML whitespace, or the
// end of the tag.
func isTagSeparator(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '/' || c == '>'
}

// attrsSeparated reports whether a start tag's raw bytes follow every closing
// quote of an attribute value with a separator, so a reader of the page sees
// the attributes the decoder read, each on its own.
func attrsSeparated(raw string) bool {
	var quote byte
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
				if i+1 < len(raw) && !isTagSeparator(raw[i+1]) {
					return false
				}
			}
		case c == '"' || c == '\'':
			quote = c
		}
	}
	return true
}

// zeroPaddedCharRefRe matches a numeric character reference whose digits start
// with a zero, decimal or hexadecimal. The decoder resolves it as it resolves
// the plain spelling; the page's reader bounds a reference's length.
var zeroPaddedCharRefRe = regexp.MustCompile(`&#[xX]?0[0-9a-fA-F]*;`)

// plainClassRe is the name an inlined drawing's file may carry, since the
// name becomes the wrapper's class.
var plainClassRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// isXMLSpace reports whether a byte is XML whitespace.
func isXMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// checkRawStartTag reads one start tag's raw bytes, as the page's reader reads
// them, and refuses each spelling the XML decoder normalises away: a prefixed
// element name, which the element allowlist reads by its local name alone; an
// attribute name carrying a non-ASCII byte, prefixed or not; a pointing
// attribute (href or src) under any prefix but the one xlink:href spelling,
// since the attribute check settles a pointer on its local name; space on
// either side of an equals sign; and a single-quoted value. raw is a start tag
// the decoder has already read as well-formed XML, bracketed from '<' to '>'.
func checkRawStartTag(raw string, bad func(string, ...any) error) error {
	i := 1
	for i < len(raw) && !isTagSeparator(raw[i]) {
		i++
	}
	element := raw[1:i]
	// The decoder has read the tag, so a shape this reader does not expect is
	// one the two read differently, and it is refused rather than passed.
	unreadable := func() error {
		return bad("has a start tag of <%s> the check cannot read as written", clip(element))
	}
	if strings.Contains(element, ":") {
		return bad("writes the prefixed element <%s>; the element allowlist reads only the local name, so write the drawing's elements unprefixed",
			clip(element))
	}
	for {
		for i < len(raw) && isXMLSpace(raw[i]) {
			i++
		}
		if i >= len(raw) || raw[i] == '>' || raw[i] == '/' {
			return nil
		}
		start := i
		for i < len(raw) && raw[i] != '=' && raw[i] != '/' && raw[i] != '>' && !isXMLSpace(raw[i]) {
			i++
		}
		attr := raw[start:i]
		for k := 0; k < len(attr); k++ {
			if attr[k] >= 0x80 {
				return bad("sets the attribute %s on <%s>, whose name carries a non-ASCII character; the page reads attribute names in ASCII alone",
					clip(attr), element)
			}
		}
		if _, rest, prefixed := strings.Cut(attr, ":"); prefixed && attr != "xlink:href" {
			for _, part := range strings.Split(rest, ":") {
				if l := asciiLower(part); l == "href" || l == "src" {
					return bad("sets %s on <%s>, which is refused: the only prefixed pointing attribute a drawing carries is xlink:href",
						clip(attr), element)
				}
			}
		}
		if i < len(raw) && isXMLSpace(raw[i]) {
			return bad("puts space before the equals sign of %s on <%s>; write %s=\"…\" as the page reads it", clip(attr), element, clip(attr))
		}
		if i >= len(raw) || raw[i] != '=' {
			return unreadable()
		}
		i++
		if i < len(raw) && isXMLSpace(raw[i]) {
			return bad("puts space after the equals sign of %s on <%s>; write %s=\"…\" as the page reads it", clip(attr), element, clip(attr))
		}
		if i >= len(raw) {
			return unreadable()
		}
		if raw[i] == '\'' {
			return bad("writes the value of %s on <%s> in single quotes; the page reads double-quoted values alone, so write %s=\"…\"",
				clip(attr), element, clip(attr))
		}
		end := strings.IndexByte(raw[i+1:], '"')
		if raw[i] != '"' || end < 0 {
			return unreadable()
		}
		i += end + 2
	}
}

// hideRootDrawing marks the ROOT <svg> element aria-hidden, so an inlined
// drawing adds no name of its own beside the one its wrapper takes from the
// page's alt (iss-2610241550257430). The attribute goes straight after the
// element name. A root that already declares aria-hidden is left as it is, as
// the page carries no attribute twice (htmlscan refuses a repeat), and
// checkInlinableSVG has already refused any value of it but "true", so such a
// root is hidden already. The root start tag is found as stripRootSize finds
// it, and a document that does not parse is returned untouched.
func hideRootDrawing(svg string) string {
	start, end, root, ok := rootStartTag(svg)
	if !ok {
		return svg
	}
	if _, declared := rootAriaHidden(root); declared {
		return svg
	}
	// The name ends at a separator, so the inserted attribute is preceded by a
	// space and followed by the separator that ended the name.
	nameEnd := start + 1
	for nameEnd < end && !isTagSeparator(svg[nameEnd]) {
		nameEnd++
	}
	if nameEnd >= end {
		return svg
	}
	return svg[:nameEnd] + ` aria-hidden="true"` + svg[nameEnd:]
}

// rootAriaHidden reports the value of the aria-hidden a root start tag
// declares, if it declares one. The name is matched with an ASCII case fold, as
// a browser lowercases an attribute name, so aria-HIDDEN is this attribute; a
// namespaced attribute of that local name is another attribute in the emitted
// page, so it is not.
func rootAriaHidden(root xml.StartElement) (string, bool) {
	for _, a := range root.Attr {
		if a.Name.Space == "" && asciiLower(a.Name.Local) == "aria-hidden" {
			return a.Value, true
		}
	}
	return "", false
}

// rootStartTag brackets the ROOT element's start tag in svg, from the same
// decoder that vetted the document, and returns the element it decoded there.
func rootStartTag(svg string) (int, int, xml.StartElement, bool) {
	dec := xml.NewDecoder(strings.NewReader(svg))
	dec.Strict = true
	dec.Entity = map[string]string{}
	for {
		// InputOffset is the boundary between the token just returned and the
		// next, so reading it on both sides of Token() brackets exactly the token
		// it returned — and nothing before it. Bracketing matters rather than
		// merely reading tidily: anything the decoder passed over on the way to
		// the root would otherwise be inside the replaced region, and a drawing
		// may carry a byte-order mark and whitespace before its root element
		// (checkInlinableSVG refuses any other text there).
		start := int(dec.InputOffset())
		tok, err := dec.Token()
		if err != nil {
			return 0, 0, xml.StartElement{}, false
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		end := int(dec.InputOffset())
		if start < 0 || end > len(svg) || start >= end || svg[start] != '<' {
			return 0, 0, xml.StartElement{}, false
		}
		return start, end, se, true
	}
}

// svgElements is what a drawing is made of: shapes, the scaffolding that
// positions and paints them, and text. Anything else — a script, a stylesheet,
// an embedded document, a foreign namespace — is refused, because a drawing
// does not need it and an attack does.
var svgElements = map[string]bool{
	"svg": true, "g": true, "defs": true, "symbol": true, "title": true, "desc": true,
	"path": true, "rect": true, "circle": true, "ellipse": true, "line": true,
	"polyline": true, "polygon": true, "text": true, "tspan": true,
	"clipPath": true, "mask": true, "marker": true, "pattern": true, "use": true,
	"linearGradient": true, "radialGradient": true, "stop": true,
	// <image> is allowed only because the committed drawings place raster
	// panels inside them; its href is held to an embedded raster (below), never
	// to a fetch and never to another SVG.
	"image": true,
}

// embeddedRasterPrefixes are the only `data:` payloads an <image> may carry: a
// self-contained raster. `data:image/svg+xml` is deliberately absent — that is
// a document, not a picture, and nesting one inside a drawing reopens exactly
// the surface this check exists to close.
var embeddedRasterPrefixes = []string{
	"data:image/png;base64,", "data:image/jpeg;base64,", "data:image/gif;base64,",
	"data:image/webp;base64,", "data:image/avif;base64,",
}

// svgHrefAttrs are the attributes that point somewhere. Every one of them is
// held to a same-document fragment: a drawing refers to its own defs and to
// nothing else, so an absolute or relative URL here is either an external fetch
// from a page that makes none, or a scheme that executes.
var svgHrefAttrs = map[string]bool{"href": true, "xlink:href": true, "src": true}

// svgNamespace and xlinkNamespace are the two vocabularies a drawing declares:
// SVG itself, and XLink for the `xlink:href` an older exporter writes on <use>.
// A declaration of anything else is how a foreign vocabulary gets into a file
// that is inlined into the page, so it is refused rather than carried through.
const (
	svgNamespace   = "http://www.w3.org/2000/svg"
	xlinkNamespace = "http://www.w3.org/1999/xlink"
)

// svgAttrs is what a drawing is made of, attribute-side: the geometry that
// places a shape, the paint that fills and strokes it, the type that sets its
// text, the units and transforms that gradients, patterns, clips, masks and
// markers are configured by, and the identity a same-document reference points
// at. `aria-*` is allowed by prefix below, and the pointing attributes
// (href, xlink:href, src) are settled before this map is consulted.
//
// It is CLOSED, and that is the whole point: the old check refused `on*` and
// scheme-checked the pointing attributes, then returned nil for everything
// else, which made an allowlist in name a denylist in behaviour — `style` and
// `class` walked through it into the published page. An attribute nobody has
// weighed is now refused by name, so the failure is a build error naming the
// asset rather than live markup on the site.
//
// Every name the committed corpus carries is here (TestCommittedSVGAssets-
// AreDrawings inlines all 32 drawings through the real pipe, so a name dropped
// from this list fails that test rather than the site build). The rest is the
// standard presentation and geometry set, with three deliberate absences:
// `style` and `class`, for the reason at the top of this file, and `overflow`,
// which is the one presentation attribute that lets a drawing paint outside the
// viewport its root establishes.
var svgAttrs = map[string]bool{
	// Identity and the document's own frame.
	"id": true, "xmlns": true, "role": true, "version": true,
	"viewBox": true, "preserveAspectRatio": true,

	// Geometry: where a shape is and how big it is.
	"x": true, "y": true, "dx": true, "dy": true,
	"x1": true, "y1": true, "x2": true, "y2": true,
	"cx": true, "cy": true, "r": true, "rx": true, "ry": true,
	"width": true, "height": true, "d": true, "points": true,
	"transform": true, "pathLength": true,

	// Paint: fill, stroke and the opacity of either.
	"fill": true, "fill-opacity": true, "fill-rule": true,
	"stroke": true, "stroke-width": true, "stroke-opacity": true,
	"stroke-linecap": true, "stroke-linejoin": true, "stroke-miterlimit": true,
	"stroke-dasharray": true, "stroke-dashoffset": true,
	"opacity": true, "color": true, "paint-order": true, "vector-effect": true,
	"shape-rendering": true, "text-rendering": true, "image-rendering": true,
	"color-interpolation": true, "display": true, "visibility": true,

	// Type.
	"font-family": true, "font-size": true, "font-weight": true,
	"font-style": true, "font-variant": true, "font-stretch": true,
	"letter-spacing": true, "word-spacing": true, "text-decoration": true,
	"text-anchor": true, "dominant-baseline": true, "alignment-baseline": true,
	"baseline-shift": true, "writing-mode": true, "direction": true,
	"textLength": true, "lengthAdjust": true,

	// Clipping and masking — the referenced element is itself allowlisted.
	"clip-path": true, "clip-rule": true, "clipPathUnits": true,
	"mask": true, "maskUnits": true, "maskContentUnits": true,

	// Markers: the arrowheads the loop drawing puts on its paths.
	"marker-start": true, "marker-mid": true, "marker-end": true,
	"markerWidth": true, "markerHeight": true, "markerUnits": true,
	"refX": true, "refY": true, "orient": true,

	// Gradients and patterns.
	"gradientUnits": true, "gradientTransform": true, "spreadMethod": true,
	"fx": true, "fy": true, "fr": true, "offset": true,
	"stop-color": true, "stop-opacity": true,
	"patternUnits": true, "patternContentUnits": true, "patternTransform": true,
}

// checkInlinableSVG parses an SVG and refuses anything a drawing does not need.
// It parses rather than greps: entities, CDATA, comments and attribute quoting
// are exactly what a substring check gets wrong, and an XML decoder gets right.
func checkInlinableSVG(svg, rel string) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%s: %s — an inlined drawing becomes markup in the published page, so it is held to the elements and attributes a drawing is made of",
			rel, fmt.Sprintf(format, args...))
	}
	// A CDATA section is CharData to the decoder, indistinguishable from ordinary
	// text, so it is caught on the raw bytes before the token walk. Like a comment
	// and a processing instruction, it is inlined verbatim and the emitted page's
	// reader (htmlscan) refuses it — the build must refuse it here, at the asset,
	// rather than let the page fail the check with a message that names no file.
	if strings.Contains(svg, "<![CDATA[") {
		return bad("carries a CDATA section")
	}
	dec := xml.NewDecoder(strings.NewReader(svg))
	// Entity expansion is how an XML parser is made to read files it was never
	// given. A drawing needs no custom entity, so the map stays empty and any
	// reference to one is an error from the decoder itself.
	dec.Strict = true
	dec.Entity = map[string]string{}
	sawRoot := false
	// open is the stack of elements the walk is inside, so a start tag is
	// judged against its parent.
	var open []string
	// rootClosed is set once the root element's end tag is read: an inlined
	// drawing is one root element, so nothing but whitespace follows it.
	rootClosed := false
	for {
		// Bracketing the token, as rootStartTag does, gives its raw bytes: the
		// decoder normalises a start tag's spelling and a reference in text away,
		// and the page's reader reads both as written, so the raw checks below
		// judge what the page will read.
		tokStart := int(dec.InputOffset())
		tok, err := dec.Token()
		if err == io.EOF {
			// A drawing is one root element, so a file without one is refused.
			if !sawRoot {
				return bad("carries no root element; an inlined drawing is one <svg> root element")
			}
			return nil
		}
		if err != nil {
			return bad("is not well-formed XML (%v)", err)
		}
		tokEnd := int(dec.InputOffset())
		raw := ""
		if tokStart >= 0 && tokEnd <= len(svg) && tokStart < tokEnd {
			raw = svg[tokStart:tokEnd]
		}
		switch t := tok.(type) {
		case xml.CharData:
			if rootClosed && strings.Trim(raw, " \t\r\n") != "" {
				return bad("carries text after its root element closes; an inlined drawing is one root element")
			}
			// Before the root, whitespace alone, after an optional byte-order
			// mark at the very start of the file.
			if !sawRoot {
				lead := raw
				if tokStart == 0 {
					lead = strings.TrimPrefix(lead, "\uFEFF")
				}
				if strings.Trim(lead, " \t\r\n") != "" {
					return bad("carries text before its root element; an inlined drawing is one root element, with whitespace alone before it")
				}
			}
			// The decoder resolves a reference and the check reads no text, so a
			// zero-padded one is caught on the raw bytes: the page's reader bounds
			// a reference's length and refuses a longer one, naming the page.
			if ref := zeroPaddedCharRefRe.FindString(raw); ref != "" {
				return bad("writes the zero-padded character reference %s in its text; write it without the leading zeros", clip(ref))
			}
		case xml.ProcInst:
			// Including the `<?xml … ?>` declaration every SVG exporter writes: it
			// is inlined verbatim, and the emitted page carries no processing
			// instruction (htmlscan refuses one). Strip the prolog from the drawing.
			return bad("carries a processing instruction (<?%s?>); strip the XML prolog, as the inlined drawing becomes part of the page", t.Target)
		case xml.Comment:
			// Inlined verbatim, and the page carries no comment (htmlscan refuses
			// one, where unreviewed text would hide). Strip it from the drawing.
			return bad("carries a comment; strip it, as the inlined drawing becomes part of the page")
		case xml.Directive:
			// `<!DOCTYPE … [<!ENTITY x SYSTEM "file:///etc/passwd">]>` is the
			// classic external-entity read, and no drawing has a doctype.
			return bad("carries a document-type declaration")
		case xml.EndElement:
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
			if sawRoot && len(open) == 0 {
				rootClosed = true
			}
		case xml.StartElement:
			name := t.Name.Local
			if rootClosed {
				return bad("carries <%s> after its root element closes; an inlined drawing is one root element", clip(name))
			}
			// A <title> or <desc> carries text alone.
			if n := len(open); n > 0 && (open[n-1] == "title" || open[n-1] == "desc") {
				return bad("puts <%s> inside <%s>; a drawing's title and desc carry text alone", clip(name), open[n-1])
			}
			open = append(open, name)
			if !svgElements[name] {
				return bad("uses <%s>, which is not one of the drawing elements", name)
			}
			// A start tag the decoder cannot bracket is one these checks cannot
			// read, so it is refused rather than passed unread.
			if raw == "" || raw[0] != '<' {
				return bad("has a start tag of <%s> the check cannot read as written", name)
			}
			if !attrsSeparated(raw) {
				return bad("writes an attribute of <%s> straight after the closing quote of the one before it; separate attributes with a space", name)
			}
			if err := checkRawStartTag(raw, bad); err != nil {
				return err
			}
			if a, ok := repeatedAttr(t); ok {
				return bad("sets %s twice on <%s>; a browser keeps the first and drops the rest, so the drawing would say one thing to this check and another to the page",
					clip(attrSpelling(a)), name)
			}
			for _, a := range t.Attr {
				if err := checkSVGAttr(a, name, bad); err != nil {
					return err
				}
			}
			// The page names the picture from its alt and hides the drawing
			// inside (hideRootDrawing), so a root that declares itself visible
			// asks for two names at once. "true" says what the build would
			// write; any other value is refused here, naming the asset.
			if !sawRoot {
				sawRoot = true
				// An inlined drawing's root is <svg> in the SVG namespace.
				if name != "svg" || t.Name.Space != svgNamespace {
					return bad("has <%s> as its root element; an inlined drawing's root is <svg> in the SVG namespace", clip(name))
				}
				if v, declared := rootAriaHidden(t); declared && v != "true" {
					return bad("declares aria-hidden=%q on its root; the page names the picture from its alt and hides the drawing, so drop the attribute or write aria-hidden=\"true\"", clip(v))
				}
			}
		}
	}
}

// repeatedAttr returns the first attribute of a start element whose name an
// earlier one already took. The XML decoder admits a repeat; the page's reader
// refuses one, and a browser keeps the first and drops the rest. Names are
// compared as a browser compares them, with an ASCII case fold, within their
// namespace.
func repeatedAttr(se xml.StartElement) (xml.Attr, bool) {
	seen := make(map[xml.Name]bool, len(se.Attr))
	for _, a := range se.Attr {
		key := xml.Name{Space: a.Name.Space, Local: asciiLower(a.Name.Local)}
		if seen[key] {
			return a, true
		}
		seen[key] = true
	}
	return xml.Attr{}, false
}

// attrSpelling is an attribute's name as a reader would write it: the decoder
// resolves a prefix to its namespace, so the two prefixes a drawing declares
// are put back.
func attrSpelling(a xml.Attr) string {
	switch {
	case a.Name.Space == "xmlns":
		return "xmlns:" + a.Name.Local
	case strings.Contains(a.Name.Space, "xlink"):
		return "xlink:" + a.Name.Local
	}
	return a.Name.Local
}

// paddedValue reports whether an attribute value begins or ends with a control
// character, a space or any other whitespace.
func paddedValue(v string) bool {
	if v == "" {
		return false
	}
	padding := func(r rune) bool { return r < 0x20 || r == 0x7f || unicode.IsSpace(r) }
	first, _ := utf8.DecodeRuneInString(v)
	last, _ := utf8.DecodeLastRuneInString(v)
	return padding(first) || padding(last)
}

// urlFragmentRe is the one url() a drawing's value may carry: a reference to
// one of its own definitions, written url(#id).
var urlFragmentRe = regexp.MustCompile(`^url\(#[A-Za-z0-9_-]+\)`)

// checkURLValue holds an allowlisted attribute value to what a drawing writes:
// no quotation mark, as written or as a character reference (the value is the
// decoded one), no backslash, and no url() but url(#id). The value is read
// without regard to case, so every url() a browser would read in it is one
// this check reads.
func checkURLValue(v, attr, element string, bad func(string, ...any) error) error {
	if strings.ContainsAny(v, `"'`) {
		return bad("writes a quotation mark in the value of %s on <%s>; a drawing's values carry none", attr, element)
	}
	if strings.Contains(v, `\`) {
		return bad("writes a backslash in the value of %s on <%s>; a drawing's values carry no escape", attr, element)
	}
	lower := asciiLower(v)
	for i := strings.Index(lower, "url("); i >= 0; {
		m := urlFragmentRe.FindString(v[i:])
		if m == "" {
			return bad("points %s on <%s> at %q; a url() in a drawing refers only to its own definitions, written url(#id)",
				attr, element, clip(v[i:]))
		}
		next := strings.Index(lower[i+len(m):], "url(")
		if next < 0 {
			break
		}
		i += len(m) + next
	}
	return nil
}

// checkSVGAttr holds one attribute to the allowlist rules.
func checkSVGAttr(a xml.Attr, element string, bad func(string, ...any) error) error {
	local := a.Name.Local
	full := local
	if a.Name.Space != "" {
		// The decoder resolves a prefix to its namespace URL; for the reader's
		// sake report the conventional spelling.
		if strings.Contains(a.Name.Space, "xlink") {
			full = "xlink:" + local
		}
	}
	if len(local) >= 2 && strings.EqualFold(local[:2], "on") {
		return bad("sets %s on <%s>, which is an event handler", strings.ToLower(full), element)
	}
	if svgHrefAttrs[full] || svgHrefAttrs[local] {
		// The value is judged exactly as written, so one padded at either end
		// is refused rather than trimmed.
		v := a.Value
		if paddedValue(v) {
			return bad("pads the value of %s on <%s> with whitespace or a control character; write it with nothing before or after it",
				full, element)
		}
		if strings.HasPrefix(v, "#") {
			return nil
		}
		if element == "image" {
			for _, p := range embeddedRasterPrefixes {
				if strings.HasPrefix(v, p) {
					return nil
				}
			}
			return bad("points %s on <image> at %q; an embedded panel is a self-contained raster (data:image/png|jpeg|gif|webp|avif;base64,…)",
				full, clip(v))
		}
		return bad("points %s on <%s> at %q; a drawing refers only to its own definitions (#id)",
			full, element, clip(v))
	}
	// A namespace declaration — `xmlns` (which the decoder reports with an empty
	// space) or `xmlns:prefix` (reported with the space "xmlns"). Declaring a
	// second vocabulary is how markup from somewhere else gets into a file that
	// is inlined into the page, so the two a drawing needs are named and the
	// rest is refused.
	if a.Name.Space == "xmlns" || (a.Name.Space == "" && local == "xmlns") {
		if paddedValue(a.Value) {
			return bad("pads the value of %s on <%s> with whitespace or a control character; write it with nothing before or after it",
				attrSpelling(a), element)
		}
		if v := a.Value; v == svgNamespace || v == xlinkNamespace {
			return nil
		}
		return bad("declares the namespace %q on <%s>; a drawing is written in SVG, and in XLink for its <use> references, and in nothing else",
			clip(a.Value), element)
	}
	// Any other prefixed attribute. `xlink:href` is settled above and is the
	// only namespaced attribute a drawing carries; the rest of XLink says
	// nothing a picture needs, and a prefix the document never declared is the
	// shape of something trying to look like an attribute this check knows.
	if a.Name.Space != "" {
		return bad("sets the prefixed attribute %s on <%s>; the only namespaced attribute a drawing carries is xlink:href",
			full, element)
	}
	// `style` and `class` carry no script and still do not belong to a drawing:
	// inline CSS on the root outranks the stylesheet's own `.svgasset svg` and
	// `.card .icon svg` rules, and a child can position itself out of the box
	// the page laid out and over the page itself.
	if local == "style" || local == "class" {
		return bad("sets %s on <%s>, which styles the page rather than draws; a drawing's colours are var(--token, fallback) values on its paint attributes",
			local, element)
	}
	// ARIA is how a drawing names itself to a screen reader, and its names are
	// open-ended, so it is allowed by prefix rather than one at a time.
	if strings.HasPrefix(local, "aria-") {
		return nil
	}
	if svgAttrs[local] {
		return checkURLValue(a.Value, full, element, bad)
	}
	return bad("sets %s on <%s>, which is not one of the attributes a drawing is made of",
		full, element)
}

// assetPipe resolves image references and records what the build must copy.
type assetPipe struct {
	repoRoot string
	// root is repoRoot as an os.Root containment scope: an asset read resolves
	// every path component inside it, so a symlinked ancestor cannot pull a
	// picture from outside the repository into the published tree (gh #487).
	root *os.Root
	// copies maps a repo-relative source to its output-relative destination.
	copies map[string]string
	// base is the build's base path, which every picture's src sits under.
	base string
	// project leaves every picture out (a project site, project.go).
	project bool
}

func newAssetPipe(repoRoot string, root *os.Root, base string) *assetPipe {
	return &assetPipe{repoRoot: repoRoot, root: root, copies: map[string]string{}, base: base}
}

// Copies lists the rasters to copy, sorted, as (source, destination) pairs.
func (a *assetPipe) Copies() [][2]string {
	out := make([][2]string, 0, len(a.copies))
	for src, dst := range a.copies {
		out = append(out, [2]string{src, dst})
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

// render turns one image reference into HTML. pageDir is the repo-relative
// directory of the page the reference was written in, so `../assets/img/x.png`
// resolves the way a reader on GitHub sees it.
func (a *assetPipe) render(pageDir, src, alt string, at Source) (string, error) {
	// A project site renders no picture: every picture lives under docs/,
	// a person's own files, and asking for pictures or offering to make them
	// is a later intent (iss-2610150529485165). The picture is left out.
	if a.project {
		return "", nil
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "data:") {
		return "", &UnsupportedError{Path: at.Path, Line: at.Line, Construct: "remote image",
			Detail: "every picture is a committed asset under docs/assets/img/; " + quote(src) + " is fetched at render time"}
	}
	rel := path.Clean(path.Join(pageDir, src))
	if !fsutil.ValidRelPath(rel) {
		return "", fmt.Errorf("%s:%d: image %q resolves outside the repository", at.Path, at.Line, src)
	}
	// The build PUBLISHES what it reads here, so what may be read is a closed
	// set: a picture, under the asset root, and nothing else. Without this a
	// reference in prose reaches `.git/config`, `.env`, or the gitignored local
	// tier, and copies it into a directory served to the public.
	if !strings.HasPrefix(rel, assetRootPrefix) {
		return "", fmt.Errorf("%s:%d: image %q resolves to %q, outside %s — every picture is a committed asset under the asset root",
			at.Path, at.Line, src, rel, assetRootPrefix)
	}
	ext := strings.ToLower(path.Ext(rel))
	if !pictureExts[ext] {
		return "", fmt.Errorf("%s:%d: image %q is a %q file, which is not a picture the build publishes",
			at.Path, at.Line, src, ext)
	}
	data, err := fsutil.ReadGuardedInRoot(a.root, rel, maxAssetBytes)
	if err != nil {
		return "", fmt.Errorf("%s:%d: image %q (%s): %w", at.Path, at.Line, src, rel, err)
	}

	name := path.Base(rel)
	if ext == ".svg" {
		if err := checkInlinableSVG(string(data), rel); err != nil {
			return "", fmt.Errorf("%s:%d: %w", at.Path, at.Line, err)
		}
		svg := hideRootDrawing(stripRootSize(string(data)))
		// The extension is taken off whatever its case, as ext was folded.
		stem := name[:len(name)-len(".svg")]
		// The file name becomes the wrapper's class, so it is held to a plain
		// name: ASCII letters, digits, hyphens and underscores.
		if !plainClassRe.MatchString(stem) {
			return "", fmt.Errorf("%s:%d: %s: the file name %s becomes the drawing's class, so it is held to ASCII letters, digits, hyphens and underscores",
				at.Path, at.Line, rel, quote(clip(stem)))
		}
		// The wrapper is the picture, named by the page's alt as an <img> is,
		// so the site and the forge name it alike; the drawing inside says
		// nothing of its own. An empty alt is a decorative picture, hidden
		// whole (WCAG 2.2 H37, iss-2610241550257430).
		a11y := ` role="img" aria-label="` + escapeAttr(alt) + `"`
		if alt == "" {
			a11y = ` aria-hidden="true"`
		}
		// The name is written as a class of its own, svgasset-<name>, so it
		// never carries a class the site gives any other element.
		return `<span class="svgasset svgasset-` + escapeAttr(stem) + `" data-asset="` + escapeAttr(rel) + `"` + a11y + `>` + svg + `</span>`, nil
	}

	href, err := a.publish(rel, at)
	if err != nil {
		return "", err
	}
	size := ""
	if w, h, ok := pngSize(data); ok {
		size = fmt.Sprintf(` width="%d" height="%d"`, w, h)
	}
	return `<img src="` + escapeAttr(href) + `" alt="` + escapeAttr(alt) + `"` + size + ` loading="lazy">`, nil
}

// publish registers one raster, already read through the guard, to be copied
// into the output tree, and returns the URL a page references it by.
func (a *assetPipe) publish(rel string, at Source) (string, error) {
	dst := assetOutDir + "/" + path.Base(rel)
	if prev, ok := a.copies[rel]; ok {
		dst = prev
	} else {
		// Two different files with the same basename would silently overwrite one
		// another in the flat output directory. The clash is reported against the
		// LOWEST-sorting other source rather than whichever the map happened to
		// yield first, so two identical builds name the same pair.
		clash := ""
		for other, taken := range a.copies {
			if taken == dst && other != rel && (clash == "" || other < clash) {
				clash = other
			}
		}
		if clash != "" {
			return "", fmt.Errorf("%s:%d: assets %q and %q share a file name; the output tree is flat", at.Path, at.Line, clash, rel)
		}
		a.copies[rel] = dst
	}
	// The href is root-absolute, because the same asset is referenced from every
	// depth the site serves: the landing page at `/`, and a record's page at
	// `/record/adr/adr-1/`. An output-relative src resolves only at the root and
	// 404s everywhere else — a picture missing on hundreds of pages and present
	// on the one page anybody previews.
	return sitePath(a.base, "/"+dst), nil
}

// onDark offers the raster at rel in place of mark, the <img> render returned,
// to a reader whose system asks for a dark page: the signal the stylesheet's
// dark tokens follow. A <picture> needs no rule from the stylesheet, so a
// repository that keeps an older one still shows one picture. Where there is no
// mark, or rel cannot be read, mark is returned as it is.
func (a *assetPipe) onDark(mark, rel string, at Source) string {
	if mark == "" {
		return ""
	}
	if _, err := fsutil.ReadGuardedInRoot(a.root, rel, maxAssetBytes); err != nil {
		return mark
	}
	href, err := a.publish(rel, at)
	if err != nil {
		return mark
	}
	return `<picture><source srcset="` + escapeAttr(href) + `" media="(prefers-color-scheme: dark)">` + mark + `</picture>`
}

// pngSize reads a PNG's pixel dimensions out of its IHDR chunk, so the page can
// reserve the right box and not reflow when the image arrives. A format this
// does not understand simply gets no attributes.
func pngSize(data []byte) (int, int, bool) {
	const header = "\x89PNG\r\n\x1a\n"
	if len(data) < 24 || string(data[:8]) != header || string(data[12:16]) != "IHDR" {
		return 0, 0, false
	}
	w := binary.BigEndian.Uint32(data[16:20])
	h := binary.BigEndian.Uint32(data[20:24])
	if w == 0 || h == 0 {
		return 0, 0, false
	}
	return int(w), int(h), true
}
