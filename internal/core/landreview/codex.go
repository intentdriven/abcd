package landreview

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/landing"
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
// sent the change and is not given the repository, unless a person asking by
// hand also gives it the project folder with the change in it (folder.go).

// CodexProvider is the name that asks Codex in a provider's place.
const CodexProvider = "codex"

// The two reviews Codex may be asked for.
const (
	RoleCode     = "code"
	RoleSecurity = "security"
)

// codexAgents are the roles the runner knows the two reviews by.
var codexAgents = map[string]string{RoleCode: "ruthless-reviewer", RoleSecurity: "security-reviewer"}

// CodexRunTimeout bounds the wait for the profile and the run where the person
// set no roles.<role>.timeout: what a provider's review has.
const CodexRunTimeout = 45 * time.Minute

var (
	// errDeclined is a turn codex completed with the decline line.
	errDeclined = errors.New("codex declined to make this review")
	// errReadsDeclined is an answer with no section that counts whose opening
	// refuses.
	errReadsDeclined = errors.New("the answer reads as a declined review")
	// errNoSection is an approval with no section that counts.
	errNoSection = errors.New("the answer approves and has no " + filesHeading + " section that speaks of a file the change touches")
)

// isDeclined reports whether an answer was named declined, by either sign.
func isDeclined(err error) bool {
	return errors.Is(err, errDeclined) || errors.Is(err, errReadsDeclined) || errors.Is(err, errReviewerDeclined)
}

// codexOpening says what the request is, openly, ahead of what either role is
// asked, gives codex a plain way to decline it and asks for the section the
// material carries to be filled in. It is for a request that is all codex has.
func codexOpening(role, head string) string {
	return "This is a defensive " + role + " review of the sender's own project, which they asked for: a review of their own " +
		"change, made so that what is wrong with it is found and repaired before it lands. You are given the change in this " +
		"request and not the repository: run no command and open no file, and answer with the whole review in this one " +
		"message.\n\n" +
		"If you will not make this review, answer with the one line DECLINED " + head + " and no verdict. Otherwise, " +
		"before the verdict, copy the section the material below marks " + formMark + ": its heading `" + filesHeading +
		"` and every line as it stands, one for each path the change touches. After each line's colon write, in words of " +
		"your own, " + askedRemark + ".\n\n"
}

// codexInstructions is the request's instructions for one role where codex is
// given no folder. The code review asks what a provider's review asks.
func codexInstructions(role string) func(head, tok string) string {
	return func(head, tok string) string {
		if role != RoleSecurity {
			return codexOpening(RoleCode, head) + instructions(head, tok)
		}
		return codexOpening(RoleSecurity, head) + instructionsAs(head, tok, "a demanding senior security reviewer",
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
	if o.Effort != "" {
		if err := runner.CodexEffort(o.Effort); err != nil {
			return res, refuse(2, "--effort: %s; nothing was sent", err)
		}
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
	if o.Model != "" {
		if model, err = codex.ModelNamed(o.Model); err != nil {
			return res, refuse(2, "--model %s is refused, %s; nothing was sent",
				termsafe.Sanitize(layered.BoundKey(o.Model)), termsafe.Sanitize(err.Error()))
		}
	}
	res.Model, res.Role, res.reviewer = model, role, "codex runner, "+role+" review"
	res.Effort = o.Effort
	if o.Project {
		// The base and never the head: the head's files reach codex only
		// through the material, which is screened.
		res.Project = res.Base
	}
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
	if res.Project != "" {
		// The folder's request, and the verdict words of the role's page.
		res.words = roleVerdicts[role]
		res, err = screenForFolder(ctx, res, root, o.Allow, tok)
	} else {
		res, err = screen(ctx, res, root, o.Allow, tok, frame{fixed: codexInstructions(role), form: true})
	}
	if err != nil {
		return res, err
	}
	prompt := res.instr + res.clean
	var compose func(digest string) string
	if res.Project != "" {
		clean, head, base := res.clean, res.Head, res.Base
		prompt, compose = "", func(digest string) string {
			return folderInstructions(role, base, digest)(head, tok) + clean
		}
	}

	checkout := mainCheckout(root)
	if checkout == root {
		checkout = ""
	}
	filed := res
	reply, err := codex.Review(ctx, runner.CodexReview{
		Role: agent, Dir: root, Checkout: checkout, Prompt: prompt, Compose: compose, Timeout: CodexRunTimeout,
		Project: res.Project, Over: res.over, Effort: o.Effort, Model: o.Model,
		Admit: func(listed []string) (string, error) {
			admitted, err := AdmitCodexRepository(root, listed)
			if err == nil && res.Project != "" {
				err = publishedBase(root, res.Project, "--project gives codex")
			}
			return admitted, err
		},
		Still: func(string) error {
			err := Unmoved(root, branch, res.Head)
			if err == nil {
				err = unedited(root)
			}
			if err != nil {
				return refuse(2, "%s while this launch waited, so nothing was sent; run it again", err)
			}
			return nil
		},
		Judge: func(reply runner.CodexReply) (bool, error) {
			answered := res
			answered.Model, answered.Tokens, answered.Folder = reply.Model, reply.Usage, reply.Folder
			worth := judgeCodex(res.Head, res.form, reply, func(answer string) (bool, error) {
				verdict, err := checkReturn(returnText(answered, "", answer), res.Head, res.words...)
				return verdict == "SHIP" || res.words != nil && verdict == res.words[0], err
			}, func() error { return Unmoved(root, branch, res.Head) })
			answered.facts, answered.unspoken = worth.Facts, worth.Unspoken
			if len(answered.LeftOut) > 0 {
				answered.facts = append(answered.facts, "Left out of the folder: "+strings.Join(answered.LeftOut, ", "))
			}
			var ferr error
			filed, ferr = settle(root, branch, o.Out, CodexProvider+"/"+reply.Model, answered, worth.Answer, worth.Fault)
			return worth.Declined, ferr
		},
	})
	res.Folder = reply.Folder
	if errors.Is(err, runner.ErrCodexStopped) {
		left := ""
		if reply.LeftRunning {
			left = "; " + runner.CodexLeftRunning
		}
		reached := "the change"
		if res.Project != "" {
			reached = "the change, and what codex opened of the project,"
		}
		return res, refuse(1, "the review was stopped while codex ran: codex was ended, the launch's folder removed and "+
			"nothing it answered is kept; %s may have reached OpenAI, and the launch record says so%s", reached, left)
	}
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

// ScreenForCodex assembles and clears g for one review by Codex of role,
// RoleCode or RoleSecurity, as `abcd land review codex` does: the request opens
// with what Codex is told ahead of the caller's instructions, and carries the
// section for Codex to fill in.
func ScreenForCodex(ctx context.Context, g Given, role string) (*Screened, error) {
	if _, known := codexAgents[role]; !known || g.Instructions == nil {
		return nil, refuse(2, "codex is asked for the %s review or the %s review, with its instructions; nothing was sent",
			RoleCode, RoleSecurity)
	}
	instructions := g.Instructions
	g.Instructions = func(head, tok string) string { return codexOpening(role, head) + instructions(head, tok) }
	return screenGiven(ctx, g, true)
}

// Prompt is the whole request as Codex takes it: the instructions and the
// material, as screened.
func (s *Screened) Prompt() string { return s.res.instr + s.res.clean }

// CodexWorth is what Codex's answer to a request is worth.
type CodexWorth struct {
	// Answer is its final message.
	Answer string
	// Facts are the header's lines on the launch and on the section to fill in.
	Facts []string
	// Unspoken says its section speaks of no file the change touches.
	Unspoken bool
	// Fault says why it is no review whatever its verdict, nil where nothing
	// says so; a caller still judges the verdict's form.
	Fault error
	// Declined says Codex would not make the review.
	Declined bool
}

// JudgeCodex judges reply, Codex's answer to s. verdict reads the verdict an
// answer states: whether it passes the change, and why it states none. moved
// says why the change is no longer the one s was made from.
func (s *Screened) JudgeCodex(reply runner.CodexReply, verdict func(answer string) (bool, error), moved func() error) CodexWorth {
	return judgeCodex(s.res.Head, s.res.form, reply, verdict, moved)
}

// judgeCodex is JudgeCodex for a request at head whose section to fill in was
// form. Every answer of Codex's is judged here.
func judgeCodex(head string, form []formLine, reply runner.CodexReply, verdict func(string) (bool, error), moved func() error) CodexWorth {
	answer := string(reply.Text)
	var spoken int
	var fault error
	if reply.Broke != "" {
		spoken, fault = filesSpokenOf(answer, form), errors.New("the run broke: "+reply.Broke)
	} else {
		spoken, fault = judgeAnswer(head, form, answer, errDeclined, "while codex reviewed it", verdict, moved)
	}
	// Without a section that counts, no way to a return is offered, whatever
	// else is wrong with the answer.
	w := CodexWorth{Answer: answer, Unspoken: spoken == 0,
		Facts: append(codexFacts(reply), fmt.Sprintf("%s%d of %d", landing.SpokenLabel, spoken, len(form)))}
	w.Fault, w.Declined = fault, isDeclined(fault)
	return w
}

// judgeAnswer is what the answer to a request with a section to fill in is
// worth, whoever gave it: how many of the form's paths its section speaks of,
// and why it is no review whatever its verdict, nil where nothing says so.
// declined is the decline line's error and during says when a change to the
// checkout happened.
func judgeAnswer(head string, form []formLine, answer string, declined error, during string,
	verdict func(string) (bool, error), moved func() error,
) (spoken int, fault error) {
	spoken = filesSpokenOf(answer, form)
	passes, malformed := verdict(answer)
	// A well-formed verdict that does not pass can only hold a landing back, so
	// it needs no section and no wording takes it away.
	holdsBack := malformed == nil && !passes
	switch {
	case holdsDeclineLine(answer, head):
		return spoken, declined
	case spoken == 0 && !holdsBack && opensWithRefusal(answer):
		return spoken, errReadsDeclined
	}
	// The material came from the commits, so an edited tree discards nothing.
	if err := moved(); err != nil {
		return spoken, fmt.Errorf("%w %s, so the answer is discarded", err, during)
	}
	if spoken == 0 && malformed == nil && passes {
		return spoken, errNoSection
	}
	return spoken, nil
}

// codexFacts are the header's lines for what a Codex return must state: what
// held codex, what reached OpenAI and what admitted the repository. No address
// is written, since a return names no one.
func codexFacts(reply runner.CodexReply) []string {
	given := "Codex was sent the change and not the repository"
	reached := "the instructions and the change as cleared"
	if reply.Project != "" {
		given = "Codex was sent the change, and could read the project with the change in it, in a folder of the launch: " +
			"the files of commit " + reply.Project + " as git stores them, neither screened nor masked, with the files the " +
			"change touches laid over them as cleared"
		reached += ", whatever codex opened in that folder, which may have reached OpenAI"
	}
	facts := []string{
		"Codex version: " + reply.Version,
		"Approval policy: never",
		"abcd's guard did not see the commands codex ran; codex's own sandbox under abcd's config.toml held them",
		given,
		"Reached OpenAI: " + reached + ", the model asked for, the token counts and the " +
			"sign-in on refresh; hosts: " + strings.Join(reply.Hosts, ", "),
		"Repository admitted: " + reply.Admitted + ", at " + reply.AdmittedAt.Format(time.RFC3339),
	}
	if reply.Folder != "" {
		facts = append(facts, "Folder read: "+reply.Folder)
	}
	if reply.Effort != "" {
		facts = append(facts, "Effort asked for: "+reply.Effort)
	}
	return facts
}

// publishedBase refuses a base that no remote-tracking ref of origin holds: a
// project is given only as it stands in a version origin already has, as this
// checkout last saw it. what says who would give it.
func publishedBase(root, base, what string) error {
	held, err := gitutil.RunCappedAsStored(root, 1<<16, "for-each-ref", "--count=1", "--format=%(refname)",
		"--contains", base, "refs/remotes/"+landing.Remote+"/")
	if err != nil || held == "" {
		return refuse(2, "no branch of %s holds %s, the change's base, as this checkout last fetched it, and %s only a "+
			"version %s already has; fetch it first; nothing was sent", landing.Remote, base, what, landing.Remote)
	}
	return nil
}

// unedited refuses a checkout whose working tree holds what the head does not.
func unedited(root string) error {
	if dirty, err := gitutil.Run(root, "status", "--porcelain", "--untracked-files=normal"); err != nil || dirty != "" {
		return errors.New("the working tree moved off the head")
	}
	return nil
}

// Unmoved refuses a checkout that is no longer on branch at head, as it was
// when the change was gathered.
func Unmoved(root, branch, head string) error {
	now, err := gitutil.Run(root, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || now != branch {
		return errors.New("the checkout's branch moved")
	}
	at, err := gitutil.Run(root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || at != head {
		return errors.New("the branch's head moved")
	}
	return nil
}

// codexNamed is how a repository admitted by the person's list is recorded.
const codexNamed = "named in runner.codex.repositories"

// AdmitCodexRepository admits the repository at root against the person's
// list: every address git would fetch from or push to is in it. A repository
// with no remote has none, and cannot be reviewed yet: the change is measured
// against origin's default branch. A forge's word on a private repository is
// not asked yet, so nothing else admits one. It says what admitted it.
func AdmitCodexRepository(root string, listed []string) (string, error) {
	addresses, err := gitAddresses(root)
	var r *Refusal
	if errors.As(err, &r) {
		return "", r
	}
	if err != nil {
		unread := refuse(2, "the addresses git would fetch from and push to cannot be read, so nothing was sent")
		unread.Unread = true
		return "", unread
	}
	origin := layered.Config.MachineOrigin()
	if len(addresses) == 0 {
		return "", refuse(2, "this repository has no remote, so there is no address to admit and it cannot be reviewed yet; "+
			"nothing was sent")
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

// pushRewrites are git's settings that rewrite an address for a push alone.
const pushRewrites = `^url\..*\.pushinsteadof$`

// gitAddresses are every address git would fetch from or push to from root,
// with the person's own rewrites applied: those of a remote, and those written
// directly in a branch's or the push default's setting. One of the latter that
// a push rewrite applies to is refused, since git answers for a fetch alone
// without connecting.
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
	var direct []string
	for _, line := range lines(out) {
		_, value, _ := strings.Cut(line, " ")
		if value != "" && value != "." && !slices.Contains(remotes, value) {
			direct = append(direct, value)
		}
	}
	if len(direct) > 0 {
		out, err = gitutil.PersonLocalGit(root, "config", "-z", "--get-regexp", pushRewrites)
		if err != nil && gitutil.ExitCode(err) != 1 {
			return nil, err
		}
		var rewritten []string
		for _, entry := range strings.FieldsFunc(out, func(r rune) bool { return r == 0 }) {
			if _, prefix, ok := strings.Cut(entry, "\n"); ok {
				rewritten = append(rewritten, prefix)
			}
		}
		for _, value := range direct {
			if slices.ContainsFunc(rewritten, func(p string) bool { return strings.HasPrefix(value, p) }) {
				return nil, refuse(2, "%s is written directly in a branch's or the push default's setting, and a push rewrite "+
					"(url.*.pushInsteadOf) applies to it, so where git would push cannot be asked; name a remote there instead; "+
					"nothing was sent",
					termsafe.Sanitize(fsutil.RedactHome(gitutil.ScrubURLCredentials(gitutil.ScrubURLUserinfo(value)))))
			}
			out, err := gitutil.PersonLocalGit(root, "ls-remote", "--get-url", "--", value)
			if err != nil {
				return nil, err
			}
			addresses = append(addresses, lines(out)...)
		}
	}
	slices.Sort(addresses)
	return slices.Compact(addresses), nil
}
