package release

import (
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// The acknowledgement of a reporter (itd-2612251109551385): a line that cites a
// record holding the address of an outside report says so and links it. abcd
// appends the sentence from the record, as it appends the citation, so the
// composer cannot leave it out. The release digest keeps the same line. No
// person is named.

// acknowledgement opens the sentence.
const acknowledgement = "The reporter is acknowledged: "

// acknowledge appends to each entry's text one link for each address among the
// records its line cites, in citation order. An entry whose records carry none
// is returned as it was given. A line the sentence would take past the line cap
// is refused to the composer, who shortens the prose, or is told which records'
// lists fill the line.
func acknowledge(cut Cut, entries []ChangelogEntry, rs *reasons) []ChangelogEntry {
	reports := map[string][]string{}
	for _, e := range append(append([]Entry{}, cut.Added...), cut.Removed...) {
		if len(e.reports) > 0 {
			reports[e.ID] = forgerepo.JoinReports(reports[e.ID], e.reports...)
		}
	}
	if len(reports) == 0 {
		return entries
	}
	out := append([]ChangelogEntry(nil), entries...)
	for i, e := range out {
		var links, linked []string
		for _, id := range e.Records {
			if len(reports[id]) > 0 {
				linked = append(linked, id)
				links = forgerepo.JoinReports(links, reports[id]...)
			}
		}
		if len(links) == 0 {
			continue
		}
		text := e.Text
		if !endsSentence(strings.TrimRight(text, " *_`\")]'")) {
			text += "."
		}
		sentence := " " + acknowledgement + strings.Join(links, ", ") + "."
		// No prose is short enough where the links leave no room for one byte
		// and its full stop: the records' lists are what to shorten.
		if len(sentence)+len("a.") > maxEntryProseBytes {
			rs.add(ReasonTextOversize, fmt.Sprintf("entries[%d].text", i),
				"the acknowledgement abcd appends for %s is %d bytes on its own (max %d for the whole line), so no shorter text can fit; shorten those records' %s lists",
				strings.Join(linked, ", "), len(sentence), maxEntryProseBytes, issueschema.ReportedInKey)
			continue
		}
		text += sentence
		if len(text) > maxEntryProseBytes {
			rs.add(ReasonTextOversize, fmt.Sprintf("entries[%d].text", i),
				"the line is %d bytes with the reporter's acknowledgement abcd appends (max %d); shorten its text",
				len(text), maxEntryProseBytes)
			continue
		}
		out[i].Text = text
	}
	return out
}
