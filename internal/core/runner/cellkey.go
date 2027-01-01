package runner

// cellkey.go is the one key a model-matrix cell is handed (cellenv.go), and
// the address it may go to: its route's provider block's base URL, and no
// other (dcn-2612161057230220).
//
// The key is the credential the block names, resolved by that name as for
// abcd's own calls. Where the store holds none, the person's shell gives one
// thing alone: a vendor's own key, for a block at that vendor's own address.
// Either way it is handed over in one variable, and the launch ledger is told
// its name and never its value.
//
// The claude harness calls Anthropic's own address, so there the block must
// sit at it, and it takes a key, a sign-in or an address its settings name over
// what it is started with, so there they must name none.
//
// opencode is told the block's address in the run's own file, as it is for a
// server on this machine, and the package that calls it, and is then asked,
// before it holds the key, what its settings for the block come to: a file it
// reads before or after abcd's could change them, or add a header, or a model's
// own address. They must be the block abcd wrote, whole, the key reading empty.
// Asked by hand on 2026-12-16 about 25 provider names, opencode 1.18.31 added
// nothing to a block of its own accord, so nothing more is let pass. Its answer
// is its whole configuration, the person's own keys included, of which abcd
// reads that block alone and keeps nothing.
//
// That is what opencode was told, and not where the key goes. Where it goes was
// watched by hand on 2026-12-16: opencode 1.18.31 with a made-up key, under 34
// provider names it knows that are not refused here (signsInItself), each model
// call sent to a listener on this machine. The key arrived at the block's
// address each time. The other hosts opencode tried, its model list's and a
// package registry's, were cut off before anything was sent, so what it would
// have sent them was not seen, and neither was any other name or version.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// claudeKeyVar is the variable the claude harness reads its key from,
// claudeHost the host it calls where nothing names another, and claudeBase the
// base URL a block for it has.
const (
	claudeKeyVar = "ANTHROPIC_API_KEY"
	claudeHost   = "api.anthropic.com"
	claudeBase   = "https://" + claudeHost + "/v1"
)

// vendorHosts are the variables the vendors a route can name have their own
// tools read, each with that vendor's host: what a shell holds there is that
// vendor's key, whatever provider a block calls by its name.
var vendorHosts = map[string]string{
	claudeKeyVar:         claudeHost,
	"OPENAI_API_KEY":     "api.openai.com",
	"OPENROUTER_API_KEY": "openrouter.ai",
}

// compatiblePackage is the package opencode calls a block through: the one for
// any OpenAI-compatible address, which a block is. In the hand run above, every
// name tried through it sent the key to the block's base URL, but xai, whose
// calls failed through it and reached that address through its own package. A
// provider opencode knows by name has a package of its own that may build an
// address from other settings, so that one is named only for the four in
// ownPackage, whose routes need it.
const compatiblePackage = "@ai-sdk/openai-compatible"

var ownPackage = map[string]string{
	"anthropic":  "@ai-sdk/anthropic",
	"openai":     "@ai-sdk/openai",
	"openrouter": "@openrouter/ai-sdk-provider",
	"xai":        "@ai-sdk/xai",
}

// signsInItself are the names found, by hand, to sign in or to call an address
// of their own whatever the block says. gitlab sent the key to the block's
// address and called gitlab.com as well; google-vertex-anthropic asked for a
// Google sign-in; and google-vertex, read in opencode's source and not watched,
// puts a Google token in the key's place where a project is set. They are the
// ones seen in 1.18.31, not every one there may be.
var signsInItself = map[string]bool{"gitlab": true, "google-vertex": true, "google-vertex-anthropic": true}

// shellKey is what the ledger calls a key from the person's shell whose
// variable's own name it would not take.
const shellKey = "from-the-shell"

// handedKey is the one key a cell's launch is handed.
type handedKey struct {
	// name is what the ledger calls it: its name in the store, or the
	// variable's, in lower case, for the shell's own value, so the two are
	// never added up as one.
	name string
	// env is the variable it is handed over in.
	env, value string
	// provider is the block it belongs to, base that block's base URL, and
	// pkg the package opencode calls it through.
	provider, base, pkg string
	// handed says a launch was started with it.
	handed bool
}

// carry is cellEnv with the key, for the one launch that is handed it.
func (k *handedKey) carry(env []string) []string {
	k.handed = true
	return cellEnv(env, k.env+"="+k.value)
}

// cellKey is the key a cell on rc is handed, nil for none. No error carries
// the value.
//
// The variable is the one the harness reads: the claude harness has one; for
// opencode it is the variable the person pointed the credential at, where they
// keep it in one, and otherwise the provider's name with _API_KEY, as opencode
// names most providers' own.
//
// A cell is started only with a key abcd hands it: where neither the store nor
// the shell holds one, or the provider has no block, the cell is refused, saying
// how to store one, since opencode may hold a sign-in of its own in the person's
// home, outside every wall abcd keeps, which abcd cannot tell from a
// subscription (iss-2612170927133953). The one exception is a server on this
// machine, whose block needs no key, so it is started with none. Nor is the shell's
// value taken for a block that names no key, but a vendor's own at its own
// address: nothing says any other is meant for that block. Where the block names
// a key, so that one was meant, the cell is refused with the way to store it.
func (c *Config) cellKey(rc RunnerConfig) (*handedKey, error) {
	claude := rc.Name == Claude
	provider, _, _ := strings.Cut(rc.Model, "/")
	p, ok := c.providerOf(provider)
	if !ok {
		if claude {
			p = oracle.Provider{Name: claudeVendor, BaseURL: claudeBase}
		} else {
			// Nothing here says which key, or which address, is meant: opencode
			// is not started to find a sign-in of its own.
			p = oracle.Provider{Name: provider}
			if provider == "" {
				p.Name = OpenCode
			}
		}
	}
	refuse := func(format string, args ...any) (*handedKey, error) {
		return nil, fmt.Errorf("runner: the cell's %s is not started on provider %s: %w", rc.Name, p.Name, fmt.Errorf(format, args...))
	}
	store := p.Key
	if store == "" {
		store = p.Name
	}
	storeOne := fmt.Sprintf("store the block's own with `%s`", credential.Walkthrough(store))
	if p.Key == "" {
		storeOne += " and name it as the block's key"
	}
	k := &handedKey{env: envName(p.Name) + "_API_KEY", provider: p.Name, base: p.BaseURL, pkg: compatiblePackage}
	if own := ownPackage[p.Name]; own != "" {
		k.pkg = own
	}
	if claude {
		k.env = claudeKeyVar
		if !atHost(p.BaseURL, claudeHost) {
			return refuse("in a cell the claude harness sends its key to %s alone, and this block's base_url is another address; "+
				"name in the route a block whose base_url is %s, its key stored with `%s`", claudeHost, claudeBase, credential.Walkthrough("<name>"))
		}
		if err := claudeOwnSignIn(); err != nil {
			return refuse("%w", err)
		}
	}
	if p.Key != "" {
		value, at, err := credential.ResolveIn(c.home, p.Key)
		if at != "" && !claude {
			k.env = at
		}
		switch {
		case err == nil:
			k.name, k.value = p.Key, value
		case !errors.Is(err, credential.ErrNotSet):
			return refuse("its key was not handed over: %w", err)
		}
	} else if !claude && c.api.IsLocal(p.Name) {
		return nil, nil
	}
	if k.value == "" {
		value := os.Getenv(k.env)
		if value == "" {
			if !claude && c.api.IsLocal(p.Name) {
				return nil, nil
			}
			return refuse("a %s cell is started only with a key abcd hands it, and there is none in the credential store or in %s; %s", rc.Name, k.env, storeOne)
		}
		host := vendorHosts[k.env]
		if host == "" {
			if p.Key == "" {
				if !claude && c.api.IsLocal(p.Name) {
					return nil, nil
				}
				return refuse("a %s cell is started only with a key abcd hands it, and the block names none, and your shell's %s is not a vendor's own; %s", rc.Name, k.env, storeOne)
			}
			return refuse("the store holds no key named %s, and your shell's %s is not taken in its place, since nothing says it is this block's; "+
				"store the key with `%s`, or keep it in that variable and store a pointer to it with `%s --home external --env %s`",
				p.Key, k.env, credential.Walkthrough(p.Key), credential.Walkthrough(p.Key), k.env)
		}
		if !atHost(p.BaseURL, host) {
			return refuse("the store holds no key for it, and your shell's %s is a key for %s, which is not handed to another address; %s", k.env, host, storeOne)
		}
		if err := credential.CheckValue(value); err != nil {
			return refuse("your shell's %s is not handed over: %w", k.env, err)
		}
		k.name, k.value = strings.ToLower(k.env), value
		if !keyNameOK(k.name) {
			k.name = shellKey
		}
	}
	if !keyNameOK(k.name) {
		return refuse("the name of its key reads as a key itself, which the launch ledger does not write; give the credential another name")
	}
	if len(k.value) < minKeyRedacted && !c.api.IsLocal(p.Name) {
		return refuse("its key is shorter than %d characters, too short to be taken out of what the cell leaves behind", minKeyRedacted)
	}
	if !claude {
		if signsInItself[p.Name] {
			return refuse("opencode has a provider of that name it signs in to itself, so where the key would go is not known; give the block another name")
		}
		if err := openCodeSignIn(p.Name); err != nil {
			return refuse("%w", err)
		}
		// opencode puts the value into its file's text as it stands, and reads
		// a brace in the address as a substitution.
		if strings.ContainsAny(k.value, `"\{}`) {
			return refuse("its key holds one of \" \\ { }, which opencode would read as part of its configuration")
		}
		if strings.ContainsAny(p.BaseURL, "{}") {
			return refuse("its base URL carries a brace, which opencode would read as a substitution")
		}
	}
	return k, nil
}

// envName is a provider's name as a variable's name spells it.
func envName(provider string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		}
		return '_'
	}, provider)
}

// atHost reports whether base is an https address of host on its usual port.
func atHost(base, host string) bool {
	u, err := url.Parse(base)
	return err == nil && u.Scheme == "https" && u.User == nil && strings.EqualFold(u.Hostname(), host) && (u.Port() == "" || u.Port() == "443")
}

// maxSettingsBytes bounds a harness's own file as it is read.
const maxSettingsBytes = 4 << 20

// settingsFile is the harness's own file at path, through a link the person
// made of it; fs.ErrNotExist where there is none.
func settingsFile(path string) ([]byte, error) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	return fsutil.ReadGuarded(path, maxSettingsBytes)
}

// claudeManagedDir is where an organisation's settings files for claude sit,
// which no flag leaves out: managed-settings.json and the parts beside it. And
// claudeManagedPrefs is where macOS keeps what a device-management profile gives
// an application, "" on a system that has none.
var claudeManagedDir, claudeManagedPrefs = func() (string, string) {
	if runtime.GOOS == "darwin" {
		return "/Library/Application Support/ClaudeCode", "/Library/Managed Preferences"
	}
	return "/etc/claude-code", ""
}()

// claudePrefsFile is the property list macOS keeps claude's managed preferences
// in, and plutilTool the system's reader of one, by absolute path.
const (
	claudePrefsFile = "com.anthropic.claudecode.plist"
	plutilTool      = "/usr/bin/plutil"
	plutilTimeout   = 10 * time.Second
)

// claudeSettings is one place claude reads settings from, and whether an
// organisation put them there.
type claudeSettings struct {
	path    string
	managed bool
}

// read is the settings as JSON, fs.ErrNotExist where there are none.
func (s claudeSettings) read() ([]byte, error) {
	raw, err := settingsFile(s.path)
	if err != nil || filepath.Ext(s.path) != ".plist" {
		return raw, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), plutilTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, plutilTool, "-convert", "json", "-o", "-", "-")
	cmd.Env, cmd.Stdin = []string{}, bytes.NewReader(raw)
	return cmd.Output()
}

// shown is the settings' path as a refusal names it: its home folder as ~, and
// the folder macOS keeps one person's managed preferences in, which is named for
// the account's login, as <you>.
func (s claudeSettings) shown() string {
	if claudeManagedPrefs != "" && filepath.Dir(filepath.Dir(s.path)) == claudeManagedPrefs {
		return filepath.Join(claudeManagedPrefs, "<you>", filepath.Base(s.path))
	}
	return fsutil.RedactHome(s.path)
}

// claudeSettingsRead is every place on this machine claude's own documentation
// says a cell's harness takes settings from (code.claude.com, read 2026-12-16):
// the person's file; the copy claude keeps of what an organisation's server last
// sent it; the organisation's file and its parts; and, on macOS, a device
// profile's, for everybody and for this person. What a server sends as the
// harness starts, when that is not the copy kept, cannot be read before it does.
func claudeSettingsRead() []claudeSettings {
	own := filepath.Join(os.Getenv("HOME"), ".claude")
	places := []claudeSettings{{filepath.Join(own, "settings.json"), false}, {filepath.Join(own, "remote-settings.json"), true},
		{filepath.Join(claudeManagedDir, "managed-settings.json"), true}}
	parts, _ := filepath.Glob(filepath.Join(claudeManagedDir, "managed-settings.d", "*.json"))
	for _, part := range parts {
		places = append(places, claudeSettings{part, true})
	}
	if claudeManagedPrefs != "" {
		places = append(places, claudeSettings{filepath.Join(claudeManagedPrefs, claudePrefsFile), true})
		if me, err := user.Current(); err == nil && me.Username != "" {
			places = append(places, claudeSettings{filepath.Join(claudeManagedPrefs, me.Username, claudePrefsFile), true})
		}
	}
	return places
}

// claudeOwnSignIns are the variables, beside its key and its address, that have
// the harness sign in some other way than with the key it is started with, and
// claudeClouds the ones that have it call and sign in to a cloud's service.
var (
	claudeOwnSignIns = []string{"ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_CUSTOM_HEADERS"}
	claudeClouds     = []string{"CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY", "CLAUDE_CODE_USE_MANTLE",
		"CLAUDE_CODE_USE_GATEWAY", "CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD"}
)

// claudeOwnSignIn refuses while the person's claude settings, or an
// organisation's, name a key, a token, a key helper or an address: the harness
// takes them over what it is started with, so the cell would run on a key the
// ledger does not name, or send its own elsewhere. It is started without the
// working tree's settings (userSettingsOnly).
func claudeOwnSignIn() error {
	for _, place := range claudeSettingsRead() {
		path := place.shown()
		raw, err := place.read()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var settings struct {
			Env       map[string]any `json:"env"`
			KeyHelper any            `json:"apiKeyHelper"`
			// Policy is a program whose output claude takes as an
			// organisation's settings in place of these.
			Policy any `json:"policyHelper"`
		}
		if err != nil || json.Unmarshal(raw, &settings) != nil {
			return fmt.Errorf("%s cannot be read, so whether it gives claude another key or address is not known", path)
		}
		if place.managed && settings.Policy != nil {
			return fmt.Errorf("%s sets policyHelper, a program that works out your organisation's settings as claude starts, "+
				"so whether they give claude another key or address is not known; run the cell on a machine without it", path)
		}
		if name := ownSignIn(settings.Env, settings.KeyHelper); name != "" {
			return fmt.Errorf("%s sets %s, which claude takes over the key a cell is handed and the address that key is for (%s); take it out for the run",
				path, name, claudeHost)
		}
	}
	return nil
}

// ownSignIn is the setting that has claude sign in, or call, otherwise than a
// cell is started to, by its name and never its value; "" for none.
func ownSignIn(env map[string]any, helper any) string {
	if helper != nil && helper != "" {
		return "apiKeyHelper"
	}
	// An empty key is one too: it takes the handed one's place.
	if _, ok := env[claudeKeyVar]; ok {
		return claudeKeyVar
	}
	if at, ok := env["ANTHROPIC_BASE_URL"]; ok && at != "" {
		if s, isText := at.(string); !isText || !atHost(s, claudeHost) {
			return "ANTHROPIC_BASE_URL"
		}
	}
	for _, name := range claudeOwnSignIns {
		if v, ok := env[name]; ok && v != "" {
			return name
		}
	}
	for _, name := range claudeClouds {
		if v, ok := env[name]; ok && !slices.Contains([]string{"", "0", "false"}, fmt.Sprint(v)) {
			return name
		}
	}
	return ""
}

// openCodeSignIn refuses while the person is signed in to provider in opencode
// itself: it uses that sign-in in place of the key a cell is handed, and for
// some providers at an address of their own. A key kept there is not used over
// the one the cell's file names. Of the file abcd reads each entry's type alone.
func openCodeSignIn(provider string) error {
	path := filepath.Join(os.Getenv("HOME"), ".local", "share", "opencode", "auth.json")
	raw, err := settingsFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	var entries map[string]struct {
		Type string `json:"type"`
	}
	if err != nil || json.Unmarshal(raw, &entries) != nil {
		return fmt.Errorf("%s cannot be read, so whether opencode would use a sign-in of its own in place of the key is not known", fsutil.RedactHome(path))
	}
	if e, ok := entries[provider]; ok && e.Type != "api" {
		return errors.New("you are signed in to it in opencode, which uses that sign-in in place of the key; sign out for the run with " +
			"`opencode auth logout`, or give the block another name")
	}
	return nil
}

// block is the sealed configuration's provider block for model under the key:
// the package that calls it, the block's own address, the key by its variable's
// name and never its value, empty where it has none, and the model's entry, with
// pin's routing where the machine pins it. Without
// the name a provider opencode does not know would be sent no key, and one
// whose key the person keeps in opencode itself would be sent that one.
func (k *handedKey) block(model string, pin *oracle.Pin) map[string]any {
	_, name, _ := strings.Cut(model, "/")
	type options struct {
		BaseURL string `json:"baseURL"`
		APIKey  string `json:"apiKey"`
	}
	type block struct {
		NPM     string                    `json:"npm"`
		Options options                   `json:"options"`
		Models  map[string]map[string]any `json:"models"`
	}
	entry := map[string]any{}
	if pin != nil {
		entry["options"] = map[string]any{"provider": pin.Routing()}
	}
	key := ""
	if k.env != "" {
		key = "{env:" + k.env + "}"
	}
	return map[string]any{k.provider: block{NPM: k.pkg, Options: options{BaseURL: k.base, APIKey: key}, Models: map[string]map[string]any{name: entry}}}
}

// keyAddress asks bin, under seal and without the key, what its settings for the
// key's provider come to, and refuses unless they are the block abcd wrote for
// the run's model, whole, with the key's own setting empty: the variable it
// names is not there yet. Its error is the run's, never the cell's failure, and
// of what opencode printed names a member alone. level is the run's thinking
// level, which the block carries too.
func (o *OpenCodeCLI) keyAddress(ctx context.Context, bin string, seal []string, dir, level string) error {
	if o.key == nil {
		return nil
	}
	res, err := o.launch.run(ctx, OpenCode, bin, []string{"debug", "config", "--pure"}, seal, dir, rulesTimeout)
	if ctx.Err() != nil && err != nil {
		return err
	}
	at, pkg, member := "", "", ""
	if err == nil {
		block := jsonAt(res.stdout, "provider", o.key.provider)
		_ = json.Unmarshal(jsonAt(block, "options", "baseURL"), &at)
		_ = json.Unmarshal(jsonAt(block, "npm"), &pkg)
		bare := *o.key
		bare.env = ""
		want, err := o.withThinking(bare.block(o.model, o.pin), level)
		if err != nil {
			return fmt.Errorf("runner: %w", err)
		}
		wrote, err := json.Marshal(want)
		if err != nil {
			return fmt.Errorf("runner: the block of provider %s is not written as JSON: %w", o.key.provider, err)
		}
		member = changedMember(jsonAt(wrote, o.key.provider), block)
	}
	switch {
	case at == o.key.base && pkg == o.key.pkg && member == "":
		return nil
	case at == "":
		return fmt.Errorf("runner: opencode did not say which address its settings give provider %s (`opencode debug config`), "+
			"so the key is not handed over and the cell is not started", o.key.provider)
	case at != o.key.base:
		return fmt.Errorf("runner: opencode would send provider %s's key to another address than its block's base_url, so the key is not handed over "+
			"and the cell is not started: a configuration opencode reads after abcd's names that address (~/.opencode/opencode.json or an organisation's); "+
			"take it out there, or name a block at that address in the route", o.key.provider)
	case pkg != o.key.pkg:
		return fmt.Errorf("runner: opencode would call provider %s through another package than the one abcd names, so which address the key would "+
			"go to is not known, and the cell is not started: a configuration opencode reads after abcd's names that package (npm, in "+
			"~/.opencode/opencode.json or an organisation's); take it out there", o.key.provider)
	}
	return fmt.Errorf("runner: opencode's settings for provider %s are not the ones abcd wrote: %s is not as abcd wrote it, so which address the key "+
		"would go to, and what would go with it, is not known, and the cell is not started: another configuration opencode reads sets it (your own "+
		"opencode.json, in ~/.config/opencode or ~/.opencode, or an organisation's); take it out there for the run, or give the block another name",
		o.key.provider, member)
}

// maxMember bounds a member's path as a refusal names it.
const maxMember = 120

// changedMember is the first member, by its path, that got holds otherwise than
// want does, more and fewer included; "" where the two are the same. It names a
// member as JSON spells it, in printable characters, and never a value.
func changedMember(want, got json.RawMessage) string {
	var w, g any
	if json.Unmarshal(want, &w) != nil || json.Unmarshal(got, &g) != nil {
		return "the block"
	}
	var differs func(w, g any, at []string) []string
	differs = func(w, g any, at []string) []string {
		wm, isMap := w.(map[string]any)
		gm, both := g.(map[string]any)
		if !isMap || !both {
			if reflect.DeepEqual(w, g) {
				return nil
			}
			return at
		}
		names := slices.Collect(maps.Keys(wm))
		for name := range gm {
			if _, ok := wm[name]; !ok {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		for _, name := range names {
			here := append(slices.Clone(at), name)
			wv, wrote := wm[name]
			gv, holds := gm[name]
			if !wrote || !holds {
				return here
			}
			if d := differs(wv, gv, here); d != nil {
				return d
			}
		}
		return nil
	}
	at := differs(w, g, []string{})
	switch {
	case at == nil:
		return ""
	case len(at) == 0:
		return "the block"
	}
	member := termsafe.SanitizeLine(strings.Join(at, "."))
	if len(member) > maxMember {
		member = strings.ToValidUTF8(member[:maxMember], "") + "..."
	}
	return member
}

// jsonAt is the value at path in raw, each member by its exact name, since
// encoding/json would take one that differs in case alone; nil for none.
func jsonAt(raw json.RawMessage, path ...string) json.RawMessage {
	for _, member := range path {
		var in map[string]json.RawMessage
		if json.Unmarshal(raw, &in) != nil {
			return nil
		}
		raw = in[member]
	}
	return raw
}

// CellReady asks what role's cell would be refused for as the run's error when
// it is dispatched from checkout, so a caller can ask it before it gives up
// anything to the launch: the fence, the variables that move the person's
// settings, the cell's thinking level (thinking, "" for none), the route's key and
// the address it would go to. A run that asks for a fence it cannot have is
// refused before a harness is asked anything. It starts no run; opencode is asked
// its address in a folder of its own. A harness that is not there is the dispatch's to say, and the
// dispatch asks all this again.
func (c *Config) CellReady(ctx context.Context, role, checkout, thinking string) error {
	rc, _, ok := c.runnerFor(c.RouteFor(role).Runner, role)
	if !ok {
		return nil
	}
	// A copy works in a clone with a git directory of its own, which no launch
	// abcd fences describes, so no copy is claimed for one.
	if c.Fenced() {
		return notFenced(c.files, rc.Name, errors.New("abcd does not yet start a model-matrix run's agent inside the fence, since its copy is a clone"))
	}
	if fl := c.word().refuse(rc.Name); fl != nil {
		return fl
	}
	adapter, key, err := c.cellAdapter(rc)
	if err != nil {
		return err
	}
	if t, ok := adapter.(interface{ thinks(level string) error }); ok {
		if err := t.thinks(thinking); err != nil {
			return fmt.Errorf("runner: %w", err)
		}
	}
	o, ok := adapter.(*OpenCodeCLI)
	if !ok || key == nil {
		return nil
	}
	cfg, err := o.sealedConfig(thinking)
	if err != nil {
		return err
	}
	sealed, err := o.seal(Request{Checkout: checkout}, cfg)
	if err != nil {
		return err
	}
	defer os.RemoveAll(sealed.dir)
	bin, err := o.launch.admit(OpenCode, "opencode", checkout)
	if err != nil {
		return nil
	}
	return o.keyAddress(ctx, bin, sealed.env(), sealed.dir, thinking)
}
