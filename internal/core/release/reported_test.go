package release

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/gittest"
)

const (
	ackOrigin = "https://github.com/o/r.git"
	ackOne    = "https://github.com/o/r/issues/1"
	ackTwo    = "https://github.com/o/r/pull/2"
	acks      = "# Thanks\n"
)

// acknowledgedRepo is a ready cut whose fix iss-51 came from ackOne, whose
// intent itd-73 came from ackOne and ackTwo, and whose iss-52 holds another
// repository's address.
func acknowledgedRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	r := digestRepo(t, existingDigest)
	r.Git("remote", "add", "origin", ackOrigin)
	r.Write("ACKNOWLEDGEMENTS.md", acks)
	r.Write(resolvedDir+"iss-51-crash.md", "---\nid: iss-51\nimpact: fix\nreported_in: [\""+ackOne+"\"]\n---\n\ncrash.\n")
	r.Write(resolvedDir+"iss-52-other.md", "---\nid: iss-52\nimpact: fix\nreported_in: [\"https://github.com/o/other/issues/3\"]\n---\n\nother.\n")
	r.Write(resolvedDir+"iss-97-toctou.md", "---\nid: iss-97\nimpact: internal\nreported_in: [\"https://github.com/o/r/issues/9\"]\n---\n\nprivate.\n")
	r.Write(shippedDir+"itd-73-derived-versioning.md",
		"---\nid: itd-73\nimpact: additive\nreported_in: [\""+ackOne+"\", \""+ackTwo+"\"]\n---\n\n# A Version Is A Fact\n\nthe version is derived.\n")
	r.Commit("give the records their reports")
	return r
}

func ackEntries() []ChangelogEntry {
	return []ChangelogEntry{
		{Section: SectionFixed, Records: []string{"iss-51"}, Text: "**The crash is gone.** It no longer crashes"},
		{Section: SectionFixed, Records: []string{"iss-52"}, Text: "The other thing works."},
		{Section: SectionAdded, Records: []string{"itd-73"}, Text: "**A version is a fact.** Derived, not typed."},
	}
}

func TestIngestAcknowledgesTheReporterOnTheLine(t *testing.T) {
	r := acknowledgedRepo(t)
	res, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", ackEntries()), cutAt)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if !res.Written {
		t.Fatalf("nothing was written; refusals %v", refusalKinds(res.Cut))
	}
	got := readChangelog(t, r.Root())
	for _, want := range []string{
		"- **The crash is gone.** It no longer crashes. The reporter is acknowledged: " + ackOne + ". (iss-51)\n",
		"- The other thing works. (iss-52)\n",
		"- **A version is a fact.** Derived, not typed. The reporter is acknowledged: " + ackOne + ", " + ackTwo + ". (itd-73)\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("CHANGELOG.md lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "issues/9") || strings.Contains(got, "o/other") {
		t.Errorf("an internal record's or another repository's address reached the notes:\n%s", got)
	}

	rel := readDigest(t, r.Root()).Releases[0]
	var lines []string
	for _, e := range rel.Entries {
		lines = append(lines, e.Line)
	}
	for _, line := range lines {
		if !strings.Contains(got, "- "+line+" (") {
			t.Errorf("the digest keeps another line than the CHANGELOG: %q", line)
		}
	}
	if n := strings.Count(strings.Join(lines, "\n"), "The reporter is acknowledged"); n != 2 {
		t.Errorf("the digest acknowledges %d lines, want 2: %v", n, lines)
	}

	data := r.Git("show", "HEAD:ACKNOWLEDGEMENTS.md")
	if data != strings.TrimRight(acks, "\n") {
		t.Errorf("ACKNOWLEDGEMENTS.md changed in history: %q", data)
	}
	if out := r.Git("status", "--porcelain", "--", "ACKNOWLEDGEMENTS.md"); out != "" {
		t.Errorf("the cut touched ACKNOWLEDGEMENTS.md: %q", out)
	}
}

// One line citing two records keeps one link for each address among them, and
// a line that names no report is the composer's own.
func TestIngestAcknowledgesOneLinkForEachAddressAmongCitedRecords(t *testing.T) {
	r := acknowledgedRepo(t)
	entries := []ChangelogEntry{
		{Section: SectionFixed, Records: []string{"iss-51", "iss-52"}, Text: "Two fixes."},
		{Section: SectionAdded, Records: []string{"itd-73"}, Text: "Derived versions."},
	}
	if _, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", entries), cutAt); err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	want := "- Two fixes. The reporter is acknowledged: " + ackOne + ". (iss-51, iss-52)\n"
	if got := readChangelog(t, r.Root()); !strings.Contains(got, want) {
		t.Errorf("CHANGELOG.md lacks %q:\n%s", want, got)
	}
}

// A line the sentence would push past the line cap is refused to the composer,
// before anything is written.
func TestIngestRefusesALineTheSentenceWouldPushPastTheCap(t *testing.T) {
	r := acknowledgedRepo(t)
	before := readChangelog(t, r.Root())
	entries := ackEntries()
	entries[0].Text = strings.Repeat("a", maxEntryProseBytes-10) + "."
	_, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", entries), cutAt)
	// The digest refuses the same line later, so the reason's place is what
	// shows this refusal is the one that answered.
	wantOversizeAtFirstLine(t, err, strconv.Itoa(maxEntryProseBytes))
	if readChangelog(t, r.Root()) != before {
		t.Error("a refused cut wrote the changelog")
	}
}

// wantOversizeAtFirstLine fails unless err refuses entries[0].text as too long,
// in words holding each of wants.
func wantOversizeAtFirstLine(t *testing.T, err error, wants ...string) {
	t.Helper()
	var pr *PayloadRefusal
	if !errors.As(err, &pr) {
		t.Fatalf("err = %v (%T), want a *PayloadRefusal", err, err)
	}
	for _, r := range pr.Reasons {
		if r.Code != ReasonTextOversize || r.At != "entries[0].text" {
			continue
		}
		for _, want := range wants {
			if !strings.Contains(r.Detail, want) {
				t.Errorf("the reason lacks %q: %s", want, r.Detail)
			}
		}
		return
	}
	t.Fatalf("no %s reason at entries[0].text: %v", ReasonTextOversize, err)
}

// Where the links alone fill the line no shorter text helps, so the refusal
// names the records whose lists are what to shorten.
func TestIngestNamesTheRecordsWhoseAddressesFillTheLine(t *testing.T) {
	r := acknowledgedRepo(t)
	// Ten addresses is the most one record holds, so the line is filled by the
	// records it cites. Measured as the line carries them, without quotes.
	var ids, links []string
	for n := 101; len(strings.Join(links, ", ")) <= maxEntryProseBytes; n++ {
		var held []string
		for range forgerepo.MaxReports {
			links = append(links, "https://github.com/o/r/issues/"+strconv.Itoa(len(links)+10))
			held = append(held, links[len(links)-1])
		}
		id := "iss-" + strconv.Itoa(n)
		ids = append(ids, id)
		r.Write(resolvedDir+id+"-many.md", "---\nid: "+id+"\nimpact: fix\nreported_in: [\""+strings.Join(held, "\", \"")+"\"]\n---\n\nmany.\n")
	}
	r.Commit("records whose addresses together take more than a line")
	before := readChangelog(t, r.Root())
	entries := ackEntries()
	entries[0].Records = append([]string{"iss-51", "iss-52"}, ids...)
	entries[0].Text = "A."
	entries = []ChangelogEntry{entries[0], entries[2]}

	_, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", entries), cutAt)
	wantOversizeAtFirstLine(t, err, "for iss-51, "+strings.Join(ids, ", ")+" is", "reported_in", "lists")
	if strings.Contains(err.Error(), "shorten its text") {
		t.Errorf("the refusal asks for a shorter text, which cannot help: %v", err)
	}
	if readChangelog(t, r.Root()) != before {
		t.Error("a refused cut wrote the changelog")
	}
}

// A record that leaves a terminal folder is cited like any other, and its line
// acknowledges its reporter.
func TestIngestAcknowledgesTheReporterOfARemovedRecord(t *testing.T) {
	r := releasedRepo(t)
	r.Git("remote", "add", "origin", ackOrigin)
	r.Write("CHANGELOG.md", baseChangelog)
	r.Write(shippedDir+"itd-40-superseded.md", "---\nid: itd-40\nimpact: additive\nreported_in: [\""+ackTwo+"\"]\n---\n\n# Forty\n")
	r.Commit("a shipped intent at the base, from a report")
	r.Git("tag", "-d", "v0.4.0")
	r.Git("tag", "v0.4.0")

	r.Remove(shippedDir + "itd-40-superseded.md")
	r.Record(shippedDir+"itd-73-derived.md", "itd-73", "additive")
	r.Commit("supersede one intent, ship another")

	entries := []ChangelogEntry{
		{Section: SectionAdded, Records: []string{"itd-73"}, Text: "Derived versions."},
		{Section: SectionAdded, Records: []string{"itd-40"}, Text: "The old way is gone."},
	}
	// A removed intent is cited by the changelog and not announced on the page.
	page := &PressReleasePayload{Headlines: []Headline{{Records: []string{"itd-73"}, Text: "Derived versions."}}}
	res, err := Ingest(r.Root(), liveSurface(), marshalPage(t, "v0.4.1", entries, page), cutAt)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if !res.Written {
		t.Fatalf("nothing was written; refusals %v", refusalKinds(res.Cut))
	}
	want := "- The old way is gone. The reporter is acknowledged: " + ackTwo + ". (itd-40)\n"
	if got := readChangelog(t, r.Root()); !strings.Contains(got, want) {
		t.Errorf("CHANGELOG.md lacks %q:\n%s", want, got)
	}
}

// A cited record whose reported_in the address rule refuses is named with the
// rule and never the value, and the cut is made without its acknowledgement.
func TestIngestNamesARecordWhoseReportItCannotRead(t *testing.T) {
	r := acknowledgedRepo(t)
	r.Write(resolvedDir+"iss-51-crash.md", "---\nid: iss-51\nimpact: fix\nreported_in: [\"jane@example.org\"]\n---\n\ncrash.\n")
	r.Write(shippedDir+"itd-73-derived-versioning.md",
		"---\nid: itd-73\nimpact: additive\nreported_in: jane@example.org\n---\n\n# A Version Is A Fact\n\nthe version is derived.\n")
	r.Commit("two reports the address rule refuses")

	res, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", ackEntries()), cutAt)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if !res.Written {
		t.Fatalf("a report that cannot be read stopped the cut: %v", refusalKinds(res.Cut))
	}
	var ids []string
	for _, u := range res.Cut.ReportsNotRead {
		ids = append(ids, u.ID)
		if u.Reason == "" {
			t.Errorf("%s is named without its reason", u.ID)
		}
	}
	slices.Sort(ids)
	if strings.Join(ids, " ") != "iss-51 itd-73" {
		t.Errorf("ReportsNotRead = %+v, want iss-51 and itd-73", res.Cut.ReportsNotRead)
	}
	out, err := json.Marshal(res.Cut)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"reports_not_read":[{"id":`) {
		t.Errorf("the JSON does not tell it: %s", out)
	}
	got := readChangelog(t, r.Root())
	if strings.Contains(got+string(out), "jane") {
		t.Errorf("the value was repeated:\n%s\n%s", got, out)
	}
	if strings.Contains(got, "acknowledged") {
		t.Errorf("a line acknowledges a report that was not read:\n%s", got)
	}
}

// A repository whose records carry no address composes the section it did.
func TestIngestWithNoAddressComposesTheSectionItDid(t *testing.T) {
	r := shippableRepo(t)
	if _, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", goodEntries()), cutAt); err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if got := readChangelog(t, r.Root()); strings.Contains(got, "acknowledged") {
		t.Errorf("a repository with no address gained a sentence:\n%s", got)
	}
}

// Where git does not say where origin is, no address can be compared: the cut
// is made, and each cited record that carries one is named with that reason
// and never the address.
func TestIngestNamesTheRecordsItCouldNotCompareWithOrigin(t *testing.T) {
	r := acknowledgedRepo(t)
	gittest.ShimGit(t, []string{"remote", "get-url", "origin"}, "", 128)

	res, err := Ingest(r.Root(), liveSurface(), marshalPayload(t, "v0.4.1", ackEntries()), cutAt)
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	if !res.Written {
		t.Fatalf("a git that failed stopped the cut: %v", refusalKinds(res.Cut))
	}
	var ids []string
	for _, u := range res.Cut.ReportsNotRead {
		ids = append(ids, u.ID)
		if !strings.HasPrefix(u.Reason, "git could not read where origin is") || strings.Contains(u.Reason, "github.com") {
			t.Errorf("%s: reason = %q", u.ID, u.Reason)
		}
	}
	slices.Sort(ids)
	if strings.Join(ids, " ") != "iss-51 iss-52 itd-73" {
		t.Errorf("ReportsNotRead = %+v, want iss-51, iss-52 and itd-73", res.Cut.ReportsNotRead)
	}
	if got := readChangelog(t, r.Root()); strings.Contains(got, "The reporter is acknowledged") {
		t.Errorf("an address was linked without the comparison:\n%s", got)
	}
}
