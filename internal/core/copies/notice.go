package copies

import (
	"strconv"
	"strings"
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

	behind  []Copy
	newest  string
	scopes  bool
	restart bool
}

// Note lines, each within the style's measure under a two-column indent.
const (
	noteScopes     = "levels every copy; /plugin updates one scope"
	noteThenStart  = "then start a new session"
	noteStartToUse = "start a new session to load "
)

// NoticeOf is the notice for inv, false when the copies do not differ.
func NoticeOf(inv Inventory) (Notice, bool) {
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
// plugin is behind. It names only what was read.
func StartLine(inv Inventory) string {
	n, ok := NoticeOf(inv)
	if !ok || len(n.behind) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("abcd: ")
	if len(n.behind) == 1 {
		c := n.behind[0]
		b.WriteString(article(plainName(c)) + " is " + c.Version + ", behind " + n.newest + ".")
	} else {
		parts := make([]string, len(n.behind))
		for i, c := range n.behind {
			parts[i] = article(plainName(c)) + " (" + c.Version + ")"
		}
		last := len(parts) - 1
		b.WriteString(strconv.Itoa(len(n.behind)) + " copies are behind " + n.newest + ": " +
			strings.Join(parts[:last], ", ") + " and " + parts[last] + ".")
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
