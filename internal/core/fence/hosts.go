package fence

import (
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// hosts gives the model's endpoint, what the person added and, for a lane whose
// worktree holds a go.mod, the hosts its modules come from
// (dcn-2610222041427241).
func (d *deriver) hosts() {
	l := d.l
	if d.err != nil || l.Endpoint == "" {
		return
	}
	d.reach("the model's endpoint", l.Endpoint)
	for i, h := range l.Hosts {
		p, ok := pattern(h)
		if !ok {
			d.fail("the added host %s is not a host, or is too broad to allow", shown(h, i))
			return
		}
		d.host = append(d.host, p)
	}
	if l.Go == (Go{}) {
		return
	}
	switch _, err := d.look(filepath.Join(l.Dir, "go.mod")); {
	case errors.Is(err, fs.ErrNotExist):
		return
	case err != nil:
		d.fail("whether the worktree holds a go.mod could not be told")
		return
	}
	for _, e := range strings.FieldsFunc(l.Go.Proxy, func(r rune) bool { return r == ',' || r == '|' }) {
		e = strings.TrimSpace(e)
		switch {
		case e == "" || e == "direct" || e == "off" || strings.HasPrefix(e, "file://") || filepath.IsAbs(e):
			continue
		case !strings.Contains(e, ":/"):
			e = "https://" + e // as the go command reads one with no scheme
		}
		d.reach("GOPROXY", e)
	}
	// GOSUMDB is a name, with a key after a plus, and may give an address.
	if f := strings.Fields(l.Go.SumDB); len(f) > 0 && f[0] != "off" {
		name, _, _ := strings.Cut(f[0], "+")
		if len(f) > 1 {
			name = f[1]
		}
		d.reach("GOSUMDB", name)
	}
	for _, v := range []struct{ name, patterns string }{{"GOPRIVATE", l.Go.Private}, {"GONOPROXY", l.Go.NoProxy}} {
		for i, e := range strings.Split(v.patterns, ",") {
			if e = strings.TrimSpace(e); e == "" {
				continue
			}
			h, _, _ := strings.Cut(e, "/")
			if p, ok := pattern(h); ok {
				d.host = append(d.host, p)
			} else {
				d.leftOut = append(d.leftOut, v.name+"'s pattern "+shown(e, i)+", whose host is too broad to allow or is none")
			}
		}
	}
}

// shown is the entry at index i of a list as a message names it: as it is
// written, or by its place alone where it could hold a password.
func shown(entry string, i int) string {
	if strings.Contains(entry, "@") || strings.Contains(entry, "://") {
		return fmt.Sprintf("number %d (its value is not repeated here)", i+1)
	}
	return strconv.Quote(entry)
}

// reach gives the host of an address. A refusal does not repeat the address,
// which can hold a password.
func (d *deriver) reach(what, address string) {
	h, ok := address, true
	if strings.Contains(address, "://") {
		u, err := url.Parse(address)
		if ok = err == nil && (u.Scheme == "https" || u.Scheme == "http"); ok {
			h = u.Host
		}
	}
	if h, ok2 := concrete(h); ok && ok2 {
		d.host = append(d.host, h)
		return
	}
	d.fail("%s names no host that can be read (the value is not repeated here)", what)
}

var hostLabelRe = regexp.MustCompile(`^[a-z0-9_](?:[a-z0-9_-]{0,61}[a-z0-9_])?$`)

// numberRe is a last part that a resolver may read as part of an address, in
// figures or in hexadecimal, so it ends no name.
var numberRe = regexp.MustCompile(`^(?:[0-9]+|0x[0-9a-f]*)$`)

// concrete is h as one host with its port, if it has one: a name of two parts
// or more, localhost, or an address, one of IPv6 in brackets.
func concrete(h string) (string, bool) {
	// Lower case would read some letters outside ASCII as ASCII ones.
	if strings.ContainsFunc(h, func(r rune) bool { return r > '~' }) {
		return "", false
	}
	h = strings.ToLower(h)
	name, port, hasPort := h, "", false
	if rest, v6 := strings.CutPrefix(h, "["); v6 {
		in, after, ok := strings.Cut(rest, "]")
		a, err := netip.ParseAddr(in)
		if !ok || err != nil || !a.Is6() || a.Zone() != "" {
			return "", false
		}
		if after == "" {
			return h, true
		}
		name, port, hasPort = "localhost", strings.TrimPrefix(after, ":"), true
		if !strings.HasPrefix(after, ":") {
			return "", false
		}
	} else {
		name, port, hasPort = strings.Cut(h, ":")
	}
	if hasPort {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 || strconv.FormatUint(n, 10) != port {
			return "", false
		}
	}
	if _, err := netip.ParseAddr(name); err == nil || name == "localhost" {
		return h, true
	}
	labels := strings.Split(name, ".")
	for _, l := range labels {
		if !hostLabelRe.MatchString(l) {
			return "", false
		}
	}
	return h, len(labels) > 1 && len(name) <= 253 && !numberRe.MatchString(labels[len(labels)-1])
}

// pattern is h as a host, or as "*." before a name of two parts or more. A
// broader pattern, or one with a wildcard elsewhere, is none.
func pattern(h string) (string, bool) {
	rest, wild := strings.CutPrefix(h, "*.")
	c, ok := concrete(rest)
	if !wild || !ok {
		return c, ok
	}
	name, _, _ := strings.Cut(c, ":")
	if _, err := netip.ParseAddr(name); err == nil || name == "localhost" || strings.HasPrefix(c, "[") {
		return "", false
	}
	return "*." + c, true
}
