package cli

// hook_session_name.go — the hooks' half of session naming
// (itd-2610111707085098, spc-2610152057143798). internal/core/sessionname
// decides the name and keeps the machine's register; this file reads what the
// hook payload says about the session, prints the core's notes on stderr, and
// shapes the prompt hook's stdout into the one object that sets a title.
//
// Session start reserves a name and sets no title, so its stdout is byte for
// byte what it was before naming: the host ignores a prompt-hook title equal
// to the one a session already has, so a title set at start never reached the
// session list (the intent's decision 9). The first prompt sets it. The host
// takes a title from a hook only as a JSON object on stdout, so on a prompt
// that sets a title the router's plain stdout becomes that object's
// additionalContext, which the host injects exactly as it injects plain
// stdout. Every other prompt leaves stdout as it was: the plain form is the
// default and the object is the exception.
//
// The title carries the version of abcd after the name, and a session outlives
// it: a restart or an update runs another. So a later prompt whose title is the
// session's name followed by a version works the version out again, and where
// the two differ resends the title, name unchanged and version current
// (dcn-2612250949558409). That is no rename: nothing is written to the
// register and no notice is given.
//
// The repository's name stands in front of the session's name, so a person can
// tell one window from another (iss-2612300933133935). It is read once: a
// title that names a repository keeps it, and a later prompt adds it to a title
// that names none.
//
// Every prompt also re-asserts the session's hold on its name in the register
// (sessionname.Prompt): a hold session start could not make is made then, and
// a session that finds another running session holding its name takes the
// next free name. That prompt sets the new name as the title and carries one
// notice saying so, in the context and in the person's line.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// sessionNameMachine is the machine naming reads (the home, the process table,
// the hook's parent) and whether naming runs at all. Production always names;
// the package's TestMain switches naming off, so no test that did not ask for
// it reads this machine's process table or writes a register into a home, and
// a test that does ask swaps in a fixture machine.
var sessionNameMachine = func() (sessionname.Machine, bool) { return sessionname.Live(), true }

// startSessionName is the session-start hook's naming: it reserves the name
// the first prompt sets, and writes nothing to stdout. Its notes go to
// stderr, masked, one line each; it never fails the hook.
func startSessionName(cmd *cobra.Command, in hookInput, cwd string) {
	m, ok := sessionNameMachine()
	if !ok {
		return
	}
	req := sessionname.Request{SessionID: in.SessionID, Source: in.Source, Title: sessionname.BareTitle(in.SessionTitle), AgentID: in.AgentID}
	// The persona list is read from the repository the rules loader reads,
	// bounded by the same ownership gate, and only when the payload is one
	// naming acts on: the resolution asks git.
	if sessionname.Acts(req) {
		req.Root = rules.ResolveRoot(cwd)
	}
	for _, n := range sessionname.Start(m, req).Notes {
		diagnosticLine(cmd.ErrOrStderr(), "%s", n)
	}
}

// promptSessionName is the prompt hook's naming: the title owed on this
// prompt, or "", and the notice that says the session now has a new name, or
// "". The title is owed for a name the session is to take, or for a running
// version its title does not name (retitle). Every prompt re-asserts the
// session's hold on its name (sessionname.Prompt); root is the repository the
// rules loader already
// resolved, whose persona list names a session that has to take a new name,
// so naming asks git nothing of its own. Its notes go to stderr; it never
// fails the hook.
func promptSessionName(cmd *cobra.Command, in hookInput, root string) (title, notice string) {
	m, ok := sessionNameMachine()
	if !ok {
		return "", ""
	}
	// The title's version suffix is abcd's own, so the register and every
	// comparison of names read the title without it.
	out := sessionname.Prompt(m, sessionname.Request{Root: root, SessionID: in.SessionID, Title: sessionname.BareTitle(in.SessionTitle), AgentID: in.AgentID})
	for _, n := range out.Notes {
		diagnosticLine(cmd.ErrOrStderr(), "%s", n)
	}
	where := in.Cwd
	if where == "" {
		where = root
	}
	if out.Name == "" {
		// A prompt that could not make its hold changes nothing.
		if len(out.Notes) > 0 {
			return "", out.Notice
		}
		return retitle(cmd, m, in, where), out.Notice
	}
	// The title the session carries may name a repository already, which a
	// new name keeps.
	repository, _, _ := sessionname.Split(in.SessionTitle)
	if repository == "" {
		// The prompt hook carries no deadline of its own, so the read takes one.
		base := cmd.Context()
		if base == nil {
			base = context.Background()
		}
		ctx, cancel := context.WithTimeout(base, sessionTitleBudget)
		defer cancel()
		repository = titleRepository(ctx, where)
	}
	return sessionname.Titled(repository, out.Name, sessionTitleSuffix(cmd.Context(), where)), out.Notice
}

// titleRepository is the repository a title names: that of the project folder
// the host names to its hooks, which is the one the window was opened on
// wherever the session has since gone, else that of where, the folder the
// prompt's payload names. "" outside a repository. The caller gives ctx its
// deadline.
func titleRepository(ctx context.Context, where string) string {
	if project := os.Getenv("CLAUDE_PROJECT_DIR"); project != "" {
		where = project
	}
	return sessionname.Repository(ctx, where)
}

// retitle is the title owed because the one the session carries names another
// version than the abcd running, or no repository where the session has one:
// the same name with the version of now and the repository, "" when none is
// owed. abcd may reset one shape of title alone, this session's name as
// registered and then a version suffix, with or without a repository in front,
// and it does so on no sub-agent's prompt. A repository the title names is
// kept. A check that names no version, or is not done within
// sessionRetitleBudget, leaves the title.
func retitle(cmd *cobra.Command, m sessionname.Machine, in hookInput, where string) string {
	repository, name, ok := sessionname.Split(in.SessionTitle)
	if !ok || name == "" || in.AgentID != "" || sessionname.NameOf(m, in.SessionID) != name {
		return ""
	}
	base := cmd.Context()
	if base == nil {
		base = context.Background()
	}
	ctx, cancel := context.WithTimeout(base, sessionRetitleBudget)
	defer cancel()
	// The read is waited for no longer than the limit, whatever it is doing:
	// parts of it take no context. It writes nothing and the hook's process
	// ends soon after, so a late answer is dropped.
	type parts struct{ repository, suffix string }
	read, got := sessionTitleSuffix, make(chan parts, 1)
	go func() {
		now := parts{repository: repository, suffix: read(ctx, where)}
		if now.repository == "" {
			now.repository = titleRepository(ctx, where)
		}
		got <- now
	}()
	var now parts
	select {
	case now = <-got:
	case <-ctx.Done():
	}
	// Past the limit the read may be partial yet carry a version, so it is
	// not used.
	if ctx.Err() != nil || now.suffix == "" {
		return ""
	}
	if title := sessionname.Titled(now.repository, name, now.suffix); title != in.SessionTitle {
		return title
	}
	return ""
}

// sessionRetitleBudget bounds the check a titled session's later prompts make;
// a variable so a test pins it.
var sessionRetitleBudget = time.Second

// sessionTitleSuffix is the version the title carries after the name: the
// running abcd's release, with ", outdated" when an installed copy is newer,
// or "dev" and a commit for a build from source (dcn-2612041812481804). It
// reads the disk, on the prompt that sets a title and on each later prompt of a
// session whose title carries a version. A variable so a test pins it.
var sessionTitleSuffix = func(ctx context.Context, cwd string) string {
	if cwd == "" {
		return ""
	}
	if ctx == nil {
		ctx = context.Background()
	}
	// The prompt hook carries no deadline of its own, so the read takes one,
	// as the session-start hook's does.
	ctx, cancel := context.WithTimeout(ctx, sessionTitleBudget)
	defer cancel()
	return copies.TitleSuffix(titleCopies(ctx, cwd))
}

// sessionTitleBudget bounds the title's read of the copies on the prompt
// that sets a name's title.
const sessionTitleBudget = 5 * time.Second

// titleCopies is the read sessionTitleSuffix makes; a variable so a test
// sees the context it is handed.
var titleCopies = ahoy.TitleCopiesContext

// withNotice carries naming's notice on the prompt that sets a new name: in
// the context, so the agent knows the name it now answers to, and in the
// person's line beside any other.
func withNotice(text, message, notice string) (string, string) {
	if notice == "" {
		return text, message
	}
	if message != "" {
		message += " "
	}
	return joinBlocks(text, notice), message + notice
}

// titledOutput is the hook output object that sets a session's title. The
// field order is the spec's.
type titledOutput struct {
	HookSpecificOutput titledFields `json:"hookSpecificOutput"`
}

type titledFields struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
	SessionTitle      string `json:"sessionTitle"`
}

// emitTitled writes the one object that sets title from the prompt hook,
// carrying context, the text the hook would otherwise have printed. A write
// that fails is named on stderr and the hook still exits 0, as every hook verb
// does.
func emitTitled(cmd *cobra.Command, context, title string) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	// The context is the hook's own text, and the host decodes it whole; HTML
	// escaping would only make the object harder for a person to read.
	enc.SetEscapeHTML(false)
	if err := enc.Encode(titledOutput{HookSpecificOutput: titledFields{
		HookEventName: "UserPromptSubmit", AdditionalContext: context, SessionTitle: title,
	}}); err != nil {
		diagnosticLine(cmd.ErrOrStderr(), "abcd session name: the title was not written (%s)", err.Error())
		return
	}
	if _, err := io.Copy(cmd.OutOrStdout(), &b); err != nil {
		diagnosticLine(cmd.ErrOrStderr(), "abcd session name: the title was not written (%s)", err.Error())
	}
}
