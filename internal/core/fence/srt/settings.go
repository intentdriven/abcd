package srt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// These are the whole of what abcd writes: a closed shape, read back before
// every launch and refused on any difference.
type settings struct {
	Network    network    `json:"network"`
	Filesystem filesystem `json:"filesystem"`
}

type network struct {
	AllowedDomains   []string `json:"allowedDomains"`
	DeniedDomains    []string `json:"deniedDomains"`
	StrictAllowlist  bool     `json:"strictAllowlist"`
	AllowUnixSockets []string `json:"allowUnixSockets"`
}

type filesystem struct {
	DenyRead   []entry `json:"denyRead"`
	AllowRead  []entry `json:"allowRead"`
	AllowWrite []entry `json:"allowWrite"`
	DenyWrite  []entry `json:"denyWrite"`
}

// entry is one path, marked as a name and never a pattern.
type entry struct {
	Path    string `json:"path"`
	Literal bool   `json:"literal"`
}

// alwaysRefused are refused to every launch for writing. A denial wins over
// every grant.
var alwaysRefused = []string{"/tmp/claude", "/private/tmp/claude", "/dev/tty"}

func entries(lists ...[]string) []entry {
	all := slices.Concat(lists...)
	slices.Sort(all)
	out := []entry{}
	for _, p := range slices.Compact(all) {
		out = append(out, entry{Path: p, Literal: true})
	}
	return out
}

// settingsFor is p as the runtime's settings. Every read is refused but what is
// named, and the runtime gives no read to what it may write, so the writes are
// named for reading too.
func settingsFor(p fence.Policy) settings {
	return settings{
		Network: network{
			AllowedDomains:  append([]string{}, p.Hosts...),
			DeniedDomains:   []string{},
			StrictAllowlist: true,
			// A test opens sockets of this kind in its temporary folder.
			AllowUnixSockets: []string{p.Temp},
		},
		Filesystem: filesystem{
			DenyRead:   entries([]string{"/"}, p.ReadDeny),
			AllowRead:  entries(p.Read, p.Write),
			AllowWrite: entries(p.Write),
			DenyWrite:  entries(p.WriteDeny, alwaysRefused),
		},
	}
}

// rules is what abcd's script adds to the fence. Its shape is closed as the
// settings' is.
type rules struct {
	// Profile are the lines that come after every rule of the runtime's and
	// after the port rules: of two rules the later wins.
	Profile []string `json:"profile"`
	// RunsTests has the script open this computer's ports, but for the ones
	// held and ClosedPorts, which it reads with Listeners.
	RunsTests   bool     `json:"runs_tests"`
	ClosedPorts []int    `json:"closed_ports"`
	Listeners   []string `json:"listeners"`
	// Env is set in the command's environment where it has none of the name.
	Env []string `json:"env"`
	// ProxyPorts is the range, first and last, abcd has the runtime's proxy
	// take its port in. A launch that runs tests is refused every port of it but
	// its own proxy's, so also the proxy of a launch started later.
	ProxyPorts [2]int `json:"proxy_ports"`
	// Report, where set, is a new file the script writes the runtime's own write
	// paths into.
	Report string `json:"report"`
	// TrialPort, where set, is the port of the listener abcd's check holds. It
	// stays shut like any other, and counts for nothing in asking whether the
	// listing of ports shows anyone else's.
	TrialPort int `json:"trial_port,omitempty"`
	// Up, where set, is a new file the script makes once the fence is up and
	// the command has been started behind it.
	Up string `json:"up,omitempty"`
}

func rulesFor(p fence.Policy, listeners []string, report string) rules {
	return rules{
		Profile:     profileFor(p),
		RunsTests:   p.RunsTests,
		ClosedPorts: append([]int{}, p.ListenDeny...),
		Listeners:   listeners,
		// Node reaches a listed host through the proxy only when told to.
		Env:        []string{"NODE_USE_ENV_PROXY=1"},
		ProxyPorts: proxyPorts,
		Report:     report,
	}
}

// proxyPorts is the range a launch's proxy takes its port in. It lies below the
// ports the system gives a server that asks for any, so a test's server does not
// come to lie in it.
var proxyPorts = [2]int{28100, 28163}

// filters is one filter of kind for each path, quoted as the profile reads it.
func filters(kind string, paths []string) string {
	var b strings.Builder
	for _, p := range paths {
		var q bytes.Buffer
		enc := json.NewEncoder(&q)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(p) // a string always encodes
		b.WriteString(" (" + kind + " " + strings.TrimSuffix(q.String(), "\n") + ")")
	}
	return b.String()
}

// profileFor are abcd's own lines of the fence p asks for.
func profileFor(p fence.Policy) []string {
	lines := []string{
		// Refused: opening through Launch Services, sending an Apple Event,
		// creating a job, and looking up the services of Launch Services.
		`(deny lsopen)`,
		`(deny appleevent-send)`,
		`(deny job-creation)`,
		`(deny mach-lookup (global-name "com.apple.coreservices.launchservicesd") (global-name-prefix "com.apple.lsd."))`,
		// The keychain's files are refused; so are the services that answer
		// for it.
		`(deny mach-lookup (global-name "com.apple.SecurityServer") (global-name "com.apple.securityd.xpc"))`,
		// The launch is refused executing a file it may not read.
		`(deny process-exec*)`,
		`(allow process-exec*` + filters("subpath", slices.Concat(p.Read, p.Write)) + `)`,
		// Nothing is typed into a terminal on the launch's behalf.
		`(deny file-ioctl (ioctl-command TIOCSTI))`,
	}
	if len(p.ReadDeny) > 0 {
		lines = append(lines, `(deny process-exec*`+filters("subpath", p.ReadDeny)+`)`)
	}
	if p.OwnProcessesOnly {
		lines = append(lines,
			`(deny process-info*)`,
			`(allow process-info-listpids)`,
			`(allow process-info* (target same-sandbox))`)
	}
	return lines
}

// writeChecked writes v into a new file at path and reads it back, and refuses
// a file that is not byte for byte what was written.
func (a *Adapter) writeChecked(path string, v any) error {
	want, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	if err := writeNew(path, want); err != nil {
		return err
	}
	if a.written != nil {
		a.written(path)
	}
	got, err := fsutil.ReadGuarded(path, int64(len(want))+1<<16)
	if err != nil {
		return fmt.Errorf("fence: %s could not be read back: %w", path, err)
	}
	return same(path, got, want, v)
}

// same refuses got, naming a key that is none of v's shape.
func same(path string, got, want []byte, v any) error {
	if bytes.Equal(got, want) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(got))
	dec.DisallowUnknownFields()
	var into any = &settings{}
	if _, ok := v.(rules); ok {
		into = &rules{}
	}
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("fence: %s is not the file abcd writes: %w", path, err)
	}
	return fmt.Errorf("fence: %s differs from the policy it was written from", path)
}

func writeNew(path string, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.Write(data)
	return err
}
