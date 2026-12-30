package landreview

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex.go is `abcd land review codex` (itd-2612090324132384, step 1b): the
// same assembly and screening a provider's review passes, with the call
// replaced by one launch of the person's Codex, and the same return. Codex is
// sent the change and is not given the repository.

// CodexProvider is the name that asks Codex in a provider's place.
const CodexProvider = "codex"

// The two reviews Codex may be asked for.
const (
	RoleCode     = "code"
	RoleSecurity = "security"
)

// codexAgents are the roles the runner knows the two reviews by.
var codexAgents = map[string]string{RoleCode: "ruthless-reviewer", RoleSecurity: "security-reviewer"}

// codexRunTimeout bounds the wait for the profile and the run where the person
// set no roles.<role>.timeout: what a provider's review has.
const codexRunTimeout = 45 * time.Minute

// errDeclined is a turn codex completed without making the review.
var errDeclined = errors.New("codex declined to make this review")

// codexOpening says what the request is, openly, ahead of what either role is
// asked.
const codexOpening = "This is a review of the sender's own project, which they asked for: a defensive review of their own " +
	"change, made so that what is wrong with it is found and repaired before it lands. You are given the change in this " +
	"request and not the repository: run no command and read no file, and answer with the whole review in this one " +
	"message.\n\n"

// codexInstructions is the request's instructions for one role. The code review
// asks what a provider's review asks.
func codexInstructions(role string) func(head, tok string) string {
	return func(head, tok string) string {
		if role != RoleSecurity {
			return codexOpening + instructions(head, tok)
		}
		return codexOpening + instructionsAs(head, tok, "a demanding senior security reviewer",
			"Judge whether the change weakens what protects the project and the people who run it: trust boundaries, "+
				"secrets, input parsing, subprocesses and file access, and whether a test would show a protection failing.\n\n"+
				"Give each finding a severity (critical, major, minor or nitpick), the file:line it is at, the input or state "+
				"that reaches it, what then happens and how to repair it. A finding with no such state is not a finding. Do "+
				"not report what is correct.\n\n")
	}
}

// runCodex is Run for Codex, from the point where the branch is known to have a
// change to review.
func runCodex(ctx context.Context, o Options, root, branch string, res Result) (Result, error) {
	res.Provider = CodexProvider
	role := cmp.Or(o.Role, RoleCode)
	agent, known := codexAgents[role]
	if !known {
		return res, refuse(2, "codex is asked for the %s review or the %s review; %s is neither; nothing was sent",
			RoleCode, RoleSecurity, termsafe.Sanitize(layered.BoundKey(role)))
	}
	if o.Model != "" {
		return res, refuse(2, "codex runs the model runner.codex.model names in %s, so --model is not taken; nothing was sent",
			layered.Config.MachineOrigin())
	}
	roots, _ := layered.RootsFor(o.Cwd)
	if roots.Repo == "" {
		roots.Repo = root
	}
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	if _, named := api.Provider(CodexProvider); named {
		return res, refuse(2, "a provider block is named codex, so `abcd land review codex` is ambiguous between it and "+
			"the Codex reviewer; rename the block; nothing was sent")
	}
	cfg, err := runner.Load(roots)
	if err != nil {
		return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	reviewer := o.Codex
	if reviewer == nil {
		reviewer = runner.NewCodexReviewer
	}
	codex := reviewer(cfg)
	_, model, err := codex.Settings()
	if err != nil {
		return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(err.Error()))
	}
	res.Model, res.Role, res.reviewer = model, role, "codex runner, "+role+" review"
	if o.Out != "" {
		if _, err := os.Lstat(o.Out); err == nil {
			return res, refuse(2, "%s already exists; a return is never replaced, so name another path; nothing was sent",
				termsafe.Sanitize(fsutil.RedactHome(o.Out)))
		}
	}
	if err := provable(root, branch, res, o.Out); err != nil {
		return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	tok, err := newMarkerToken()
	if err != nil {
		return res, refuse(2, "no random token could be made for the section markers (%s); nothing was sent",
			termsafe.Sanitize(err.Error()))
	}
	res, err = screen(ctx, res, root, o.Allow, tok, frame{fixed: codexInstructions(role)})
	if err != nil {
		return res, err
	}

	checkout := mainCheckout(root)
	if checkout == root {
		checkout = ""
	}
	filed := res
	reply, err := codex.Review(ctx, runner.CodexReview{
		Role: agent, Dir: root, Checkout: checkout, Prompt: res.instr + res.clean, Timeout: codexRunTimeout,
		Admit: func(listed []string) (string, error) { return codexRepository(root, listed) },
		Still: func() error {
			if err := unmoved(root, branch, res.Head); err != nil {
				return refuse(2, "%s while this launch waited, so nothing was sent; run it again", err)
			}
			return nil
		},
		Judge: func(reply runner.CodexReply) (bool, error) {
			answered := res
			answered.Model, answered.Tokens, answered.facts = reply.Model, reply.Usage, codexFacts(reply)
			var unfinished error
			switch {
			case reply.Broke != "":
				unfinished = errors.New("the run broke: " + reply.Broke)
			case declinedReview(string(reply.Text)):
				unfinished = errDeclined
			default:
				if err := unmoved(root, branch, res.Head); err != nil {
					unfinished = fmt.Errorf("%w while codex reviewed it, so the answer is discarded", err)
				}
			}
			var ferr error
			filed, ferr = settle(root, branch, o.Out, CodexProvider+"/"+reply.Model, answered, string(reply.Text), unfinished)
			return errors.Is(unfinished, errDeclined), ferr
		},
	})
	if reply.Sent {
		return filed, err
	}
	var r *Refusal
	if errors.As(err, &r) {
		return res, r
	}
	why := err.Error()
	var failed *runner.Failure
	if errors.As(err, &failed) {
		why = failed.Detail
	}
	return res, refuse(2, "%s; nothing was sent", termsafe.Sanitize(fsutil.RedactHome(why)))
}

// codexFacts are the header's lines for what a Codex return must state: what
// held codex, what reached OpenAI and what admitted the repository. No address
// is written, since a return names no one.
func codexFacts(reply runner.CodexReply) []string {
	return []string{
		"Codex version: " + reply.Version,
		"Approval policy: never",
		"abcd's guard did not see the commands codex ran; codex's own sandbox under abcd's config.toml held them",
		"Codex was sent the change and not the repository",
		"Reached OpenAI: the instructions and the change as cleared, the model asked for, the token counts and the " +
			"sign-in on refresh; hosts: " + strings.Join(reply.Hosts, ", "),
		"Repository admitted: " + reply.Admitted + ", at " + reply.AdmittedAt.Format(time.RFC3339),
	}
}

// unmoved refuses a checkout that is no longer on branch at head with a clean
// tree, as it was when the change was gathered.
func unmoved(root, branch, head string) error {
	now, err := gitutil.Run(root, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || now != branch {
		return errors.New("the checkout's branch moved")
	}
	at, err := gitutil.Run(root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || at != head {
		return errors.New("the branch's head moved")
	}
	if dirty, err := gitutil.Run(root, "status", "--porcelain", "--untracked-files=normal"); err != nil || dirty != "" {
		return errors.New("the working tree moved off the head")
	}
	return nil
}

// codexNamed is how a repository admitted by the person's list is recorded.
const codexNamed = "named in runner.codex.repositories"

// codexRepository admits the repository at root against the person's list:
// every address git would fetch from or push to is in it, or, where there is no
// remote, the main checkout's path is. A forge's word on a private repository
// is not asked yet, so nothing else admits one.
func codexRepository(root string, listed []string) (string, error) {
	addresses, err := gitAddresses(root)
	if err != nil {
		return "", refuse(2, "the addresses git would fetch from and push to cannot be read, so nothing was sent")
	}
	origin := layered.Config.MachineOrigin()
	if len(addresses) == 0 {
		main := fsutil.RealExistingPath(mainCheckout(root))
		if slices.ContainsFunc(listed, func(a string) bool {
			return filepath.IsAbs(a) && fsutil.RealExistingPath(a) == main
		}) {
			return codexNamed, nil
		}
		return "", refuse(2, "this repository has no remote, and its path is not in runner.codex.repositories in %s, "+
			"so codex is not asked to review it; nothing was sent", origin)
	}
	named := make([]string, len(listed))
	for i, a := range listed {
		named[i] = gitutil.ScrubURLUserinfo(a)
	}
	for _, address := range addresses {
		if !slices.Contains(named, gitutil.ScrubURLUserinfo(address)) {
			return "", refuse(2, "%s is not in runner.codex.repositories in %s, and git would fetch from or push to it, "+
				"so codex is not asked to review this repository; nothing was sent",
				termsafe.Sanitize(fsutil.RedactHome(gitutil.ScrubURLCredentials(gitutil.ScrubURLUserinfo(address)))), origin)
		}
	}
	return codexNamed, nil
}

// pushSettings are the git settings that may name a remote, or an address, a
// fetch or a push goes to.
const pushSettings = `^(remote\.pushdefault|branch\..*\.(remote|pushremote))$`

// gitAddresses are every address git would fetch from or push to from root,
// with the person's own rewrites applied to those of a remote.
func gitAddresses(root string) ([]string, error) {
	lines := func(out string) []string {
		return strings.FieldsFunc(out, func(r rune) bool { return r == '\n' || r == '\r' })
	}
	out, err := gitutil.PersonLocalGit(root, "remote")
	if err != nil {
		return nil, err
	}
	remotes := lines(out)
	var addresses []string
	for _, name := range remotes {
		for _, args := range [][]string{{"remote", "get-url", "--all", name}, {"remote", "get-url", "--all", "--push", name}} {
			out, err := gitutil.PersonLocalGit(root, args...)
			if err != nil {
				return nil, err
			}
			addresses = append(addresses, lines(out)...)
		}
	}
	out, err = gitutil.PersonLocalGit(root, "config", "--get-regexp", pushSettings)
	// git ends with 1 where no setting matches.
	if err != nil && gitutil.ExitCode(err) != 1 {
		return nil, err
	}
	for _, line := range lines(out) {
		_, value, _ := strings.Cut(line, " ")
		if value != "" && value != "." && !slices.Contains(remotes, value) {
			addresses = append(addresses, value)
		}
	}
	slices.Sort(addresses)
	return slices.Compact(addresses), nil
}

// declines is an opening that says in the first person that the review will
// not be made.
var declines = regexp.MustCompile(`(?i)\bI(?:['’]m| am)?\s*(?:` +
	`(?:can(?:not|['’]t| not)|will not|won['’]t|(?:un|not )able to|not going to|not willing to)\s+` +
	`(?:(?:help|assist|comply|engage|proceed|fulfil+|review|audit|assess|analy[sz]e)\b|` +
	`(?:do|make|perform|conduct|provide|produce|carry out|complete|take on)\b[^.\n]{0,40}?\b(?:review|audit|assessment|analysis|request|this|that|it)\b)|` +
	`(?:(?:must|have to|need to|will|going to)\s+)?(?:decline|refuse)\b)`)

// namesAPlace is a file and a line in it.
var namesAPlace = regexp.MustCompile(`(?i)(?:[\w./-]*\.[a-z0-9]{1,8}|[\w.-]*/[\w.-]+):\d+|\.[a-z0-9]{1,8}\x60?,? (?:at )?line \d+`)

// declinedReview reports whether a completed message will not make the review
// (dcn-2612300146216903): its opening paragraph says so, or it gives neither
// SHIP nor FIX FIRST and names no file and line.
func declinedReview(answer string) bool {
	var opening []string
	for _, line := range strings.Split(strings.TrimSpace(answer), "\n") {
		line = strings.TrimSpace(line)
		if line == "" && len(opening) > 0 {
			break
		}
		if line != "" && !strings.HasPrefix(line, "#") {
			opening = append(opening, line)
		}
	}
	if declines.MatchString(strings.Join(opening, " ")) {
		return true
	}
	return !strings.Contains(answer, "SHIP") && !strings.Contains(answer, "FIX FIRST") && !namesAPlace.MatchString(answer)
}
