package forgerepo

// report.go is the rule for the address of an outside report, the value of a
// record's reported_in (itd-2612251109551385). It has two halves kept apart:
// the shape, judged from the text alone, and the repository, judged against the
// URL of origin. What passes is an https link to one issue, change request or
// discussion, picked out by its number. No refusal ever holds the value given:
// it may be a name or a mail address.

import (
	"errors"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// MaxReports is the most addresses one record holds. A release line carries
// every address of the records it cites, so a list without a bound could fill a
// line that no prose then shortens.
const MaxReports = 10

// Each rule an address or the field can fail, named in its refusal.
var (
	ErrReportNotHTTPS    = errors.New("the address does not begin with https://")
	ErrReportExtra       = errors.New("the address carries a user, a port, a query or a fragment")
	ErrReportNotItem     = errors.New("the address is not a numbered issue, change request or discussion (https://<host>/<owner>/<repo>/issues/<n>, /pull/<n> or /discussions/<n>)")
	ErrReportElsewhere   = errors.New("the address is not in the repository origin names")
	ErrReportNoOrigin    = errors.New("there is no origin remote to compare the address with")
	ErrReportHostUnknown = errors.New("origin is an ssh address whose host is an ssh alias or a host under the address's own, or which names a port, so the two could not be compared (a url.<base>.insteadOf rule in the repository's own git configuration can give origin the address's host)")
	ErrReportNotList     = errors.New("the field is not a list of report addresses written inline on one line")
	ErrReportEntry       = errors.New("an entry of the list is not one address, bare or in double quotes (single quotes, backslashes and empty entries are not read)")
	ErrReportTooMany     = errors.New("a record holds at most " + strconv.Itoa(MaxReports) + " report addresses")
)

// maxReportBytes bounds an address before it is judged.
const maxReportBytes = 512

var (
	reportHostRe  = regexp.MustCompile(`\A[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*\z`)
	reportPartRe  = regexp.MustCompile(`\A[A-Za-z0-9_.-]+\z`)
	reportNumRe   = regexp.MustCompile(`\A[1-9][0-9]{0,9}\z`)
	reportedKinds = map[string]bool{"issues": true, "pull": true, "discussions": true}
)

// reportParts is one address, taken apart.
type reportParts struct{ host, owner, repo, kind, number string }

// url writes the address from its checked parts.
func (p reportParts) url() string {
	return "https://" + p.host + "/" + p.owner + "/" + p.repo + "/" + p.kind + "/" + p.number
}

// repository is the URL of the repository the address lies in.
func (p reportParts) repository() string { return "https://" + p.host + "/" + p.owner + "/" + p.repo }

// parseReport judges an address's shape from the text alone.
func parseReport(addr string) (reportParts, error) {
	var none reportParts
	if len(addr) > maxReportBytes {
		return none, ErrReportNotItem
	}
	if len(addr) < len("https://") || !strings.EqualFold(addr[:len("https://")], "https://") {
		return none, ErrReportNotHTTPS
	}
	if strings.ContainsAny(addr, "?#") {
		return none, ErrReportExtra
	}
	u, err := url.Parse(addr)
	if err != nil {
		// url.Parse's error holds the address, so it is never passed on. A port
		// that is not a number is one of the parts refused above.
		if _, rest, _ := strings.Cut(addr[len("https://"):], ":"); rest != "" {
			return none, ErrReportExtra
		}
		return none, ErrReportNotItem
	}
	if u.User != nil || strings.Contains(u.Host, ":") {
		return none, ErrReportExtra
	}
	// Every part is matched as written: a percent escape is refused, so no part
	// can spell what the match would not allow.
	if !reportHostRe.MatchString(u.Host) || strings.Contains(addr, "%") {
		return none, ErrReportNotItem
	}
	seg := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	if len(seg) != 4 {
		return none, ErrReportNotItem
	}
	owner, repo, kind, number := seg[0], seg[1], seg[2], seg[3]
	for _, part := range []string{owner, repo} {
		if !reportPartRe.MatchString(part) || part == "." || part == ".." {
			return none, ErrReportNotItem
		}
	}
	if strings.HasSuffix(strings.ToLower(repo), ".git") || !reportedKinds[kind] || !reportNumRe.MatchString(number) {
		return none, ErrReportNotItem
	}
	return reportParts{host: strings.ToLower(u.Host), owner: owner, repo: repo, kind: kind, number: number}, nil
}

// Report is the address written from its checked parts, or the shape rule the
// text fails. It asks nothing about origin.
func Report(addr string) (string, error) {
	p, err := parseReport(addr)
	if err != nil {
		return "", err
	}
	return p.url(), nil
}

// ReportHere is Report for an address about to be written or used: it must also
// lie in the repository origin names.
func ReportHere(addr, origin string) (string, error) {
	p, err := parseReport(addr)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(origin) == "" {
		return "", ErrReportNoOrigin
	}
	want, got := Key(origin), Key(p.repository())
	switch {
	case want != "" && got == want:
		return p.url(), nil
	case hostUnknown(origin, want, got):
		return "", ErrReportHostUnknown
	}
	return "", ErrReportElsewhere
}

// aliasLabelRe is a host of one label, portRe the port a key keeps behind one.
var (
	aliasLabelRe = regexp.MustCompile(`\A[A-Za-z0-9_-]+\z`)
	portRe       = regexp.MustCompile(`:[0-9]+\z`)
)

// hostUnknown reports whether origin, whose key is originKey, names the path
// addressKey names on a host that cannot be compared with its host: an ssh
// address whose host no public host can be named, so an alias ssh's config
// gives, or is the address's host or lies under it and differs from it by a
// port or a label ssh alone is served on. `abcd land` judges a push with its
// own narrower copy, which knows the one-label alias alone
// (internal/core/landing, looksLikeSSHAlias).
func hostUnknown(origin, originKey, addressKey string) bool {
	origin = strings.TrimSpace(origin)
	scp := !strings.Contains(origin, "://") && strings.Contains(origin, ":")
	if !scp && !strings.HasPrefix(strings.ToLower(origin), "ssh://") {
		return false
	}
	host, path := SplitKey(originKey)
	addressHost, addressPath := SplitKey(addressKey)
	name := portRe.ReplaceAllString(host, "")
	return path == addressPath &&
		(name == addressHost || strings.HasSuffix(name, "."+addressHost) || noPublicName(name))
}

// noPublicName reports whether host, lower-cased and without a port, cannot be
// a public host's name: one label other than localhost, or a last label no
// top-level domain has, which holds a hyphen or an underscore outside punycode,
// or is digits alone where the whole is no IP address.
func noPublicName(host string) bool {
	dot := strings.LastIndex(host, ".")
	if dot < 0 {
		return host != "localhost" && aliasLabelRe.MatchString(host)
	}
	last := host[dot+1:]
	if strings.HasPrefix(last, "xn--") {
		return false
	}
	if strings.ContainsAny(last, "-_") {
		return true
	}
	_, notIP := netip.ParseAddr(host)
	return notIP != nil && last != "" && strings.Trim(last, "0123456789") == ""
}

// ReportsHere keeps, of addrs, those that lie in the repository origin names,
// written from their checked parts and each once. An address of another
// repository, or of a wrong shape, counts as no address. The error is
// ErrReportHostUnknown where an address could not be compared, so that a caller
// does not pass it over in silence.
func ReportsHere(addrs []string, origin string) ([]string, error) {
	var out []string
	var unknown error
	for _, a := range addrs {
		here, err := ReportHere(a, origin)
		switch {
		case err == nil:
			out = JoinReports(out, here)
		case errors.Is(err, ErrReportHostUnknown):
			unknown = ErrReportHostUnknown
		}
	}
	return out, unknown
}

// JoinReports appends to list each of more it does not already hold, compared
// without regard to case: a forge reads an address that way.
func JoinReports(list []string, more ...string) []string {
	out := append([]string(nil), list...)
	for _, m := range more {
		held := false
		for _, have := range out {
			if strings.EqualFold(have, m) {
				held = true
				break
			}
		}
		if !held {
			out = append(out, m)
		}
	}
	return out
}

// RecordReports reads a record's reported_in from the frontmatter of the
// record's lines, each address written from its checked parts. An absent or
// null field is none. A key that stands twice, a line that only looks like the
// key, a value that runs past its line, or a value ReportList refuses is an
// error naming the rule and never the value.
func RecordReports(lines []string) ([]string, error) {
	end := frontmatter.Close(lines)
	if end < 0 {
		return nil, nil
	}
	block := lines[:end]
	if slices.ContainsFunc(block, MisplacedReportKey) {
		return nil, ErrReportNotList
	}
	f, ok := frontmatter.Fields(lines)[issueschema.ReportedInKey]
	if !ok {
		return nil, nil
	}
	if keyCount(block, issueschema.ReportedInKey) > 1 || !aloneOnItsLine(block, f.Line) {
		return nil, ErrReportNotList
	}
	return ReportList(f.Value)
}

// ReportList reads the value reported_in is written as, its comment already
// stripped: null, or one inline list of at most MaxReports addresses, each bare
// or in double quotes, returned written from their checked parts. Every reader
// of a record reads the value through it, so all of them accept or refuse one
// text for one reason.
func ReportList(value string) ([]string, error) {
	v := strings.TrimSpace(value)
	if v == "" || frontmatter.IsNull(v) {
		return nil, nil
	}
	if !strings.HasPrefix(v, "[") || !strings.HasSuffix(v, "]") {
		return nil, ErrReportNotList
	}
	inner := strings.TrimSpace(v[1 : len(v)-1])
	if inner == "" {
		return nil, nil
	}
	// No address holds a comma, so every comma parts two entries.
	entries := strings.Split(inner, ",")
	if len(entries) > MaxReports {
		return nil, ErrReportTooMany
	}
	var out []string
	for _, entry := range entries {
		item := strings.TrimSpace(entry)
		if len(item) >= 2 && item[0] == '"' && item[len(item)-1] == '"' {
			item = item[1 : len(item)-1]
		}
		if item == "" || strings.ContainsAny(item, `"'\`) {
			return nil, ErrReportEntry
		}
		a, err := Report(item)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

// MisplacedReportKey reports whether line begins, once trimmed, with the
// field's name and is not the field's own key line: it is indented, or no colon
// follows the name. Such a line may hold an address or a name, so a reader
// refuses it by the rule and repeats none of it.
func MisplacedReportKey(line string) bool {
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), issueschema.ReportedInKey)
	if !ok || (rest != "" && isNameByte(rest[0])) {
		return false
	}
	return !strings.HasPrefix(line, issueschema.ReportedInKey) || !strings.HasPrefix(strings.TrimLeft(rest, " \t"), ":")
}

// isNameByte reports whether c can continue a frontmatter key's name.
func isNameByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c|0x20 >= 'a' && c|0x20 <= 'z')
}

// keyCount is how many lines of a frontmatter block open the top-level key.
func keyCount(block []string, key string) int {
	n := 0
	for _, l := range block {
		name, _, ok := strings.Cut(l, ":")
		if ok && strings.TrimRight(name, " \t") == key {
			n++
		}
	}
	return n
}

// aloneOnItsLine reports whether nothing below line at of the block continues
// its value: the next line that is neither blank nor a comment has the shape of
// a key of its own.
func aloneOnItsLine(block []string, at int) bool {
	for _, l := range block[min(at, len(block)):] {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		return frontmatter.IsKeyLine(l)
	}
	return true
}
