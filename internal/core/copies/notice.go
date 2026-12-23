package copies

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// Notice is what copies that differ owe the person, said once and alike by
// the board, ahoy and the session-start line (dcn-2612071545079102): which
// copy is behind, the one step that levels every copy, and the new session a
// running plugin behind needs.
type Notice struct {
	// Lead is the warning: "User-scope plugin behind: v0.18.1", or
	// "2 copies behind v0.18.2" when more than one is.
	Lead string `json:"lead"`
	// Context names each copy behind, its version first, when more than one
	// is: "v0.18.1 · project-scope plugin".
	Context []string `json:"context,omitempty"`
	// Step is the one command that levels every copy, "" when it would
	// level none of those behind.
	Step string `json:"step,omitempty"`
	// Notes are the lines under the step: that the host's /plugin updates
	// one scope, and the new session.
	Notes []string `json:"notes,omitempty"`
	// Held is the release the copies behind wait for, set while abcd update
	// holds it for its plugin catalogue. Step is then empty, since abcd update
	// levels none of them until the catalogue names it, and Notes say so, when
	// the catalogue was read and how to look again.
	Held *Held `json:"held,omitempty"`

	behind []Copy
	// waiting are the copies behind that Held keeps where they are.
	waiting []Copy
	newest  string
	scopes  bool
	restart bool
}

// Note lines, each within the style's measure under a two-column indent.
const (
	noteScopes     = "levels every copy; /plugin updates one scope"
	noteThenStart  = "then start a new session"
	noteStartToUse = "start a new session to load "
	noteWaits      = " waits for its plugin catalogue"
	noteLooksAgain = "; " + LevelCommand + " --check looks again"
	noteLevelsOne  = "abcd update levels the copy once it is out"
	noteLevelsAll  = "abcd update levels them once it is out"
	// startWaits ends the start line's sentence about a held release.
	startWaits = " is waiting for its plugin catalogue."
)

// Waits says of h's release what the notice says of it.
func (h Held) Waits() string { return h.Release + noteWaits }

// NoticeOf is the notice for inv at now, false when the copies do not differ.
// held is the release this account last found held for its plugin catalogue,
// the zero Held when none is on record. While it is the newest release
// installed or a later one, no plugin copy from abcd's marketplace stands at it
// and a copy behind is one abcd update levels, the notice says what the copies wait for
// in place of the step: abcd update holds the binary and the plugin copies
// alike until then, so the step would send the person round in a circle
// (iss-2612230109231012).
func NoticeOf(inv Inventory, held Held, now time.Time) (Notice, bool) {
	if inv.Verdict != Differ {
		return Notice{}, false
	}
	n := Notice{newest: inv.Newest}
	levels, pluginBehind := false, false
	scopes := map[string]bool{}
	for _, c := range inv.Copies {
		if c.Kind.Plugin() {
			scopes[c.Scope] = true
		}
		if !c.Differs {
			continue
		}
		n.behind = append(n.behind, c)
		if c.waits() {
			n.waiting = append(n.waiting, c)
		}
		if c.Kind.Plugin() || c.Kind == KindPathBinary {
			levels = true
		}
		if c.Kind.Plugin() {
			pluginBehind = true
		}
		if c.Answering && (c.Kind.Plugin() || c.Kind == KindPluginByPath) {
			n.restart = true
		}
	}
	switch len(n.behind) {
	case 0:
		// Only a root that differs from itself: the warning as it stood.
		n.Lead, n.Step = "Plugin copies differ", LevelCommand
		return n, true
	case 1:
		n.Lead = capitalise(plainName(n.behind[0])) + " behind: " + n.behind[0].Version
	default:
		n.Lead = strconv.Itoa(len(n.behind)) + " copies behind " + inv.Newest
		for _, c := range n.behind {
			n.Context = append(n.Context, c.Version+" · "+plainName(c))
		}
	}
	if len(n.waiting) > 0 && held.holds(inv.Newest, now) && !inv.catalogueNamed(held.Release) {
		n.Held = &held
		n.Notes = append(n.Notes, held.Waits(), readAgo(now.Sub(held.ReadAt))+noteLooksAgain)
		switch {
		case len(n.waiting) < len(n.behind):
			n.Notes = append(n.Notes, "abcd update levels "+strconv.Itoa(len(n.waiting))+" of them once it is out")
		case len(n.behind) == 1:
			n.Notes = append(n.Notes, noteLevelsOne)
		default:
			n.Notes = append(n.Notes, noteLevelsAll)
		}
		// The new session is owed now only where abcd update never levels the
		// session's own copy; the update that levels one says it itself.
		n.restart = n.restart && !slices.ContainsFunc(n.waiting, func(c Copy) bool { return c.Answering })
		if n.restart {
			n.Notes = append(n.Notes, noteThenStart)
		}
		return n, true
	}
	if levels {
		n.Step = LevelCommand
		// The host's /plugin is the other route only for a plugin copy, and
		// it falls short only where the copies sit at more than one scope.
		if pluginBehind && len(scopes) > 1 {
			n.scopes = true
			n.Notes = append(n.Notes, noteScopes)
		}
	}
	if n.restart {
		if n.Step != "" {
			n.Notes = append(n.Notes, noteThenStart)
		} else {
			n.Notes = append(n.Notes, noteStartToUse+inv.Newest)
		}
	}
	return n, true
}

// plainName is a copy as the notice names it, in plain words.
func plainName(c Copy) string {
	if c.Answering && (c.Kind.Plugin() || c.Kind == KindPluginByPath) {
		return "this session's plugin"
	}
	switch c.Kind {
	case KindPluginUser:
		return "user-scope plugin"
	case KindPluginProject:
		return "project-scope plugin"
	case KindPluginLocal:
		return "local-scope plugin"
	case KindPluginManaged:
		return "managed plugin"
	case KindPluginByPath:
		return "plugin loaded from its folder"
	case KindPathBinary:
		return "binary on the command path"
	case KindRunning:
		return "binary answering"
	}
	return c.What
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// article is a plain name as a sentence carries it.
func article(name string) string {
	if strings.HasPrefix(name, "this ") {
		return name
	}
	return "the " + name
}

// StartLine is the line shown to the person at a session's start, "" when
// there is nothing to say: no copy is behind another installed copy. It says
// what the notice says, as one sentence each: the copy behind, abcd update
// when it levels a copy behind, and the new session when the session's own
// plugin is behind; or, while held keeps a release from being offered
// (NoticeOf), what the copies wait for, that abcd update levels them then,
// when the catalogue was read and how to look again. It names only what was
// read.
func StartLine(inv Inventory, held Held, now time.Time) string {
	n, ok := NoticeOf(inv, held, now)
	if !ok || len(n.behind) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("abcd: ")
	if len(n.behind) == 1 {
		c := n.behind[0]
		b.WriteString(article(plainName(c)) + " is " + c.Version + ", behind " + n.newest)
		switch {
		case n.Held == nil:
			b.WriteString(".")
		case n.Held.Release == n.newest:
			b.WriteString(", which" + startWaits)
		default:
			b.WriteString(". " + n.Held.Release + startWaits)
		}
	} else {
		parts := make([]string, len(n.behind))
		for i, c := range n.behind {
			parts[i] = article(plainName(c)) + " (" + c.Version + ")"
		}
		last := len(parts) - 1
		b.WriteString(strconv.Itoa(len(n.behind)) + " copies are behind " + n.newest + ": " +
			strings.Join(parts[:last], ", ") + " and " + parts[last] + ".")
		if n.Held != nil {
			b.WriteString(" " + n.Held.Release + startWaits)
		}
	}
	if n.Held != nil {
		b.WriteString(" `" + LevelCommand + "` will level " + n.waitingNames() + " once that is out.")
		if n.restart {
			b.WriteString(" Then start a new session.")
		}
		b.WriteString(" The catalogue was " + readAgo(now.Sub(n.Held.ReadAt)) + "; `" + LevelCommand + " --check` looks again.")
		return b.String()
	}
	if n.Step != "" {
		b.WriteString(" Run `" + n.Step + "`, which levels every copy")
		if n.scopes {
			b.WriteString("; /plugin updates one scope")
		}
		b.WriteString(".")
	}
	switch {
	case n.restart && n.Step != "":
		b.WriteString(" Then start a new session.")
	case n.restart:
		b.WriteString(" Start a new session to load " + n.newest + ".")
	}
	return b.String()
}

// waitingNames is the copies abcd update levels once the catalogue is out, as
// the start line's sentence takes them: "it" or "them" when they are every
// copy behind, else each by name.
func (n Notice) waitingNames() string {
	if len(n.waiting) == len(n.behind) {
		if len(n.waiting) == 1 {
			return "it"
		}
		return "them"
	}
	names := make([]string, len(n.waiting))
	for i, c := range n.waiting {
		names[i] = article(plainName(c))
	}
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}
