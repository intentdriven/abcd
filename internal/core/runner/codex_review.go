package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex_review.go is one review asked of Codex by hand
// (itd-2612090324132384, step 1b): the launch every check passed, the request on
// its input, its answer read from abcd's own file, and the ledger entry that
// stands from before Codex starts. What is sent, and what the answer is worth,
// are the caller's: internal/core/landreview for one asked by hand and for what
// a build's answer is worth, internal/core/implement/loop for a lane's review.
// The dispatch every runner takes (Run) starts none.

// What a Codex review's ledger entry states of every launch.
const (
	codexApprovalPolicy = "never"
	codexSent           = "the instructions and the change as cleared, not the repository; " +
		"the model asked for and the token counts; the sign-in on refresh"
)

// codexSentFor is what the ledger says reached OpenAI on a launch that could
// read the project at commit, codexSent on one that could not. laid says files
// of the change were laid over that commit's.
func codexSentFor(commit string, laid bool) string {
	if commit == "" {
		return codexSent
	}
	over := ""
	if laid {
		over = " save the files the change touches, laid over it as cleared"
	}
	return "the instructions and the change as cleared; codex could read the project at commit " + commit +
		", and what it opened of it may have been sent, unscreened" + over + "; " +
		"the model asked for and the token counts; the sign-in on refresh"
}

// CodexLeftRunning is what the ledger's reason and the caller's message say of
// a launch whose process group was ended while a process outside it still held
// the output.
const CodexLeftRunning = "a process codex started had left its group and may still be running"

// CodexLaunch is what the ledger entry of a Codex review says of it
// (itd-2612090324132384): what held Codex, what reached OpenAI and what
// admitted the repository.
type CodexLaunch struct {
	Version        string `json:"version"`
	ApprovalPolicy string `json:"approval_policy"`
	// GuardSawCommands is false: abcd's guard does not see the commands Codex
	// runs, and Codex's own sandbox under abcd's config.toml holds them.
	GuardSawCommands bool `json:"guard_saw_commands"`
	// Sent is what reached OpenAI, and Hosts every host the version's probe
	// log lists.
	Sent  string   `json:"sent"`
	Hosts []string `json:"hosts"`
	// Admitted is which of the person's settings or a forge admitted the
	// repository, and AdmittedAt when.
	Admitted   string    `json:"admitted"`
	AdmittedAt time.Time `json:"admitted_at"`
	Declined   bool      `json:"declined,omitempty"`
	// Effort is the reasoning effort the launch asked for, "" where it named
	// none and the profile's config.toml set it.
	Effort string `json:"effort,omitempty"`
	// Project is the commit whose files Codex could read, "" where it was sent
	// the change alone.
	Project string `json:"project,omitempty"`
}

// CodexReview is one review asked of Codex.
type CodexReview struct {
	// Role is one of codexRoles.
	Role string
	// Dir is the checkout whose change is reviewed, Checkout its main checkout
	// where Dir is a worktree of it, else "".
	Dir, Checkout string
	// Prompt is the whole request: the instructions and the material, cleared.
	Prompt string
	// Project is the commit of Dir whose files Codex can also read, by its full
	// object name, laid in CodexProjectFolder below the working folder; ""
	// gives Codex the request alone. The caller says which commit may be given.
	Project string
	// Over is laid on those files: what the folder holds in place of the
	// commit's own, as the caller cleared it.
	Over ProjectOverlay
	// Compose, where set, gives the request once the folder is laid, in place
	// of Prompt: digest is the folder's.
	Compose func(digest string) string
	// Effort is the reasoning effort asked for, one of CodexEfforts; "" leaves
	// the profile's config.toml to set it.
	Effort string
	// Model is the model asked for in place of runner.codex.model, as
	// ModelNamed reads it; "" is the person's own setting.
	Model string
	// Timeout bounds the wait for the profile's slot, and then how long the
	// launch holds it, its checks included, where the person set no
	// roles.<role>.timeout.
	Timeout time.Duration
	// Admit admits the repository against the person's list as it was read
	// under the profile's slot, and says what admitted it.
	Admit func(repositories []string) (string, error)
	// Still refuses a launch where what Prompt was prepared under no longer
	// stands, the change it was made from among it. It is asked under the
	// profile's slot, ahead of the one start, with the model that start names.
	Still func(model string) error
	// Published, where it is set and the project is given, refuses a commit the
	// caller may not give. It is asked after Admit and before a file is laid,
	// under a context that ends at the launch's deadline or on a stop.
	Published func(context.Context) error
	// Judge says what the answer is worth: nil for a review, and declined for
	// one Codex would not make. It runs once, before the entry is completed.
	Judge func(CodexReply) (declined bool, err error)
}

// CodexReply is what a launch came to.
type CodexReply struct {
	// Sent says codex was started on the request, so it may have left this
	// computer. Where it is false nothing was.
	Sent bool
	// LeftRunning says a process codex started held its output past the end of
	// its group, so it may still be running (CodexLeftRunning).
	LeftRunning bool
	// Text is what codex wrote as its final message, "" where it wrote none.
	Text []byte
	// Broke says why the run is no run that answered, "" for one that is: no
	// completed turn, a failed turn or an empty message.
	Broke string
	// Waits is abcd's own sentence on a run that only time or the person's own
	// sign-in mends, a used-up allowance or a failed sign-in, where no other
	// reviewer is due; "" for any other run.
	Waits string
	// ResetsAt is when codex says a used-up allowance is there again, zero
	// where it names no time.
	ResetsAt time.Time
	// Said is codex's own message on a failed run, cleaned and bounded, ""
	// where it printed none.
	Said string
	// Model is the model asked for; codex reports none.
	Model string
	// Effort is the effort asked for, and Project the commit whose files were
	// within reach; each "" where the launch named none.
	Effort  string
	Project string
	// Folder is the digest of the project folder as it was laid.
	Folder  string
	Version string
	Hosts   []string
	Usage   *oracle.Usage
	// Admitted is what Admit said, and AdmittedAt when.
	Admitted   string
	AdmittedAt time.Time
}

// NewCodexReviewer is the Codex reviewer on this computer.
func NewCodexReviewer(c *Config) *CodexCLI { return newCodexCLI(c) }

// Settings are runner.codex's profile and model as they were read, or why
// nothing can start, naming the unset key and the person's file.
func (x *CodexCLI) Settings() (profile, model string, err error) { return x.settings(x.config) }

// Repositories are runner.codex.repositories as they were read, the addresses
// the person admits; none where the key is not set.
func (x *CodexCLI) Repositories() []string {
	if set := x.config.runners[Codex].codex; set != nil {
		return slices.Clone(set.repositories)
	}
	return nil
}

// Review asks Codex for one review: every check of a launch, the admission of
// the repository, then one start and no other, whatever it answers. An error
// with Reply.Sent false is a refusal made before anything was sent, and one of
// Admit's or Still's is returned as it was given. With Reply.Sent true, the
// error is Judge's.
func (x *CodexCLI) Review(ctx context.Context, rv CodexReview) (CodexReply, error) {
	var reply CodexReply
	if fl := x.config.word().refuse(Codex); fl != nil {
		return reply, fl
	}
	if !codexTakes(Codex, rv.Role) {
		return reply, fail(Codex, ReasonAbsent, "%s", codexRoleRefusal())
	}
	if rv.Effort != "" {
		if err := CodexEffort(rv.Effort); err != nil {
			return reply, fail(Codex, ReasonAbsent, "%s", err.Error())
		}
	}
	if rv.Project != "" && !gitutil.IsFullSHA(rv.Project) {
		return reply, fail(Codex, ReasonAbsent, "the project is given as one commit, by its full name")
	}
	timeout := rv.Timeout
	if d, set := x.config.timeouts[rv.Role]; set {
		timeout = d
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	req := Request{Role: rv.Role, Dir: rv.Dir, Checkout: rv.Checkout, Timeout: timeout}
	var outcome error
	var folder string
	err := x.ready(ctx, req, func(r codexReady) error {
		if rv.Model != "" {
			// On the reading of the settings that governs this launch.
			model, err := codexModelNamed(r.config, rv.Model)
			if err != nil {
				return fmt.Errorf("the model named is refused, %w", err)
			}
			r.model = model
		}
		admitted, err := rv.Admit(r.repositories)
		if err != nil {
			outcome = err
			return nil
		}
		// After the admission, and into the working folder the checks found
		// empty; the folder goes with the launch's own. Laying it is held to
		// the deadline the slot's record states, as codex is.
		if rv.Project != "" {
			lay, done := context.WithDeadline(ctx, r.deadline)
			defer done()
			if rv.Published != nil {
				if err := rv.Published(lay); err != nil {
					outcome = err
					return nil
				}
			}
			digest, err := x.layCodexProject(lay, rv.Dir, rv.Project, rv.Over, filepath.Join(r.dirs.work, CodexProjectFolder))
			if err != nil {
				return err
			}
			folder = digest
		}
		if rv.Compose != nil {
			rv.Prompt = rv.Compose(folder)
		}
		if err := rv.Still(r.model); err != nil {
			outcome = err
			return nil
		}
		// A stop that landed since the last file was written starts no codex.
		if rv.Project != "" && ctx.Err() != nil {
			return errCodexProjectStopped
		}
		reply.Effort, reply.Project, reply.Folder = rv.Effort, rv.Project, folder
		reply.Model, reply.Version, reply.Hosts = r.model, r.version, r.hosts
		reply.Admitted, reply.AdmittedAt = admitted, time.Now().UTC().Truncate(time.Second)
		outcome = x.launchReview(ctx, rv, r, &reply)
		return nil
	})
	if err != nil {
		return reply, err
	}
	return reply, outcome
}

// ErrCodexStopped is a review whose context ended while codex was at work:
// codex was ended and nothing it answered is kept.
var ErrCodexStopped = errors.New("the codex review was stopped")

// launchReview records the launch, starts codex once and hands the reply to
// Judge. An error with reply.Sent false means the launch could not be recorded
// or codex could not be started, so nothing was sent. A stopped run is not
// judged: its error is ErrCodexStopped.
func (x *CodexCLI) launchReview(ctx context.Context, rv CodexReview, r codexReady, reply *CodexReply) error {
	repo := rv.Checkout
	if repo == "" {
		repo = rv.Dir
	}
	route := codexVendor + "/" + r.model
	sum := sha256.Sum256([]byte(rv.Prompt))
	start := LaunchStart{Role: rv.Role, Runner: Codex, ModelAsked: route, Repo: repo,
		Fallback: "codex-review-" + hex.EncodeToString(sum[:8]),
		Codex: &CodexLaunch{Version: r.version, ApprovalPolicy: codexApprovalPolicy, Sent: codexSentFor(rv.Project, len(rv.Over.Files)+len(rv.Over.Gone) > 0), Hosts: r.hosts,
			Admitted: reply.Admitted, AdmittedAt: reply.AdmittedAt, Effort: rv.Effort, Project: rv.Project}}
	// unjudged is why a launch ended with nothing for Judge to weigh.
	var unjudged error
	end, err := RecordLaunch(ctx, x.config.Ledger(), start, func(ctx context.Context) LaunchEnd {
		// codex gets what is left of the deadline, and no time for a wait at the
		// load gate, which would carry it past.
		left := time.Until(r.deadline).Truncate(time.Second)
		if left <= 0 {
			unjudged = fail(Codex, ReasonFailed,
				"codex was not started: the checks of this launch took all the time it holds the profile %s for", r.profile)
			return LaunchEnd{Err: unjudged, NotSent: true}
		}
		l := x.launch
		l.gateWaiting = nil
		if rv.Project != "" {
			l.maxStdout = max(l.maxStdout, codexProjectStdout)
		}
		res, runErr := startCodex(ctx, l, r.bin, codexReviewArgs(r.dirs.work, r.dirs.answer, r.model, rv.Effort), r.env, r.dirs.work,
			strings.NewReader(rv.Prompt), left)
		if errors.Is(runErr, ErrNotStarted) {
			unjudged = runErr
			return LaunchEnd{Err: runErr, NotSent: true}
		}
		reply.Sent, reply.LeftRunning = true, res.outputHeld
		launchExited(ctx)
		if ctx.Err() != nil {
			unjudged = ErrCodexStopped
			why := ErrCodexStopped.Error() + " while codex ran"
			if reply.LeftRunning {
				why += "; " + CodexLeftRunning
			}
			return LaunchEnd{Err: failAt(ErrKilled, Codex, ReasonFailed, "%s", why)}
		}
		events := readCodexEvents(res.stdout)
		reply.Text, reply.Usage = readCodexAnswer(r.dirs.answer), events.usage
		reply.Broke, reply.Waits, reply.Said = codexBroke(events, runErr, string(res.stderr), r.profile, reply.Text)
		if reply.Waits != "" {
			reply.ResetsAt = codexResetsAt(events.failure(), time.Now())
		}
		// A held output fails the run, so Broke says why already; this goes
		// ahead of it, where the ledger's bound on a reason keeps it.
		if reply.LeftRunning {
			reply.Broke = CodexLeftRunning + "; " + reply.Broke
		}
		end := LaunchEnd{Answer: Answer{Text: string(reply.Text), Sides: Sides{ModelAsked: route, Usage: events.usage,
			HarnessVersion: r.version}}}
		declined, jerr := rv.Judge(*reply)
		end.Declined = declined
		if jerr != nil {
			end.Err = failAt(jerr, Codex, ReasonFailed, "%s", jerr.Error())
		}
		return end
	})
	if err != nil {
		return fail(Codex, ReasonAbsent, "%s", err.Error())
	}
	if unjudged != nil {
		return unjudged
	}
	var fl *Failure
	if errors.As(end.Err, &fl) && fl.cause != nil {
		return fl.cause
	}
	return end.Err
}

// maxCodexAnswer bounds how much of codex's final message is read: more than a
// return may hold, so a longer one is seen to be longer.
const maxCodexAnswer = 4 << 20

// readCodexAnswer is the final message codex wrote to abcd's file, cleaned of
// control runes, or nothing where it wrote no file of its own.
func readCodexAnswer(path string) []byte {
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(path) // #nosec G304 -- abcd's own file in the launch's folder
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxCodexAnswer))
	if err != nil {
		return nil
	}
	return []byte(strings.TrimSpace(termsafe.SanitizeBlock(string(data))))
}

var (
	// codexAllowanceSpent is codex's wording for a plan, a workspace or a key
	// with nothing left to spend for now.
	codexAllowanceSpent = regexp.MustCompile(`(?i)usage limit|rate limit|quota|too many requests|\b429\b|out of credits|spend (cap|limit)`)
	// codexSignInFailed is codex's own wording for a sign-in that failed, as
	// its sources at rust-v0.180.0 print it and nothing wider: a refused token
	// refresh, and the HTTP 401 that stands after one, at the start of its
	// message. A failed turn that only speaks of signing in is not one.
	codexSignInFailed = regexp.MustCompile(`Your access token could not be refreshed\b` +
		`|^unexpected status 401 Unauthorized\b|^exceeded retry limit, last status: 401 Unauthorized\b`)
	// codexResetNamed is how codex names when an allowance is there again, in
	// the zone it was started in (codexZone): a time alone for today, else the
	// date with it, in whole minutes rounded down.
	codexResetNamed = regexp.MustCompile(`(?i)\btry again at (?:([A-Z][a-z]{2} \d{1,2})(?:st|nd|rd|th), (\d{4}) )?(\d{1,2}:\d{2} [AP]M)\b`)
)

// codexNotSignedIn is what `codex exec` prints on stderr where it holds no
// sign-in: it ends there, with no turn.
const codexNotSignedIn = "Not logged in. Run `codex login`"

// codexResetsAt is the time said names, read in codex's zone (codexZone)
// whatever now's is, or zero.
func codexResetsAt(said string, now time.Time) time.Time {
	now = now.UTC()
	m := codexResetNamed.FindStringSubmatch(said)
	if m == nil {
		return time.Time{}
	}
	date := m[1] + " " + m[2]
	if m[1] == "" {
		date = now.Format("Jan 2 2006")
	}
	at, err := time.ParseInLocation("Jan 2 2006 3:04 PM", date+" "+strings.ToUpper(m[3]), time.UTC)
	if err != nil {
		return time.Time{}
	}
	return at
}

// codexSaid bounds how much of codex's own error message a refusal repeats.
const codexSaid = 400

// failure is codex's own message on a failed run: the failed turn's, else the
// last error event's, "" for neither. What names the cause and what names the
// time it ends are read from this one message.
func (ev codexEvents) failure() string {
	if ev.failed == "" && len(ev.errors) > 0 {
		return ev.errors[len(ev.errors)-1]
	}
	return ev.failed
}

// codexBroke is why a run is no run that answered, or "". A used-up allowance
// is named with what codex printed, the reset time among it where codex prints
// one, and a failed sign-in with the profile and the one sign-in command.
// Nothing is sent by another route either way. waits is abcd's own sentence on
// either of those two, and said is what codex printed.
func codexBroke(ev codexEvents, runErr error, stderr, profile string, answer []byte) (why, waits, said string) {
	if runErr == nil && ev.failed == "" {
		switch {
		case ev.completed == 0:
			return "codex finished no turn", "", ""
		case len(answer) == 0:
			return "codex answered with nothing", "", ""
		}
		return "", "", ""
	}
	said = ev.failure()
	signIn := fmt.Sprintf("sign in once, in your own terminal, with `%s`", codexSignIn(profile))
	if said == "" && strings.Contains(stderr, codexNotSignedIn) {
		waits = fmt.Sprintf("codex says nobody is signed in on the codex profile %s; %s", profile, signIn)
		return waits, waits, ""
	}
	said = termsafe.Sanitize(fsutil.RedactHome(gitutil.ScrubURLCredentials(said)))
	signInFailed := codexSignInFailed.MatchString(said)
	if len(said) > codexSaid {
		said = strings.ToValidUTF8(said[:codexSaid], "") + "..."
	}
	switch {
	case signInFailed:
		failed := fmt.Sprintf("codex says its sign-in on the codex profile %s failed", profile)
		return failed + " (" + said + "); " + signIn, failed + "; " + signIn, said
	case codexAllowanceSpent.MatchString(said):
		waits = fmt.Sprintf("the plan's allowance on the codex profile %s is used up", profile)
		return waits + "; codex said: " + said, waits, said
	case said != "":
		return "codex's turn failed: " + said, "", said
	}
	var fl *Failure
	if errors.As(runErr, &fl) {
		return fl.Detail, "", ""
	}
	return "codex did not run to an end", "", ""
}
