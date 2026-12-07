package rules

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// hostileWord holds every rune class the fill record masks: an escape
// sequence, a C1 control, a bidi override, a zero-width space and the two
// Unicode line separators.
const hostileWord = "Op\x1b[31mus\u009b\u202e\u200b\u2028\u2029"

// unmasked names the first rune of s the fill record should have masked.
func unmasked(s string) string {
	for _, r := range s {
		switch {
		case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f, r == 0x202e, r == 0x200b, r == 0x2028, r == 0x2029:
			return fmt.Sprintf("%U", r)
		}
	}
	return ""
}

// wantCleanRecord fails unless rec holds every hostile value in the form the
// fill record keeps: words masked and cut to maxFillTextRunes, whole runes;
// a window share that is negative, past maxWindowPct or not a number
// dropped; a root commit that is not a full lower-case object name dropped.
func wantCleanRecord(t *testing.T, what string, rec FillRecord) {
	t.Helper()
	for name, w := range map[string]string{"model": rec.Model, "effort": rec.Effort} {
		if u := unmasked(w); u != "" {
			t.Errorf("%s: the %s keeps %s: %q", what, name, u, w)
		}
		if n := utf8.RuneCountInString(w); n > maxFillTextRunes {
			t.Errorf("%s: the %s is %d runes, past the %d cut", what, name, n, maxFillTextRunes)
		}
		if !utf8.ValidString(w) {
			t.Errorf("%s: the %s was cut inside a rune: %q", what, name, w)
		}
	}
	if rec.FiveHour != nil {
		t.Errorf("%s: a negative window share was kept: %+v", what, *rec.FiveHour)
	}
	if rec.SevenDay != nil {
		t.Errorf("%s: a window share past %v was kept: %+v", what, float64(maxWindowPct), *rec.SevenDay)
	}
	if rec.RootCommit != "" {
		t.Errorf("%s: a root commit that is no full lower-case object name was kept: %q", what, rec.RootCommit)
	}
}

// TestFillRecordMasksAndCutsHostileWords: what the status line hands the
// writer is kept only in the fill record's own form, however hostile: a
// model holding every masked rune class and past the cut, an effort of
// four-byte runes past the cut, a negative share and one past any window, a
// root commit in upper case and a short one. The file on disk holds none of
// it raw, and reads back clean.
func TestFillRecordMasksAndCutsHostileWords(t *testing.T) {
	for _, root := range []string{strings.Repeat("A", 40), "0123abc"} {
		home := fillHome(t)
		neg, huge := -1.0, 1e308
		pct := 30.0
		rec := FillRecord{
			UsedPercentage: &pct, At: "2026-12-04T21:15:00Z",
			Model:      hostileWord + strings.Repeat("é", 80),
			Effort:     strings.Repeat("\U0001D54F", 70),
			FiveHour:   &UsageWindow{UsedPercentage: &neg},
			SevenDay:   &UsageWindow{UsedPercentage: &huge},
			RootCommit: root,
		}
		if err := WriteFillRecord(home, "s1", rec); err != nil {
			t.Fatalf("WriteFillRecord: %v", err)
		}
		raw, err := os.ReadFile(fillFile(home, "s1"))
		if err != nil {
			t.Fatal(err)
		}
		var onDisk FillRecord
		if err := json.Unmarshal(raw, &onDisk); err != nil {
			t.Fatalf("the fill file is not JSON: %v\n%s", err, raw)
		}
		wantCleanRecord(t, "on disk", onDisk)
		if !strings.HasPrefix(onDisk.Model, "Op?[31mus") {
			t.Errorf("the model lost its readable text: %q", onDisk.Model)
		}
		if n := utf8.RuneCountInString(onDisk.Effort); n != maxFillTextRunes {
			t.Errorf("the effort is %d runes, want it cut at %d whole runes", n, maxFillTextRunes)
		}
		got, ok := ReadFillRecord(home, "s1")
		if !ok {
			t.Fatal("the record written did not read back")
		}
		wantCleanRecord(t, "read back", got)
	}
	// A share that is not a number is dropped before it can fail the write.
	home := fillHome(t)
	pct, nan := 30.0, math.NaN()
	if err := WriteFillRecord(home, "s1", FillRecord{UsedPercentage: &pct, At: "2026-12-04T21:15:00Z",
		FiveHour: &UsageWindow{UsedPercentage: &nan}}); err != nil {
		t.Fatalf("a window share that is not a number failed the write: %v", err)
	}
	if got, _ := ReadFillRecord(home, "s1"); got.FiveHour != nil {
		t.Errorf("a window share that is not a number was kept: %+v", *got.FiveHour)
	}
}

// TestFillRecordReadNormalisesAHandLaidFile: a fill file the status line did
// not write — laid by hand, by an older abcd or by anything else this account
// runs — is read back in the fill record's form: its words masked and cut,
// its bad window shares and its malformed root commit dropped, its reset
// written in UTC.
func TestFillRecordReadNormalisesAHandLaidFile(t *testing.T) {
	home := fillHome(t)
	body := `{"used_percentage":12,"at":"2026-12-04T22:15:00+01:00",` +
		`"model":"Op\u001b[31mus\u009b\u202e\u200b\u2028\u2029` + strings.Repeat("x", 100) + `",` +
		`"effort":"` + strings.Repeat("é", 90) + `",` +
		`"five_hour":{"used_percentage":-5},"seven_day":{"used_percentage":20000},` +
		`"root_commit":"` + strings.Repeat("F", 40) + `"}`
	if err := os.WriteFile(fillFile(home, "laid"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	all, err := ReadFillRecords(home)
	if err != nil || len(all) != 1 {
		t.Fatalf("ReadFillRecords = %+v, %v; want the one laid file", all, err)
	}
	wantCleanRecord(t, "every record", all[0])
	if all[0].At != "2026-12-04T21:15:00Z" {
		t.Errorf("the time = %q, want it in UTC", all[0].At)
	}
	one, ok := ReadFillRecord(home, "laid")
	if !ok {
		t.Fatal("the laid file did not read as the session's record")
	}
	wantCleanRecord(t, "the session's record", one)

	resets := `{"used_percentage":12,"at":"2026-12-04T22:15:00Z","five_hour":{"used_percentage":3,"resets_at":"2026-12-05T01:00:00+01:00"},"seven_day":{"resets_at":"soon\u001b"}}`
	if err := os.WriteFile(fillFile(home, "laid"), []byte(resets), 0o600); err != nil {
		t.Fatal(err)
	}
	one, _ = ReadFillRecord(home, "laid")
	if one.FiveHour == nil || one.FiveHour.ResetsAt != "2026-12-05T00:00:00Z" {
		t.Errorf("five-hour window = %+v, want its reset in UTC", one.FiveHour)
	}
	if one.SevenDay != nil {
		t.Errorf("a window whose reset is no instant, with no share, was kept: %+v", *one.SevenDay)
	}
}

// TestReadFillRecordsReadsAtMostTheBound: a fill directory holding more files
// than maxFillFiles is read only to the bound, the most recently written
// first, so the oldest are the ones left unread.
func TestReadFillRecordsReadsAtMostTheBound(t *testing.T) {
	home := fillHome(t)
	const extra = 5
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < maxFillFiles+extra; i++ {
		session := fmt.Sprintf("s-%04d", i)
		body := fmt.Sprintf(`{"used_percentage":%d,"at":"%s"}`, i%100, base.Add(time.Duration(i)*time.Minute).Format(time.RFC3339))
		p := fillFile(home, session)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		mod := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	all, err := ReadFillRecords(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != maxFillFiles {
		t.Fatalf("read %d records from %d files, want the bound %d", len(all), maxFillFiles+extra, maxFillFiles)
	}
	newest := base.Add(time.Duration(maxFillFiles+extra-1) * time.Minute).Format(time.RFC3339)
	oldestKept := base.Add(time.Duration(extra) * time.Minute).Format(time.RFC3339)
	if all[0].At != newest || all[len(all)-1].At != oldestKept {
		t.Errorf("read %s down to %s, want %s down to %s: the oldest files are the ones left unread",
			all[0].At, all[len(all)-1].At, newest, oldestKept)
	}
}
