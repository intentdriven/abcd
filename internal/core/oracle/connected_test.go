package oracle

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// The connected review's setting (itd-2612241131523235, spc-2612281014127771
// step 1): oracle.connected_review, read from the person's own file alone.

const connectedBlock = `"work-gemini":{"api":"vertex","base_url":"http://127.0.0.1:9/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]}`

func connectedFile(setting string) string {
	return `{"oracle":{"api":{` + connectedBlock + `},"connected_review":` + setting + `}}`
}

func (f *fx) loadConnected() (*Connected, []string) {
	f.t.Helper()
	c, notes, err := LoadConnected(f.roots)
	if err != nil {
		f.t.Fatal(err)
	}
	return c, notes
}

func TestLoadConnectedReadsThePersonsSetting(t *testing.T) {
	f := newFx(t)
	t.Cleanup(AdmitConnectedForTest(KindVertex))
	f.machineConfig(connectedFile(`{"role":"security","place":"second","provider":"work-gemini","model":"gemini-2.5-flash","wait":"15m"}`))
	c, notes := f.loadConnected()
	if c == nil {
		t.Fatal("the person's setting was not read")
	}
	want := Connected{Role: "security", Place: "second", Provider: "work-gemini", Model: "gemini-2.5-flash",
		Wait: 15 * time.Minute, Origin: c.Origin, Admitted: true}
	if *c != want || !strings.Contains(c.Origin, "config.json") {
		t.Fatalf("connected = %+v, want %+v", *c, want)
	}
	if len(notes) != 0 {
		t.Fatalf("notes = %q", notes)
	}
}

func TestLoadConnectedIsNilWithNoSetting(t *testing.T) {
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{` + connectedBlock + `}}}`)
	if c, notes := f.loadConnected(); c != nil || len(notes) != 0 {
		t.Fatalf("connected = %+v, notes %q", c, notes)
	}
}

// TestLoadConnectedSkipsARepositorysSettingAndSaysWhereItBelongs: a
// repository cannot send a person's work anywhere, whatever it writes there.
func TestLoadConnectedSkipsARepositorysSettingAndSaysWhereItBelongs(t *testing.T) {
	f := newFx(t)
	t.Cleanup(AdmitConnectedForTest(KindVertex))
	f.repoConfig(`{"oracle":{"connected_review":{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash","anything":1}}}`)
	c, notes := f.loadConnected()
	if c != nil {
		t.Fatalf("a repository's setting was read: %+v", c)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], ConnectedKey) || !strings.Contains(notes[0], "skipped") ||
		!strings.Contains(notes[0], abcdhome.Display("config.json")) {
		t.Fatalf("the notice does not say the value is skipped and where it belongs: %q", notes)
	}
	// The person's own value still stands beside it.
	f.machineConfig(connectedFile(`{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"}`))
	if c, notes := f.loadConnected(); c == nil || c.Role != "code" || len(notes) != 1 {
		t.Fatalf("the person's setting beside a repository's: %+v, notes %q", c, notes)
	}
}

// TestAVertexSettingIsInUseAndOneOfAnotherKindIsNot: a build's review goes to
// Vertex, with no test opening the admission, and to no other kind yet.
func TestAVertexSettingIsInUseAndOneOfAnotherKindIsNot(t *testing.T) {
	f := newFx(t)
	f.machineConfig(connectedFile(`{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"}`))
	c, notes := f.loadConnected()
	if c == nil || !c.Admitted || len(notes) != 0 {
		t.Fatalf("connected = %+v, notes %q; want a Vertex setting in use", c, notes)
	}
	// A server on this computer is of the other kind.
	f.machineConfig(`{"oracle":{"api":{"local":{"base_url":"http://127.0.0.1:9/v1","models":["qwen3-coder"]}},` +
		`"connected_review":{"role":"code","provider":"local","model":"qwen3-coder"}}}`)
	c, notes = f.loadConnected()
	if c == nil || c.Admitted {
		t.Fatalf("connected = %+v, want it read and not admitted", c)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "not yet in use") || !strings.Contains(notes[0], ConnectedKey) {
		t.Fatalf("notes = %q", notes)
	}
}

// TestAConnectedSettingIsNotInUseWhileNoKindIsAdmitted: with admission closed
// the setting is named as not yet in use, whatever block it names.
func TestAConnectedSettingIsNotInUseWhileNoKindIsAdmitted(t *testing.T) {
	f := newFx(t)
	t.Cleanup(AdmitConnectedForTest(""))
	for _, provider := range []string{"work-gemini", "absent"} {
		f.machineConfig(connectedFile(`{"role":"code","provider":"` + provider + `","model":"gemini-2.5-flash"}`))
		c, notes := f.loadConnected()
		if c == nil || c.Admitted {
			t.Fatalf("%s: connected = %+v, want it read and not admitted", provider, c)
		}
		if len(notes) != 1 || !strings.Contains(notes[0], "not yet in use") || !strings.Contains(notes[0], ConnectedKey) {
			t.Fatalf("%s: notes = %q", provider, notes)
		}
	}
}

func TestLoadConnectedRefusesASettingItCannotRead(t *testing.T) {
	ok := `"provider":"work-gemini","model":"gemini-2.5-flash"`
	for name, tc := range map[string]struct{ setting, want string }{
		"not an object":    {`"work-gemini"`, "oracle.connected_review"},
		"no role":          {`{` + ok + `}`, "role"},
		"unknown role":     {`{"role":"docs",` + ok + `}`, "code or security"},
		"unknown place":    {`{"role":"code","place":"2",` + ok + `}`, "first or second"},
		"no provider":      {`{"role":"code","model":"gemini-2.5-flash"}`, "provider"},
		"no model":         {`{"role":"code","provider":"work-gemini"}`, "model"},
		"unknown member":   {`{"role":"code","class":"top",` + ok + `}`, "class"},
		"wait not a time":  {`{"role":"code","wait":"soon",` + ok + `}`, "wait"},
		"wait zero":        {`{"role":"code","wait":"0s",` + ok + `}`, "wait"},
		"wait over thirty": {`{"role":"code","wait":"31m",` + ok + `}`, "30m"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			f.machineConfig(connectedFile(tc.setting))
			c, _, err := LoadConnected(f.roots)
			if err == nil || c != nil {
				t.Fatalf("LoadConnected = %+v, %v; want a refusal", c, err)
			}
			if !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "config.json") {
				t.Fatalf("err = %v, want it to name the file and %q", err, tc.want)
			}
		})
	}
}
