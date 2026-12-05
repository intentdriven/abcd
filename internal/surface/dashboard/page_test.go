package dashboard

import (
	"bytes"
	"io/fs"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The parts the script and the stylesheet are made of, in their order: the
// seam that lets each later step fill a file of its own (plan, "The seam";
// spec step 10). A step adds no entry here: its part is already registered,
// as an empty file. The brief on the dashboard is read only, so there is no
// part for a review draft.
var (
	wantScriptParts = []string{
		"core", "motion", "layers", "frame", "contents", "view",
		"status", "building", "record", "island", "window", "live",
		"agents", "gates", "timeline", "computer", "brief", "exchange",
		"keys", "start",
	}
	wantStyleParts = []string{
		"tokens", "base", "frame", "layers", "contents", "view",
		"status", "building", "record", "island", "window", "live",
		"agents", "gates", "timeline", "computer", "brief", "exchange",
	}
	// frameParts are the parts that have landed: step 10's frame and step
	// 11's status row. Every other part is a later step's, and stays empty
	// until that step lands.
	frameScriptParts = []string{"core", "motion", "layers", "frame", "contents", "view", "status", "keys", "start"}
	frameStyleParts  = []string{"tokens", "base", "frame", "layers", "contents", "view", "status"}
)

// The page, the script and the stylesheet are embedded, served by fixed name
// and byte for byte as embedded; the script and the stylesheet are their
// parts joined in the fixed order; every part file is on the list and every
// listed part is a file.
func TestBoardPageIsFixedAndEmbedded(t *testing.T) {
	if !slices.Equal(scriptParts, wantScriptParts) {
		t.Errorf("script parts = %q, want %q", scriptParts, wantScriptParts)
	}
	if !slices.Equal(styleParts, wantStyleParts) {
		t.Errorf("style parts = %q, want %q", styleParts, wantStyleParts)
	}
	for dir, parts := range map[string][]string{"web/script": wantScriptParts, "web/style": wantStyleParts} {
		ext := ".js"
		if dir == "web/style" {
			ext = ".css"
		}
		entries, err := fs.ReadDir(webFS, dir)
		if err != nil {
			t.Fatal(err)
		}
		var files []string
		for _, e := range entries {
			files = append(files, strings.TrimSuffix(e.Name(), ext))
		}
		want := slices.Clone(parts)
		sort.Strings(want)
		sort.Strings(files)
		if !slices.Equal(files, want) {
			t.Errorf("%s holds %q, want exactly the listed parts %q", dir, files, want)
		}
	}
	// Each later step's part is registered and empty until its step lands.
	later := func(all, own []string) []string {
		var out []string
		for _, p := range all {
			if !slices.Contains(own, p) {
				out = append(out, p)
			}
		}
		return out
	}
	for _, p := range later(wantScriptParts, frameScriptParts) {
		if b := mustAsset("web/script/" + p + ".js"); len(b) != 0 {
			t.Errorf("script part %s holds %d bytes before its step", p, len(b))
		}
	}
	for _, p := range later(wantStyleParts, frameStyleParts) {
		if b := mustAsset("web/style/" + p + ".css"); len(b) != 0 {
			t.Errorf("style part %s holds %d bytes before its step", p, len(b))
		}
	}
	for _, p := range frameScriptParts {
		if b := mustAsset("web/script/" + p + ".js"); len(bytes.TrimSpace(b)) == 0 {
			t.Errorf("the frame's script part %s is empty", p)
		}
	}

	// The joins, in order, each part under its marker.
	var js, css bytes.Buffer
	for _, p := range wantScriptParts {
		js.WriteString("/* part: " + p + " */\n")
		b := mustAsset("web/script/" + p + ".js")
		js.Write(b)
		if len(b) > 0 && b[len(b)-1] != '\n' {
			js.WriteByte('\n')
		}
	}
	for _, p := range wantStyleParts {
		css.WriteString("/* part: " + p + " */\n")
		b := mustAsset("web/style/" + p + ".css")
		css.Write(b)
		if len(b) > 0 && b[len(b)-1] != '\n' {
			css.WriteByte('\n')
		}
	}

	ts := startTestServer(t, passing().lookup, loopbackPrefixes)
	for _, c := range []struct {
		path, ctype string
		want        []byte
	}{
		{"/", "text/html; charset=utf-8", mustAsset("web/index.html")},
		{"/dashboard.js", "text/javascript; charset=utf-8", js.Bytes()},
		{"/dashboard.css", "text/css; charset=utf-8", css.Bytes()},
	} {
		resp := parse(t, exchange(t, ts.addr, get(c.path, testName)))
		got := body(t, resp)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s answered %d", c.path, resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); ct != c.ctype {
			t.Errorf("GET %s has Content-Type %q, want %q", c.path, ct, c.ctype)
		}
		if got != string(c.want) {
			t.Errorf("GET %s served %d bytes that are not the embedded asset's %d", c.path, len(got), len(c.want))
		}
	}

	// The page is one fixed page: it names the one script and the one
	// stylesheet, once each, and nothing that varies with who asks.
	page := string(mustAsset("web/index.html"))
	if n := strings.Count(page, `<script src="/dashboard.js" defer></script>`); n != 1 {
		t.Errorf("the page loads /dashboard.js %d times, want once, deferred", n)
	}
	if n := strings.Count(page, `<link rel="stylesheet" href="/dashboard.css">`); n != 1 {
		t.Errorf("the page loads /dashboard.css %d times, want once", n)
	}
	if n := strings.Count(page, "<script"); n != 1 {
		t.Errorf("the page has %d script elements, want the one", n)
	}
	if strings.Contains(page, "{{") {
		t.Error("the page holds a template action: it must be served as embedded")
	}
	// No other path under web/ is served.
	for _, p := range []string{"/web/index.html", "/index.html", "/script/core.js", "/core.js", "/web/style/tokens.css", "/dashboard.js/", "/dashboard.css.map"} {
		if resp := parse(t, exchange(t, ts.addr, get(p, testName))); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s answered %d, want 404", p, resp.StatusCode)
		}
	}
}

// offHost reports an address that leaves this server: one with a scheme, or
// a protocol-relative one.
var offHost = regexp.MustCompile(`^(?i)([a-z][a-z0-9+.-]*:|//|\\\\)`)

// svgNamespace is the one absolute address the script names. It is the name
// of SVG's namespace, which createElementNS needs, and nothing loads it.
const svgNamespace = "http://www.w3.org/2000/svg"

// Nothing the page, the script or the stylesheet loads comes from anywhere
// but this server: no address with a scheme or a host, no web font, no
// import, no preconnect, no base.
func TestPagesLoadNothingFromOffTheHost(t *testing.T) {
	check := func(t *testing.T, page, script, style string) []string {
		var bad []string
		attr := regexp.MustCompile(`(?i)\s(src|href|xlink:href|srcset|action|formaction|poster|data|background|manifest|ping)\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
		for _, m := range attr.FindAllStringSubmatch(page, -1) {
			v := m[3] + m[4] + m[5]
			if strings.EqualFold(m[1], "srcset") || offHost.MatchString(strings.TrimSpace(v)) {
				bad = append(bad, "page: "+m[0])
			}
		}
		for _, re := range []string{`(?i)<base\b`, `(?i)rel\s*=\s*["']?(preconnect|dns-prefetch|preload|prefetch|prerender|modulepreload|import)`, `(?i)<iframe\b`, `(?i)<object\b`, `(?i)<embed\b`, `(?i)http-equiv`} {
			if m := regexp.MustCompile(re).FindString(page); m != "" {
				bad = append(bad, "page: "+m)
			}
		}
		urlRe := regexp.MustCompile(`(?i)url\(\s*['"]?([^'")]*)`)
		for _, m := range urlRe.FindAllStringSubmatch(style, -1) {
			bad = append(bad, "stylesheet loads "+m[0])
		}
		for _, re := range []string{`(?i)@import`, `(?i)@font-face`, `(?i)image-set\(`} {
			if m := regexp.MustCompile(re).FindString(style); m != "" {
				bad = append(bad, "stylesheet: "+m)
			}
		}
		lit := regexp.MustCompile(`"([^"\\\n]|\\.)*"|'([^'\\\n]|\\.)*'|` + "`[^`]*`")
		for _, m := range lit.FindAllString(script, -1) {
			v := m[1 : len(m)-1]
			// The page standard's storage key reads, by its form, as an
			// address with a scheme, but it names an entry in this browser's
			// own store and nothing loads it. It passes as that exact
			// string alone: anything longer or else is still an address.
			if v == svgNamespace || v == themeKey {
				continue
			}
			if offHost.MatchString(strings.TrimSpace(v)) || strings.Contains(v, "://") {
				bad = append(bad, "script names "+m)
			}
		}
		for _, re := range []string{`\bimport\s*\(`, `\bimportScripts\b`, `\bnew\s+(Worker|SharedWorker|WebSocket)\b`, `\bserviceWorker\b`, `\bsendBeacon\b`} {
			if m := regexp.MustCompile(re).FindString(script); m != "" {
				bad = append(bad, "script: "+m)
			}
		}
		return bad
	}

	page, script, style := string(boardPage), string(boardScript), string(boardStyle)
	if bad := check(t, page, script, style); len(bad) > 0 {
		t.Errorf("loads from off the host:\n%s", strings.Join(bad, "\n"))
	}
	// The scan is armed: each kind of address it must refuse is refused.
	for _, probe := range []struct{ page, script, style string }{
		{page: `<img src="https://cdn.example/x.png">`},
		{page: `<link rel="stylesheet" href="//cdn.example/x.css">`},
		{page: `<link rel="preconnect" href="/x">`},
		{page: `<base href="/">`},
		{style: `body{background:url(/x.png)}`},
		{style: `@import "/x.css";`},
		{script: `fetch("https://api.example/x")`},
		{script: `const u = '//cdn.example/x.js';`},
		{script: "new WebSocket(`/x`)"},
		{script: `location.href = "javascript:void 0";`},
		{script: `fetch("abcd.design.v1:dashboard/x")`},
		{script: `const k = "abcd.design.v1:board";`},
		{script: `const k = " abcd.design.v1:dashboard";`},
	} {
		if bad := check(t, probe.page, probe.script, probe.style); len(bad) == 0 {
			t.Errorf("the scan let %+v through", probe)
		}
	}
	// The storage key, exactly as the page standard names it, is not an
	// address: the scan passes it.
	if bad := check(t, "", `const DESIGN_KEY = "`+themeKey+`"; localStorage.getItem(DESIGN_KEY);`, ""); len(bad) != 0 {
		t.Errorf("the scan refused the page standard's storage key: %q", bad)
	}
	// What the page does load is the one script and the one stylesheet.
	loads := regexp.MustCompile(`(?i)<(script|link)\b[^>]*>`).FindAllString(page, -1)
	if len(loads) != 2 {
		t.Errorf("the page has %d script or link elements, want the script and the stylesheet: %q", len(loads), loads)
	}
}

// markupSinks are the ways a script can turn a string into markup or code.
var markupSinks = regexp.MustCompile(`\b(innerHTML|outerHTML|insertAdjacentHTML|createContextualFragment|srcdoc|DOMParser|document\.write(ln)?|eval)\b|\bnew\s+Function\b|\bset(Timeout|Interval)\s*\(\s*["'` + "`" + `]`)

// proseFunction is the one function that may place markup: a record's or a
// chapter's prose as the record site's renderer wrote it (D21). Step 12 adds
// it; until then no sink is allowed anywhere.
const proseFunction = "placeProse"

// sinksOutsideProse reports each markup sink in js outside the body of the
// one function that places rendered prose.
func sinksOutsideProse(js string) []string {
	allowed := [2]int{-1, -1}
	if m := regexp.MustCompile(`(?m)^function ` + proseFunction + `\(`).FindStringIndex(js); m != nil {
		if end := strings.Index(js[m[0]:], "\n}\n"); end >= 0 {
			allowed = [2]int{m[0], m[0] + end}
		}
	}
	var bad []string
	for _, m := range markupSinks.FindAllStringIndex(js, -1) {
		if m[0] >= allowed[0] && m[1] <= allowed[1] {
			continue
		}
		line := strings.Count(js[:m[0]], "\n") + 1
		bad = append(bad, js[m[0]:m[1]]+" at line "+strconv.Itoa(line))
	}
	return bad
}

// The script builds every element itself and sets words as text: none of
// the ways a string becomes markup or code appears in it (D21).
func TestScriptSetsNoMarkup(t *testing.T) {
	if bad := sinksOutsideProse(string(boardScript)); len(bad) > 0 {
		t.Errorf("the script turns strings into markup or code:\n%s", strings.Join(bad, "\n"))
	}
	// The scan is armed, and the one function it allows is the prose's.
	for _, probe := range []string{
		"x.innerHTML = s;\n",
		"x.outerHTML = s;\n",
		"x.insertAdjacentHTML('beforeend', s);\n",
		"document.write(s);\n",
		"eval(s);\n",
		"const f = new Function(s);\n",
		"setTimeout(\"go()\", 1);\n",
		"new DOMParser().parseFromString(s, 'text/html');\n",
		"function other() {\n  x.innerHTML = s;\n}\n",
	} {
		if len(sinksOutsideProse(probe)) == 0 {
			t.Errorf("the scan let %q through", probe)
		}
	}
	if bad := sinksOutsideProse("function " + proseFunction + "(n, html) {\n  n.innerHTML = html;\n}\n"); len(bad) != 0 {
		t.Errorf("the prose function itself was refused: %q", bad)
	}
}

// Every route the board adds sits behind the same locks as step 1's: another
// host name is refused, a connection the gate does not let in gets nothing,
// every method but GET and HEAD is refused naming the two, and nothing
// beside the fixed names is served, so no request reaches the embedded
// folder by a path of its own.
func TestBoardPageRoutesAreGatedAndReadOnly(t *testing.T) {
	ts := startTestServer(t, passing().lookup, loopbackPrefixes)
	refused := startTestServer(t, failing().lookup, loopbackPrefixes)
	for path := range routeTable(handlerConfig{}) {
		if resp := parse(t, exchange(t, ts.addr, get(path, "evil.example"))); resp.StatusCode != http.StatusMisdirectedRequest {
			t.Errorf("GET %s for another host answered %d, want 421", path, resp.StatusCode)
		}
		if got := exchange(t, refused.addr, get(path, testName)); len(got) != 0 {
			t.Errorf("GET %s from a connection the gate refused got %d bytes", path, len(got))
		}
		for _, method := range []string{"POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
			req := method + " " + path + " HTTP/1.1\r\nHost: " + testName + "\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"
			resp := parse(t, exchange(t, ts.addr, req))
			if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET, HEAD" {
				t.Errorf("%s %s answered %d with Allow %q, want 405 naming GET, HEAD", method, path, resp.StatusCode, resp.Header.Get("Allow"))
			}
		}
	}
	for _, path := range []string{"/index.html", "/web/index.html", "/web/script/core.js", "/web/style/tokens.css", "/dashboard.js/", "//dashboard.js", "/dashboard.js/../web/index.html", "/script/core.js", "/audit/audit.js"} {
		if resp := parse(t, exchange(t, ts.addr, get(path, testName))); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s answered %d, want 404: only the fixed names are served", path, resp.StatusCode)
		}
	}
}
