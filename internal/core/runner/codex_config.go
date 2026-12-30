package runner

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// codex_config.go reads runner.codex, the person's Codex reviewer
// (itd-2612090324132384): the profile Codex is signed in to, the model and the
// repositories admitted by name. The key being there turns the reviewer on.
// Like every runner key it is the machine's file alone that may hold it (Load).

// codexVendor is the provider whose models Codex runs on the person's ChatGPT
// sign-in, with no provider block.
const codexVendor = "openai"

// The keys runner.codex takes beyond model.
const (
	codexProfileKey      = "profile"
	codexRepositoriesKey = "repositories"
)

// The bounds on the repositories the person names.
const (
	maxCodexRepositories = 64
	maxCodexRepository   = 1024
)

// codexRoles are the roles a route may give Codex: the two reviewers of a
// change. It builds nothing and judges nothing else.
var codexRoles = []string{"ruthless-reviewer", "security-reviewer"}

// codexSettings is what runner.codex holds beyond its model.
type codexSettings struct {
	profile      string
	repositories []string
}

// codexTakes reports whether a route may hand role to the runner name.
func codexTakes(name, role string) bool { return name != Codex || slices.Contains(codexRoles, role) }

// codexRoleRefusal is what a route of another role to Codex is told.
func codexRoleRefusal() string {
	return "codex reviews a change and does nothing else: only the " + strings.Join(codexRoles, " and the ") + " may be routed to it"
}

// admitCodexModel is the admission runner.codex.model passes: a model of
// Codex's own vendor, with no provider block needed, oracle.denylist still
// refusing it. Where the machine does configure that vendor, its block's list
// decides, as it does for every harness.
func admitCodexModel(c *Config, vendor, route string) error {
	provider, model, ok := strings.Cut(route, "/")
	if !ok || model == "" || provider != vendor {
		return fmt.Errorf("which is not %s/<model>: codex runs that vendor's models on your ChatGPT sign-in", vendor)
	}
	if !modelRe.MatchString(route) {
		return errNotPlainRoute
	}
	if c.providerConfigured(provider) {
		return c.admitModel(route)
	}
	return c.refuses(provider, model)
}

// readCodex takes runner.codex's profile and repositories into rc. An unset key
// is no fault here: the launch refuses, naming it (CodexCLI).
func readCodex(c *Config, s *layered.Stack, rc *RunnerConfig) error {
	set := codexSettings{}
	read := func(key string, into any) (string, bool, error) {
		full := runnerKey + "." + Codex + "." + key
		found, err := s.Lookup(full)
		if err != nil || len(found) == 0 {
			return "", false, err
		}
		where := fmt.Sprintf("%s (%s layer): %s", found[0].Origin, found[0].Layer, full)
		switch v := into.(type) {
		case *string:
			*v, err = layered.Decode[string](found[0].Raw)
		case *[]string:
			*v, err = layered.Decode[[]string](found[0].Raw)
		}
		if err != nil {
			return where, false, fmt.Errorf("runner: %s: %w", where, err)
		}
		return where, true, nil
	}
	where, ok, err := read(codexProfileKey, &set.profile)
	if err != nil {
		return err
	}
	if ok && !PlainProfileName(set.profile) {
		return fmt.Errorf("runner: %s is not a plain folder name: a letter or digit, then letters, digits, '.', '_' and '-' "+
			"(the value given is not repeated here)", where)
	}
	where, _, err = read(codexRepositoriesKey, &set.repositories)
	if err != nil {
		return err
	}
	if len(set.repositories) > maxCodexRepositories {
		return fmt.Errorf("runner: %s names %d repositories; at most %d", where, len(set.repositories), maxCodexRepositories)
	}
	for i, r := range set.repositories {
		if r == "" || len(r) > maxCodexRepository || strings.ContainsFunc(r, func(c rune) bool { return unicode.IsSpace(c) || unicode.IsControl(c) }) {
			return errors.New("runner: " + where + fmt.Sprintf(" entry %d is not an address: it is empty, longer than %d bytes, or holds a blank or a control character",
				i+1, maxCodexRepository))
		}
	}
	rc.codex = &set
	return nil
}
