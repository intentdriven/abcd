package oracle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/layered"
)

// Every reason a setup would end with nothing kept is met before a key is
// kept or used and before any call, and each way out a refusal names works
// when it is followed as it is written.

// refusedFirst holds a setup that must be refused before it does anything:
// CheckConnect refuses it, Connect refuses it, no request reaches the service,
// and neither the configuration nor the key store changes. It returns
// Connect's refusal.
func refusedFirst(t *testing.T, f *fx, req ConnectRequest, calls func() int) string {
	t.Helper()
	files := func() string {
		var all strings.Builder
		for _, name := range []string{"config.json", credential.StoreFileName, credential.IndexFileName} {
			raw, err := os.ReadFile(machineFile(f, name))
			fmt.Fprintf(&all, "%s: %t %s\n", name, err == nil, raw)
		}
		return all.String()
	}
	before, had := files(), calls()
	if err := CheckConnect(req); err == nil {
		t.Errorf("CheckConnect admitted the setup")
	}
	_, err := Connect(context.Background(), req)
	if err == nil {
		t.Fatalf("Connect set it up")
	}
	if n := calls() - had; n != 0 {
		t.Errorf("%d call(s) reached the service for a setup that cannot be kept: %v", n, err)
	}
	if after := files(); after != before {
		t.Errorf("a refused setup changed the machine's files:\n%s\nwas:\n%s", after, before)
	}
	return err.Error()
}

func count(p *provFake) func() int { return func() int { return int(p.calls.Load()) } }

// A checkout's own route to a name hides the machine's route of that name from
// a read made there; the write reads the machine's file alone, so the setup
// judges that file alone too.
func TestACheckoutsRouteHidesNoneOfTheMachinesFromTheCheck(t *testing.T) {
	roles := `"cold-reading-comparative":"desk/m","cold-reading-detection":"desk/m",` +
		`"cold-reading-entailment":"desk/m","cold-reading-widening":"desk/m"`
	for name, tc := range map[string]struct {
		family, repo string
		stranded     string
	}{
		"a role":      {"roles", `{"oracle":{"roles":{` + roles + `}}}`, "oracle.roles.cold-reading-detection"},
		"a judgement": {"judgements", `{"oracle":{"judgements":{"duplicate-match":"host"}}}`, "oracle.judgements.duplicate-match"},
	} {
		t.Run(name, func(t *testing.T) {
			f, p := connectedThenRemoved(t)
			editByHand(t, f, func(o map[string]any) {
				for _, family := range []string{"roles", "judgements"} {
					if family != tc.family {
						delete(o, family)
					}
				}
				o["api"] = map[string]any{"desk": map[string]any{"base_url": "http://127.0.0.1:1", "models": []string{"m"}}}
			})
			f.repoConfig(tc.repo)
			req := connectReq(f, p.base())
			req.Models, req.KeyName = []string{laterModel}, "later"
			said := refusedFirst(t, f, req, count(p))
			for _, want := range []string{tc.stranded, "--model " + earlierModel, "no route was changed"} {
				if !strings.Contains(said, want) {
					t.Errorf("the refusal does not say %q: %s", want, said)
				}
			}
		})
	}
}

// A route of another provider, hidden the same way, is named with that
// provider's block, which the file does hold.
func TestAHiddenRouteOfAnotherProviderIsNamedWithItsBlock(t *testing.T) {
	p := newProvFake(t, 200, chat(laterModel, "ok"))
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["m"]}},` +
		`"judgements":{"duplicate-match":"shadow:desk/old"}}}`)
	f.repoConfig(`{"oracle":{"judgements":{"duplicate-match":"host"}}}`)
	req := connectReq(f, p.base())
	req.Models = []string{laterModel}
	said := refusedFirst(t, f, req, count(p))
	for _, want := range []string{"oracle.judgements.duplicate-match", "add old to oracle.api.desk.models", "remove the route"} {
		if !strings.Contains(said, want) {
			t.Errorf("the refusal does not say %q: %s", want, said)
		}
	}
}

// A checkout's denylist is in force for a setup run in it, so no refusal there
// offers to list a model it refuses. The route in the way is named all the
// same, with a model named or one still to be picked.
func TestNoWayOutTheCheckoutsDenylistRefusesIsOffered(t *testing.T) {
	const desk = `"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["m"]}},`
	for name, tc := range map[string]struct {
		machine, denied, route string
		picking                bool
	}{
		"another provider's block": {`{"oracle":{` + desk + `"judgements":{"duplicate-match":"shadow:desk/vendorx/old"}}}`,
			"vendorx/*", "desk/vendorx/old", false},
		"the block being set up": {`{"oracle":{"judgements":{"duplicate-match":"shadow:openrouter/old"}}}`,
			"old", "openrouter/old", false},
		"a model still to be picked": {`{"oracle":{"judgements":{"duplicate-match":"shadow:openrouter/old"}}}`,
			"old", "openrouter/old", true},
	} {
		t.Run(name, func(t *testing.T) {
			svc := newListingFake(t, 200, []string{earlierModel}, 200)
			f := newFx(t)
			f.machineConfig(tc.machine)
			f.repoConfig(`{"oracle":{"judgements":{"duplicate-match":"host"},"denylist":["` + tc.denied + `"]}}`)
			req := connectReq(f, svc.base())
			if tc.picking {
				req.Models = nil
				req.Pick = func(context.Context, []string) (string, error) { t.Error("the picker ran"); return earlierModel, nil }
			}
			said := refusedFirst(t, f, req, func() int { listed, asked := svc.seen(); return len(listed) + len(asked) })
			if !strings.Contains(said, "oracle.judgements.duplicate-match -> "+tc.route) {
				t.Errorf("the refusal does not name the route: %s", said)
			}
			if !strings.Contains(said, "remove the route") && !strings.Contains(said, "take those routes out") {
				t.Errorf("the refusal names no way on: %s", said)
			}
			for _, refused := range []string{"--model ", "add " + strings.TrimPrefix(tc.route, "desk/") + " to "} {
				if strings.Contains(said, refused) {
					t.Errorf("the refusal offers what the denylist refuses (%q): %s", refused, said)
				}
			}
		})
	}
}

// With the model still to be picked, what no pick could mend is refused before
// the service is asked what it lists.
func TestWhatNoPickCanMendIsRefusedBeforeTheListing(t *testing.T) {
	for name, machine := range map[string]string{
		"two stranded models": `{"oracle":{"roles":{"release-changelog-composer":"openrouter/one"},` +
			`"judgements":{"duplicate-match":"shadow:openrouter/two"}}}`,
		"another provider's": `{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["m"]}},` +
			`"judgements":{"duplicate-match":"shadow:desk/old"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			svc := newListingFake(t, 200, []string{"one", "two"}, 200)
			f := newFx(t)
			f.machineConfig(machine)
			f.repoConfig(`{"oracle":{"judgements":{"duplicate-match":"host"}}}`)
			req := connectReq(f, svc.base())
			req.Models = nil
			req.Pick = func(context.Context, []string) (string, error) { t.Error("the picker ran"); return "one", nil }
			refusedFirst(t, f, req, func() int { listed, asked := svc.seen(); return len(listed) + len(asked) })
		})
	}
}

// One stranded model leaves a pick that mends it, so the listing goes ahead.
func TestOneStrandedModelCanStillBePicked(t *testing.T) {
	f, _ := connectedThenRemoved(t)
	svc := newListingFake(t, 200, []string{earlierModel}, 200)
	req := connectReq(f, svc.base())
	req.Models = nil
	req.Pick = func(context.Context, []string) (string, error) { return earlierModel, nil }
	if err := CheckConnect(req); err != nil {
		t.Fatalf("CheckConnect: %v", err)
	}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	f.loadAPI()
}

// A home that is refused, or none at all, keeps nothing, whatever the key's
// home, so nothing is asked of the service. The home is what the refusal
// names, on a machine with a keychain tool and on one without.
func TestASetupWithNoUsableHomeCallsNothing(t *testing.T) {
	t.Setenv("ABCD_TEST_PROVIDER_KEY", callKey)
	machines := map[string]func() func(){
		"a keychain tool":  credential.SwapEmptyKeychainForTest,
		"no keychain tool": credential.SwapAbsentKeychainForTest,
	}
	for _, home := range KeyHomes() {
		for name, picking := range map[string]bool{
			"a keychain tool, named": false, "a keychain tool, picking": true,
			"no keychain tool, named": false, "no keychain tool, picking": true,
		} {
			machine, _, _ := strings.Cut(name, ",")
			t.Run(home+" "+name, func(t *testing.T) {
				t.Cleanup(machines[machine]())
				svc := newListingFake(t, 200, []string{earlierModel}, 200)
				f := newFx(t)
				req := connectReq(f, svc.base())
				req.Roots = layered.Roots{Repo: f.roots.Repo, HomeRefused: true}
				req.Home = home
				switch home {
				case KeyHomeNone:
					req.Key = ""
				case KeyHomeExternal:
					req.Key, req.Pointer = "", credential.Pointer{Env: "ABCD_TEST_PROVIDER_KEY"}
				}
				if picking {
					req.Models = nil
					req.Pick = func(context.Context, []string) (string, error) { return earlierModel, nil }
				}
				said := refusedFirst(t, f, req, func() int { listed, asked := svc.seen(); return len(listed) + len(asked) })
				if !strings.Contains(said, "HOME") {
					t.Errorf("the refusal does not say what to change: %s", said)
				}
			})
		}
	}
}

// What the write would meet in the home itself is met before the call.
func TestAHomeNothingCanBeWrittenToIsRefusedBeforeTheCall(t *testing.T) {
	for name, tc := range map[string]struct {
		homes   []string
		prepare func(t *testing.T, f *fx)
		want    string
	}{
		"~/.abcd.noindex is a link": {[]string{KeyHomeNone, KeyHomeABCD}, func(t *testing.T, f *fx) {
			if err := os.Symlink(t.TempDir(), abcdhome.Path(f.roots.Home)); err != nil {
				t.Fatal(err)
			}
		}, "symlink"},
		"the configuration's lock is a link": {[]string{KeyHomeNone, KeyHomeABCD}, func(t *testing.T, f *fx) {
			if err := os.MkdirAll(abcdhome.Path(f.roots.Home), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(t.TempDir(), "elsewhere"), abcdhome.Path(f.roots.Home, configLockFileName)); err != nil {
				t.Fatal(err)
			}
		}, "not a regular file"},
		"the configuration's lock cannot be opened": {[]string{KeyHomeNone, KeyHomeABCD}, func(t *testing.T, f *fx) {
			if err := os.MkdirAll(abcdhome.Path(f.roots.Home), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(abcdhome.Path(f.roots.Home, configLockFileName), nil, 0o400); err != nil {
				t.Fatal(err)
			}
		}, "cannot be opened"},
		"others can write in the folder": {[]string{KeyHomeNone, KeyHomeABCD}, func(t *testing.T, f *fx) {
			if err := os.MkdirAll(abcdhome.Path(f.roots.Home), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(abcdhome.Path(f.roots.Home), 0o777); err != nil {
				t.Fatal(err)
			}
		}, "can be written by every account"},
		"the home is read-only": {[]string{KeyHomeNone, KeyHomeABCD}, func(t *testing.T, f *fx) {
			if err := os.Chmod(f.roots.Home, 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(f.roots.Home, 0o700) })
		}, "cannot be written"},
		"the abcd home is in a working tree": {[]string{KeyHomeABCD}, func(t *testing.T, f *fx) {
			if err := os.MkdirAll(filepath.Join(f.roots.Home, ".git"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, "git working tree"},
		"the name is held by another home": {[]string{KeyHomeExternal}, func(t *testing.T, f *fx) {
			if _, err := credential.SetMachine(f.roots.Home, "openrouter", callKey); err != nil {
				t.Fatal(err)
			}
		}, "already held"},
	} {
		for _, home := range tc.homes {
			t.Run(name+", "+home, func(t *testing.T) {
				t.Setenv("ABCD_TEST_PROVIDER_KEY", callKey)
				p := newProvFake(t, 200, chat(earlierModel, "ok"))
				f := newFx(t)
				tc.prepare(t, f)
				req := connectReq(f, p.base())
				req.Home = home
				switch home {
				case KeyHomeNone:
					req.Key = ""
				case KeyHomeExternal:
					req.Key, req.Pointer = "", credential.Pointer{Env: "ABCD_TEST_PROVIDER_KEY"}
				}
				if said := refusedFirst(t, f, req, count(p)); !strings.Contains(said, tc.want) {
					t.Errorf("the refusal does not say %q: %s", tc.want, said)
				}
			})
		}
	}
}

var (
	flagWay = regexp.MustCompile(`--model ([^\s,;)]+)`)
	addWay  = regexp.MustCompile(`add ([^;]+?) to oracle\.api\.([a-z0-9_-]+)\.models`)
	keyWay  = regexp.MustCompile(`oracle\.(roles|judgements)\.([a-z0-9-]+)`)
)

// removeNamedRoutes does "take the routes out": every route said names.
func removeNamedRoutes(t *testing.T, f *fx, said string) {
	t.Helper()
	named := keyWay.FindAllStringSubmatch(said, -1)
	if len(named) == 0 {
		t.Fatalf("no route is named: %s", said)
	}
	editByHand(t, f, func(o map[string]any) {
		for _, m := range named {
			if table, ok := o[m[1]].(map[string]any); ok {
				delete(table, m[2])
			}
		}
	})
}

// A route another process adds between the check and the write is refused at
// the write, and each way out the refusal names, followed as written, ends in
// a setup that the read admits.
func TestTheWaysOutOfARefusalAtTheWriteWork(t *testing.T) {
	for _, way := range []string{"name the models", "take the routes out"} {
		t.Run(way, func(t *testing.T) {
			p := newProvFake(t, 200, chat(laterModel, "ok"))
			f := newFx(t)
			f.machineConfig(`{"oracle":{}}`)
			req := connectReq(f, p.base())
			req.Models = []string{laterModel}
			added := false
			req.Progress = func(string) func() {
				if !added {
					added = true
					editByHand(t, f, func(o map[string]any) {
						o["judgements"] = map[string]any{"duplicate-match": "shadow:openrouter/" + earlierModel}
					})
				}
				return nil
			}
			_, err := Connect(context.Background(), req)
			if err == nil {
				t.Fatal("the route added in between did not stop the write")
			}
			said := err.Error()
			f.loadAPI()
			if strings.Contains(said, "oracle.api.openrouter.models") {
				t.Errorf("the refusal names a block the file does not hold: %s", said)
			}
			if !strings.Contains(said, "the key was stored") {
				t.Errorf("the refusal does not say the key was stored: %s", said)
			}
			if way == "name the models" {
				flags := flagWay.FindAllStringSubmatch(said, -1)
				if len(flags) == 0 {
					t.Fatalf("no --model way is named: %s", said)
				}
				for _, m := range flags {
					req.Models = append(req.Models, m[1])
				}
			} else {
				removeNamedRoutes(t, f, said)
			}
			if _, err := Connect(context.Background(), req); err != nil {
				t.Fatalf("after doing what the refusal says: %v", err)
			}
			if _, ok := f.loadAPI().Provider("openrouter"); !ok {
				t.Fatal("the provider is not set up")
			}
		})
	}
}

// A file already in that state: what its refusal says to add goes in the block
// it names, and an addition it does not offer is one the read would refuse.
func TestTheReadsWaysOutWork(t *testing.T) {
	full := make([]string, MaxModels)
	for i := range full {
		full[i] = fmt.Sprintf(`"m%d"`, i)
	}
	for name, tc := range map[string]struct {
		file   string
		offers []string // the blocks an addition is offered to
	}{
		"two blocks": {`{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["new"]},` +
			`"other":{"base_url":"http://127.0.0.1:2","models":["new"]}},` +
			`"roles":{"release-changelog-composer":"desk/old"},"judgements":{"duplicate-match":"shadow:other/older"}}}`,
			[]string{"desk", "other"}},
		"a kind that lists no path": {`{"oracle":{"api":{"v":{"api":"vertex","base_url":"https://aiplatform.googleapis.com/v1","models":["gemini-x"]}},` +
			`"judgements":{"duplicate-match":"shadow:v/vendor/model"}}}`, nil},
		"a full list": {`{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":[` + strings.Join(full, ",") + `]}},` +
			`"judgements":{"duplicate-match":"shadow:desk/old"}}}`, nil},
		"not a model's name": {`{"oracle":{"api":{"desk":{"base_url":"http://127.0.0.1:1","models":["new"]}},` +
			`"judgements":{"duplicate-match":"shadow:desk/a b"}}}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			f.machineConfig(tc.file)
			said := f.loadAPIErr().Error()
			adds := addWay.FindAllStringSubmatch(said, -1)
			var blocks []string
			for _, m := range adds {
				blocks = append(blocks, m[2])
			}
			if !slices.Equal(blocks, tc.offers) {
				t.Errorf("an addition is offered to %v, want %v: %s", blocks, tc.offers, said)
			}
			if !strings.Contains(said, "remove the route") {
				t.Errorf("the refusal does not offer to remove the route: %s", said)
			}
			if len(adds) > 0 {
				editByHand(t, f, func(o map[string]any) {
					for _, m := range adds {
						block := o["api"].(map[string]any)[m[2]].(map[string]any)
						models := block["models"].([]any)
						for _, model := range strings.Split(m[1], ", ") {
							models = append(models, model)
						}
						block["models"] = models
					}
				})
				f.loadAPI()
				f.machineConfig(tc.file)
			}
			removeNamedRoutes(t, f, said)
			f.loadAPI()
		})
	}
}

// A setup refused for a route it could not list offers no --model for it.
func TestASetupOffersNoModelItsBlockCannotList(t *testing.T) {
	f := newFx(t)
	f.machineConfig(`{"oracle":{"judgements":{"duplicate-match":"shadow:gemini/vendor/model"}}}`)
	req := vertexConnectReq(f, "")
	req.Provider = "gemini"
	err := CheckConnect(req)
	var stranded *UnlistedRoutesError
	if err == nil || errors.As(err, &stranded) {
		t.Fatalf("CheckConnect = %v, want the setup's own refusal", err)
	}
	if flagWay.MatchString(err.Error()) {
		t.Errorf("a --model way is offered that the block cannot take: %v", err)
	}
	removeNamedRoutes(t, f, err.Error())
	if err := CheckConnect(req); err != nil {
		t.Fatalf("after doing what the refusal says: %v", err)
	}
}
