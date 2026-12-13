package dashboard

import (
	"bytes"
	"embed"
	"net/http"
)

// The board's page, its one script and its one stylesheet
// (spc-2610040741034208, "The board: one page, two views", D17): embedded in
// the binary and served by fixed name, never from a path a request names.
//
// The script and the stylesheet are each authored as ordered parts under
// web/script and web/style, one part to a step of the spec, and joined here
// in one fixed list into the one /dashboard.js and the one /dashboard.css
// the page loads. Every later step's part is registered now, as an empty
// file, so a later step fills its own file and adds no entry to a list
// another step also edits. TestBoardPageIsFixedAndEmbedded holds the lists.

//go:embed web/index.html web/script/*.js web/style/*.css
var webFS embed.FS

// scriptParts is the order the script's parts run in. The frame's parts come
// first (the helpers, the motion, the layer engine, the corners, Contents and
// the view switch); each later step's part follows, in the spec's step order;
// the keys and the start come last, so every part has said what it adds
// before the page starts.
var scriptParts = []string{
	"core", "motion", "layers", "frame", "contents", "view",
	"status", "building", "record", "island", "window", "live",
	"agents", "gates", "timeline", "computer", "brief", "exchange",
	"keys", "start",
}

// styleParts is the order the stylesheet's parts cascade in: the tokens,
// the page's base and the frame's parts, then each later step's part.
var styleParts = []string{
	"tokens", "base", "frame", "layers", "contents", "view",
	"status", "building", "record", "island", "window", "live",
	"agents", "gates", "timeline", "computer", "brief", "exchange",
}

// The served bytes, joined once when the package loads.
var (
	boardPage   = mustAsset("web/index.html")
	boardScript = joinParts("web/script/", ".js", scriptParts)
	boardStyle  = joinParts("web/style/", ".css", styleParts)
)

func mustAsset(name string) []byte {
	b, err := webFS.ReadFile(name)
	if err != nil {
		// The embed directive names every asset; a missing one is a build
		// that cannot happen.
		panic(err)
	}
	return b
}

// joinParts joins the parts in order, each under a comment naming it, so a
// line in the served file can be traced to the part it came from. An empty
// part adds its comment alone.
func joinParts(dir, ext string, parts []string) []byte {
	var b bytes.Buffer
	for _, p := range parts {
		b.WriteString("/* part: " + p + " */\n")
		data := mustAsset(dir + p + ext)
		b.Write(data)
		if len(data) > 0 && data[len(data)-1] != '\n' {
			b.WriteByte('\n')
		}
	}
	return b.Bytes()
}

// serveAsset writes one embedded asset with its type. The bytes are fixed,
// so a HEAD request gets the same headers and no body.
func serveAsset(w http.ResponseWriter, r *http.Request, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
}
