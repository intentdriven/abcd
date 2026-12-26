package forgerepo

import (
	"errors"
	"strings"
	"testing"
)

func TestReportAcceptsTheThreeNumberedItems(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/o/r/issues/1":            "https://github.com/o/r/issues/1",
		"https://github.com/O/R.x_y-z/pull/2140":     "https://github.com/O/R.x_y-z/pull/2140",
		"https://GitHub.com/o/r/discussions/7":       "https://github.com/o/r/discussions/7",
		"HTTPS://github.com/o/r/issues/12":           "https://github.com/o/r/issues/12",
		"https://forge.example.org/o/r/issues/9":     "https://forge.example.org/o/r/issues/9",
		"https://ghe.example/team-1/repo/pull/10000": "https://ghe.example/team-1/repo/pull/10000",
	} {
		got, err := Report(in)
		if err != nil || got != want {
			t.Errorf("Report(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestReportRefusesEveryOtherShapeNamingTheRuleAndNotTheValue(t *testing.T) {
	for in, rule := range map[string]error{
		"Jane Reporter":                  ErrReportNotHTTPS,
		"jane@example.org":               ErrReportNotHTTPS,
		"mailto:jane@example.org":        ErrReportNotHTTPS,
		"http://github.com/o/r/issues/1": ErrReportNotHTTPS,
		"github.com/o/r/issues/1":        ErrReportNotHTTPS,
		"":                               ErrReportNotHTTPS,

		"https://jane@github.com/o/r/issues/1": ErrReportExtra,
		"https://@github.com/o/r/issues/1":     ErrReportExtra,
		"https://github.com:443/o/r/issues/1":  ErrReportExtra,
		"https://github.com:/o/r/issues/1":     ErrReportExtra,
		"https://github.com/o/r/issues/1?x=1":  ErrReportExtra,
		"https://github.com/o/r/issues/1?":     ErrReportExtra,
		"https://github.com/o/r/issues/1#jane": ErrReportExtra,
		"https://github.com/o/r/issues/1#":     ErrReportExtra,

		"https://github.com/o/r/security/advisories/GHSA-aaaa-bbbb-cccc": ErrReportNotItem,
		"https://github.com/jane":                                   ErrReportNotItem,
		"https://github.com/o/r":                                    ErrReportNotItem,
		"https://github.com/o/r/issues":                             ErrReportNotItem,
		"https://github.com/o/r/issues/0":                           ErrReportNotItem,
		"https://github.com/o/r/issues/01":                          ErrReportNotItem,
		"https://github.com/o/r/issues/abc":                         ErrReportNotItem,
		"https://github.com/o/r/issues/1/":                          ErrReportNotItem,
		"https://github.com/o/r/issues/1/x":                         ErrReportNotItem,
		"https://github.com/o/r/commit/1":                           ErrReportNotItem,
		"https://github.com/o/r/Issues/1":                           ErrReportNotItem,
		"https://github.com/o/r.git/issues/1":                       ErrReportNotItem,
		"https://github.com/o/../issues/1":                          ErrReportNotItem,
		"https://github.com/o/%72/issues/1":                         ErrReportNotItem,
		"https://github.com/o r/r/issues/1":                         ErrReportNotItem,
		"https://github.com/o/r/issues/1\nsecret":                   ErrReportNotItem,
		"https://gіthub.com/o/r/issues/1":                           ErrReportNotItem, // a Cyrillic i
		"https:///o/r/issues/1":                                     ErrReportNotItem,
		"https://" + strings.Repeat("a", 600) + ".com/o/r/issues/1": ErrReportNotItem,
	} {
		got, err := Report(in)
		if !errors.Is(err, rule) || got != "" {
			t.Errorf("Report(%q) = %q, %v; want the rule %v and no address", in, got, err, rule)
		}
		if err != nil && len(in) > 3 && strings.Contains(err.Error(), in) {
			t.Errorf("the refusal of %q repeats it: %v", in, err)
		}
	}
}

func TestReportHereIsTheRepositoryOfOrigin(t *testing.T) {
	const addr = "https://github.com/O/R/issues/1"
	for _, origin := range []string{"https://github.com/o/r", "https://github.com/o/r.git", "git@github.com:o/r.git", "ssh://git@github.com/o/r"} {
		if got, err := ReportHere(addr, origin); err != nil || got != addr {
			t.Errorf("ReportHere(%q, %q) = %q, %v; want the address", addr, origin, got, err)
		}
	}
	for origin, rule := range map[string]error{
		"https://github.com/o/other":     ErrReportElsewhere,
		"https://gitlab.com/o/r":         ErrReportElsewhere,
		"https://github.co/o/r":          ErrReportElsewhere,
		"https://github.com.evil.io/o/r": ErrReportElsewhere,
		"/tmp/x/origin.git":              ErrReportElsewhere,
		"":                               ErrReportNoOrigin,
		"   ":                            ErrReportNoOrigin,
	} {
		got, err := ReportHere(addr, origin)
		if !errors.Is(err, rule) || got != "" {
			t.Errorf("ReportHere against %q = %q, %v; want %v", origin, got, err, rule)
		}
		if err != nil && (strings.Contains(err.Error(), addr) || (strings.TrimSpace(origin) != "" && strings.Contains(err.Error(), origin))) {
			t.Errorf("the refusal repeats the address or origin: %v", err)
		}
	}
	// An ssh alias hides the host, so nothing is claimed about the repository;
	// another path, a dotted host, localhost and an https host are compared.
	for origin, rule := range map[string]error{
		"git@work:o/r.git":           ErrReportHostUnknown,
		"ssh://git@work:2222/o/r":    ErrReportHostUnknown,
		"git@work:o/other.git":       ErrReportElsewhere,
		"git@example.com:o/r.git":    ErrReportElsewhere,
		"git@localhost:o/r.git":      ErrReportElsewhere,
		"https://work/o/r.git":       ErrReportElsewhere,
		"ssh://git@github.com/o/r.x": ErrReportElsewhere,
	} {
		if _, err := ReportHere(addr, origin); !errors.Is(err, rule) {
			t.Errorf("ReportHere against %q = %v, want %v", origin, err, rule)
		}
	}
	// An alias with a dot, the usual form for a second account: a host no public
	// name can be. A host that can be one stays a host of its own.
	for origin, rule := range map[string]error{
		"git@github.com-work:o/r.git":                 ErrReportHostUnknown,
		"github.com-personal:o/r":                     ErrReportHostUnknown,
		"ssh://git@GitHub.com_work:2222/o/r.git":      ErrReportHostUnknown,
		"git@github.com.2:o/r.git":                    ErrReportHostUnknown,
		"git@gitlab.example.org:o/r.git":              ErrReportElsewhere,
		"git@my_host.example-site.com:o/r.git":        ErrReportElsewhere,
		"git@example.xn--p1ai:o/r.git":                ErrReportElsewhere,
		"git@192.0.2.1:o/r.git":                       ErrReportElsewhere,
		"ssh://git@192.0.2.1:2222/o/r.git":            ErrReportElsewhere,
		"ssh://git@[2001:db8::1]:2222/o/r.git":        ErrReportElsewhere,
		"ssh://git@[2001:db8::1]/o/r.git":             ErrReportElsewhere,
		"git@github.com-work:o/other.git":             ErrReportElsewhere,
		"https://github.com-work/o/r.git":             ErrReportElsewhere,
		"ssh://git@gitlab.example.org:2222/o/r.git":   ErrReportElsewhere,
		"ssh://git@github.com-personal:22/o/r.git":    ErrReportHostUnknown,
		"ssh://git@github.com-personal:2222/o/r.git/": ErrReportHostUnknown,
	} {
		if _, err := ReportHere(addr, origin); !errors.Is(err, rule) {
			t.Errorf("ReportHere against %q = %v, want %v", origin, err, rule)
		}
	}
	// The same path on the forge's own host, under a port or a name ssh alone
	// uses, is not another repository. Another host is, and so is every https
	// origin that differs.
	for _, c := range []struct {
		address, origin string
		rule            error
	}{
		{addr, "ssh://git@github.com:2222/o/r.git", ErrReportHostUnknown},
		{addr, "ssh://git@ssh.github.com:443/o/r.git", ErrReportHostUnknown},
		{addr, "git@ssh.github.com:o/r.git", ErrReportHostUnknown},
		{"https://gitlab.com/o/r/issues/1", "ssh://git@altssh.gitlab.com:443/o/r.git", ErrReportHostUnknown},
		{addr, "ssh://git@gitlab.com:2222/o/r.git", ErrReportElsewhere},
		{addr, "git@notgithub.com:o/r.git", ErrReportElsewhere},
		{addr, "ssh://git@ssh.github.com:443/o/other.git", ErrReportElsewhere},
		{addr, "https://ssh.github.com/o/r.git", ErrReportElsewhere},
		{addr, "https://github.com:8443/o/r.git", ErrReportElsewhere},
	} {
		if _, err := ReportHere(c.address, c.origin); !errors.Is(err, c.rule) {
			t.Errorf("ReportHere(%q, %q) = %v, want %v", c.address, c.origin, err, c.rule)
		}
	}
	if _, err := ReportsHere([]string{addr}, "git@work:o/r.git"); !errors.Is(err, ErrReportHostUnknown) {
		t.Errorf("ReportsHere against an alias = %v, want it said", err)
	}
	// The shape is judged first, so a malformed value never reaches origin.
	if _, err := ReportHere("jane@example.org", "https://github.com/o/r"); !errors.Is(err, ErrReportNotHTTPS) {
		t.Errorf("ReportHere of a mail address = %v", err)
	}
}

func TestReportsHereKeepsOnlyOriginsAddressesOnce(t *testing.T) {
	in := []string{
		"https://github.com/o/r/issues/1",
		"https://github.com/o/other/issues/2",
		"https://github.com/O/R/issues/1",
		"nonsense",
		"https://github.com/o/r/pull/3",
	}
	got, err := ReportsHere(in, "git@github.com:o/r.git")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://github.com/o/r/issues/1", "https://github.com/o/r/pull/3"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("ReportsHere = %v, want %v", got, want)
	}
	if got, err := ReportsHere(in, ""); len(got) != 0 || err != nil {
		t.Errorf("ReportsHere with no origin = %v, want none", got)
	}
}

func TestRecordReportsReadsTheList(t *testing.T) {
	read := func(block string) ([]string, error) {
		return RecordReports(strings.Split("---\nid: itd-1\n"+block+"---\n\nbody\n", "\n"))
	}
	for name, c := range map[string]struct {
		block string
		want  string
	}{
		"absent":     {"", ""},
		"null":       {"reported_in:\n", ""},
		"tilde":      {"reported_in: ~\n", ""},
		"empty list": {"reported_in: []\n", ""},
		"quoted":     {"reported_in: [\"https://github.com/o/r/issues/1\", \"https://github.com/o/r/pull/2\"]\n", "https://github.com/o/r/issues/1 https://github.com/o/r/pull/2"},
		"bare":       {"reported_in: [https://github.com/o/r/discussions/3]\n", "https://github.com/o/r/discussions/3"},
	} {
		got, err := read(c.block)
		if err != nil || strings.Join(got, " ") != c.want {
			t.Errorf("%s: RecordReports = %v, %v; want %q", name, got, err, c.want)
		}
	}
	for name, block := range map[string]string{
		"scalar":           "reported_in: https://github.com/o/r/issues/1\n",
		"a name":           "reported_in: [Jane Reporter]\n",
		"a mail":           "reported_in: [\"jane@example.org\"]\n",
		"an advisory":      "reported_in: [\"https://github.com/o/r/security/advisories/GHSA-x\"]\n",
		"one bad of two":   "reported_in: [\"https://github.com/o/r/issues/1\", \"jane\"]\n",
		"block indented":   "reported_in:\n  - jane@example.org\n",
		"block unindented": "reported_in:\n- jane@example.org\n",
		"block after gap":  "reported_in:\n\n  - jane@example.org\n",
		"unclosed":         "reported_in: [\"https://github.com/o/r/issues/1\"\n",
		// Lines below an inline list, and a key that stands twice, are read too.
		"a list then an item":     "reported_in: [\"https://github.com/o/r/issues/1\"]\n  - jane@example.org\n",
		"a list then a flat item": "reported_in: [\"https://github.com/o/r/issues/1\"]\n\n- jane@example.org\n",
		"a list then a line":      "reported_in: []\njane@example.org\n",
		"a list then no key":      "reported_in: []\n: jane@example.org\n",
		"a list then an address":  "reported_in: [\"https://github.com/o/r/issues/1\"]\nhttps://github.com/o/r/issues/2\n",
		"a list then a mail":      "reported_in: [\"https://github.com/o/r/issues/1\"]\njane@example.org: see the thread\n",
		"the key twice":           "reported_in: [\"https://github.com/o/r/issues/1\"]\nslug: s\nreported_in: [jane@example.org]\n",
		"the key twice, spaced":   "reported_in: []\nreported_in : [jane@example.org]\n",
	} {
		got, err := read(block)
		if err == nil || len(got) != 0 {
			t.Errorf("%s: RecordReports = %v, %v; want a refusal", name, got, err)
			continue
		}
		for _, v := range []string{"jane", "Jane", "advisories"} {
			if strings.Contains(err.Error(), v) {
				t.Errorf("%s: the refusal repeats the value: %v", name, err)
			}
		}
	}
}

// Only the frontmatter is read: a body that spells the field, or indents a list
// under a line, changes nothing.
func TestRecordReportsNeverReadsTheBody(t *testing.T) {
	record := "---\nid: itd-1\nreported_in: [\"https://github.com/o/r/issues/1\"]\n# a comment\nslug: s\n---\n\nreported_in: [jane]\n  - jane\n"
	got, err := RecordReports(strings.Split(record, "\n"))
	if err != nil || strings.Join(got, " ") != "https://github.com/o/r/issues/1" {
		t.Errorf("RecordReports = %v, %v", got, err)
	}
}
