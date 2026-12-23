package copies

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// iss-2612230109231012: while abcd update holds a release for its plugin
// catalogue, the notice says what the copies behind wait for, not to run the
// command that would only hold them again.

var heldNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

// heldAt is v0.19.1 held an hour before heldNow, its catalogue at v0.19.0.
func heldAt() Held {
	return Held{Release: "v0.19.1", Names: "v0.19.0", ReadAt: heldNow.Add(-time.Hour)}
}

// heldLater is v0.19.2 held an hour before heldNow, its catalogue at v0.19.1.
func heldLater() Held {
	return Held{Release: "v0.19.2", Names: "v0.19.1", ReadAt: heldNow.Add(-time.Hour)}
}

// compared is an inventory of cs, compared as Read compares them.
func compared(cs ...Copy) Inventory {
	inv := Inventory{Copies: cs}
	for i := range inv.Copies {
		inv.Copies[i].Release = true
	}
	compareCopies(&inv)
	return inv
}

var (
	sessionPlugin = Copy{Kind: KindPluginUser, Scope: "user", PluginID: MarketplaceID, Version: "v0.19.0", Answering: true}
	projectPlugin = Copy{Kind: KindPluginProject, Scope: "project", PluginID: MarketplaceID, Version: "v0.18.3"}
	otherMarket   = Copy{Kind: KindPluginUser, Scope: "user", PluginID: "abcd@elsewhere", Version: "v0.19.0", Answering: true}
	fromFolder    = Copy{Kind: KindPluginByPath, Version: "v0.19.0", Answering: true}
	pathBehind    = Copy{Kind: KindPathBinary, Version: "v0.18.3"}
	// Copies standing at the held release.
	userAtNewest    = Copy{Kind: KindPluginUser, Scope: "user", PluginID: MarketplaceID, Version: "v0.19.1"}
	projectAtNewest = Copy{Kind: KindPluginProject, Scope: "project", PluginID: MarketplaceID, Version: "v0.19.1"}
	otherAtNewest   = Copy{Kind: KindPluginUser, Scope: "user", PluginID: "abcd@elsewhere", Version: "v0.19.1"}
	folderAtNewest  = Copy{Kind: KindPluginByPath, Version: "v0.19.1"}
	pathNewest      = Copy{Kind: KindPathBinary, Version: "v0.19.1"}
	newestRunning   = Copy{Kind: KindRunning, Version: "v0.19.1"}
)

// TestAHeldReleaseIsWaitedForNotUpdatedTo: each copy abcd update levels, the
// binary on the command path included, is said to wait, on both forms, with no
// step; what it never levels is counted apart and keeps its own new session.
func TestAHeldReleaseIsWaitedForNotUpdatedTo(t *testing.T) {
	nameless := heldAt()
	nameless.Names = ""
	for name, tc := range map[string]struct {
		inv   Inventory
		held  Held
		lead  string
		notes string
		line  string
	}{
		"the session's plugin": {compared(sessionPlugin, pathNewest), heldAt(),
			"This session's plugin behind: v0.19.0",
			"v0.19.1 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels the copy once it is out",
			"abcd: this session's plugin is v0.19.0, behind v0.19.1, which is waiting for its plugin catalogue. `abcd update` will level it once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."},
		"a catalogue that names no release": {compared(sessionPlugin, pathNewest), nameless,
			"This session's plugin behind: v0.19.0",
			"v0.19.1 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels the copy once it is out",
			"abcd: this session's plugin is v0.19.0, behind v0.19.1, which is waiting for its plugin catalogue. `abcd update` will level it once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."},
		"the binary on the command path alone": {compared(pathBehind, newestRunning), heldAt(),
			"Binary on the command path behind: v0.18.3",
			"v0.19.1 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels the copy once it is out",
			"abcd: the binary on the command path is v0.18.3, behind v0.19.1, which is waiting for its plugin catalogue. `abcd update` will level it once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."},
		"the plugin and the binary": {compared(sessionPlugin, pathBehind, newestRunning), heldAt(),
			"2 copies behind v0.19.1",
			"v0.19.1 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels them once it is out",
			"abcd: 2 copies are behind v0.19.1: this session's plugin (v0.19.0) and the binary on the command path (v0.18.3). v0.19.1 is waiting for its plugin catalogue. `abcd update` will level them once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."},
		"a release later than every copy": {compared(sessionPlugin, pathNewest), heldLater(),
			"This session's plugin behind: v0.19.0",
			"v0.19.2 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels the copy once it is out",
			"abcd: this session's plugin is v0.19.0, behind v0.19.1. v0.19.2 is waiting for its plugin catalogue. `abcd update` will level it once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."},
		"a later release, a plugin copy at the newest installed": {compared(userAtNewest, projectPlugin, pathBehind, newestRunning), heldLater(),
			"2 copies behind v0.19.1",
			"v0.19.2 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels them once it is out",
			"abcd: 2 copies are behind v0.19.1: the project-scope plugin (v0.18.3) and the binary on the command path (v0.18.3). v0.19.2 is waiting for its plugin catalogue. `abcd update` will level them once that is out. The catalogue was read 1 h ago; `abcd update --check` looks again."},
		"a plugin from its folder beside them": {compared(fromFolder, projectPlugin, pathBehind, newestRunning), heldAt(),
			"3 copies behind v0.19.1",
			"v0.19.1 waits for its plugin catalogue|read 1 h ago; abcd update --check looks again|abcd update levels 2 of them once it is out|then start a new session",
			"abcd: 3 copies are behind v0.19.1: this session's plugin (v0.19.0), the project-scope plugin (v0.18.3) and the binary on the command path (v0.18.3). v0.19.1 is waiting for its plugin catalogue. `abcd update` will level the project-scope plugin and the binary on the command path once that is out. Then start a new session. The catalogue was read 1 h ago; `abcd update --check` looks again."},
	} {
		t.Run(name, func(t *testing.T) {
			n, ok := NoticeOf(tc.inv, tc.held, heldNow)
			if !ok || n.Lead != tc.lead || n.Step != "" || strings.Join(n.Notes, "|") != tc.notes {
				t.Errorf("notice = %+v", n)
			}
			if n.Held == nil || *n.Held != tc.held {
				t.Errorf("notice carries held %+v, want %+v", n.Held, tc.held)
			}
			for _, l := range append(append([]string{n.Lead}, n.Context...), n.Notes...) {
				if len([]rune(l)) > 52-4 {
					t.Errorf("line %q is over the measure under a four-column indent", l)
				}
			}
			if line := StartLine(tc.inv, tc.held, heldNow); line != tc.line {
				t.Errorf("start line = %q\nwant         %q", line, tc.line)
			}
		})
	}
}

// TestAWaitingCopyIsGivenNoStep: while a release is held, a copy abcd update
// levels loses its step, one it never levels keeps its own, and the inventory
// handed in is left as it was.
func TestAWaitingCopyIsGivenNoStep(t *testing.T) {
	inv := WithSteps(compared(projectPlugin, pathBehind, otherMarket, newestRunning), HostHelp{})
	before := append([]Copy(nil), inv.Copies...)
	for i, wantStep := range []bool{true, true, true, false} {
		if got := inv.Copies[i].Step != ""; got != wantStep {
			t.Fatalf("%s with no hold: step %q", inv.Copies[i].Kind, inv.Copies[i].Step)
		}
	}
	out := WithoutHeldSteps(inv)
	for i, want := range []string{"", "", inv.Copies[2].Step, ""} {
		if got := out.Copies[i].Step; got != want {
			t.Errorf("%s while held: step %q, want %q", out.Copies[i].Kind, got, want)
		}
	}
	if !reflect.DeepEqual(inv.Copies, before) {
		t.Errorf("the inventory handed in changed: %+v", inv.Copies)
	}
}

// TestAHoldThatDoesNotApplyChangesNothing: a record that is stale, dated in
// the future, or of an earlier release or none, a plugin copy from abcd's marketplace
// already at the release, which shows the catalogue has named it, copies abcd
// update never levels, and copies that agree each read as they do with no
// record.
func TestAHoldThatDoesNotApplyChangesNothing(t *testing.T) {
	at := func(d time.Duration) Held {
		h := heldAt()
		h.ReadAt = heldNow.Add(d)
		return h
	}
	other := heldAt()
	other.Release = "v0.19.0"
	behind := compared(sessionPlugin, pathNewest)
	for name, tc := range map[string]struct {
		inv  Inventory
		held Held
	}{
		"read a day ago":                 {behind, at(-HeldFor)},
		"read in the future":             {behind, at(time.Second)},
		"an earlier release":             {behind, other},
		"a release that is none":         {behind, Held{Release: "vnext", ReadAt: heldNow}},
		"a later one, copies agreeing":   {compared(pathNewest, newestRunning), heldLater()},
		"a plugin loaded from a folder":  {compared(fromFolder, pathNewest), heldAt()},
		"the user-scope plugin at it":    {compared(userAtNewest, projectPlugin), heldAt()},
		"the project-scope plugin at it": {compared(projectAtNewest, pathBehind, newestRunning), heldAt()},
		"a plugin of another market":     {compared(otherMarket, pathNewest), heldAt()},
		"a root differing from itself":   {compared(Copy{Kind: KindPluginUser, PluginID: MarketplaceID, Version: "v0.19.1", BinaryVersion: "v0.19.0"}), heldAt()},
		"copies that agree at a release": {compared(pathNewest, newestRunning), heldAt()},
	} {
		t.Run(name, func(t *testing.T) {
			got, gotOK := NoticeOf(tc.inv, tc.held, heldNow)
			want, wantOK := NoticeOf(tc.inv, Held{}, heldNow)
			got.waiting, want.waiting = nil, nil
			if gotOK != wantOK || !reflect.DeepEqual(got, want) || got.Held != nil {
				t.Errorf("notice = %+v, want %+v", got, want)
			}
			if got, want := StartLine(tc.inv, tc.held, heldNow), StartLine(tc.inv, Held{}, heldNow); got != want {
				t.Errorf("start line = %q, want %q", got, want)
			}
		})
	}
	// The day's last second still holds, so the bound is HeldFor and no less.
	if n, _ := NoticeOf(behind, at(-HeldFor+time.Second), heldNow); n.Held == nil {
		t.Error("a reading just under a day old no longer holds")
	}
	// With no record the plain step stands.
	if line := StartLine(behind, Held{}, heldNow); line != "abcd: this session's plugin is v0.19.0, behind v0.19.1. Run `abcd update`, which levels every copy. Then start a new session." {
		t.Errorf("with no record the start line = %q", line)
	}
}

// TestOnlyAbcdsMarketplaceShowsTheCatalogueNamedIt: a copy at the held release
// from another marketplace, or loaded from its folder, says nothing of abcd's
// catalogue, so the copies abcd update levels are still said to wait.
func TestOnlyAbcdsMarketplaceShowsTheCatalogueNamedIt(t *testing.T) {
	for name, at := range map[string]Copy{"another marketplace": otherAtNewest, "a folder": folderAtNewest} {
		t.Run(name, func(t *testing.T) {
			if n, ok := NoticeOf(compared(at, projectPlugin), heldAt(), heldNow); !ok || n.Held == nil || n.Step != "" {
				t.Errorf("notice = %+v, want the copy held", n)
			}
		})
	}
}

// TestTheNoticeSaysWhenTheCatalogueWasRead: the age of the reading, in whole
// minutes under an hour and whole hours after, on the notice and the start
// line alike, each note line within the measure.
func TestTheNoticeSaysWhenTheCatalogueWasRead(t *testing.T) {
	for age, want := range map[time.Duration]string{
		0:                            "read just now",
		time.Minute - time.Second:    "read just now",
		time.Minute:                  "read 1 min ago",
		time.Hour - time.Second:      "read 59 min ago",
		time.Hour:                    "read 1 h ago",
		3*time.Hour + 59*time.Minute: "read 3 h ago",
		HeldFor - time.Second:        "read 23 h ago",
	} {
		h := heldAt()
		h.ReadAt = heldNow.Add(-age)
		inv := compared(sessionPlugin, pathNewest)
		n, _ := NoticeOf(inv, h, heldNow)
		note := want + "; abcd update --check looks again"
		if len(n.Notes) != 3 || n.Notes[1] != note {
			t.Errorf("%s old: notes = %q, want %q second", age, n.Notes, note)
		}
		if len(note) > 52-4 {
			t.Errorf("line %q is over the measure under a four-column indent", note)
		}
		sentence := "The catalogue was " + want + "; `abcd update --check` looks again."
		if line := StartLine(inv, h, heldNow); !strings.HasSuffix(line, sentence) {
			t.Errorf("%s old: start line = %q, want it to end %q", age, line, sentence)
		}
	}
}
