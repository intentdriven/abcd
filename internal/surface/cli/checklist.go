package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/spf13/cobra"
)

// checklist.go — the `abcd checklist` verbs, the front door onto
// internal/core/checklist (itd-2610170638184486, spc-2610230805429429 step 2).
// Every write goes through checklist.UpdateKept, under the checklist's lock,
// and its schema and secret refusals reach the caller as they are: the field
// and the rule or pattern kind, never the value, at exit 2.
//
// The spec names a `show` verb for the whole list; the naming rule forbids a
// sub-verb that renames the bare state (brief 02-constraints/04-naming.md), so
// bare `abcd checklist` is the list and `show` takes the one id it shows.

// hostSessionIDEnv is where the host exports the session id of the session
// running a command. updated_by records it; a host that exports none, or a
// value not shaped like a session id, falls back to the away record's writer
// name (checklistWriter).
const hostSessionIDEnv = "CLAUDE_CODE_SESSION_ID"

// checklistStoreName names the store in a checkout-root refusal.
const checklistStoreName = "checklist"

// checklistIDCap caps the slug part of a minted id, short enough to type and
// leaving room for a -<n> suffix within the schema's id cap.
const checklistIDCap = 32

// checklistItemOutput is the --json envelope of add, set and show: the item's
// id and the item. Notice says the write started from something other than one
// clean list, and is absent otherwise.
type checklistItemOutput struct {
	ID     string         `json:"id"`
	Item   checklist.Item `json:"item"`
	Notice string         `json:"notice,omitempty"`
}

// checklistListOutput is the --json envelope of bare `abcd checklist`: the
// file the reader used, why, and the checklist, absent when there is none.
type checklistListOutput struct {
	Source    checklist.Source     `json:"source"`
	Reason    string               `json:"reason"`
	Checklist *checklist.Checklist `json:"checklist,omitempty"`
}

// checklistRenderOutput is the --json envelope of `abcd checklist render`.
type checklistRenderOutput struct {
	Source checklist.Source `json:"source"`
	Text   string           `json:"text"`
}

// newChecklistCommand builds `abcd checklist` and its sub-verbs.
func newChecklistCommand(asJSON *bool) *cobra.Command {
	var list bool
	var state string
	cmd := &cobra.Command{
		Use: "checklist",
		Long: "The working copy's checklist: what the session is working on, what it waits on\n" +
			"and what it has promised, kept in .abcd/.work.local/checklist.live.json so it\n" +
			"survives compaction and crashes. One list per working copy. An earlier abcd\n" +
			"knows the list as checklist.json beside it, where a folder keeps it from\n" +
			"writing over the list; a list such a release wrote there is read too.\n\n" +
			"Bare `abcd checklist` counts the items by state and names the few whose next\n" +
			"look has passed or that have been working longest; --list lists every item,\n" +
			"its id, state and title, --state <state> those in one state, and `show <id>`\n" +
			"every field of one. None of them writes anything.\n" +
			"The reader validates and scans the file; one that fails is passed over for the\n" +
			"last copy a checked write produced, and the first line says why. `add`, `set`\n" +
			"and the bare list are the session's verbs; edit the file by hand and the reader\n" +
			"refuses what it cannot vouch for.\n\n" +
			"The branch tips its drops record are kept beside the list, in\n" +
			"checklist.dropped-heads.json, which is held to the same checks.\n\n" +
			"Every write validates the whole checklist against its schema and scans every\n" +
			"field for secrets. A refusal names the field and the rule or the pattern kind,\n" +
			"never the value, exits 2 and writes nothing. updated_by is the host's session\n" +
			"id where the host exports one, otherwise the name the away record would give\n" +
			"the writer. No verb makes a network request.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if state != "" && !slices.Contains(checklist.States(), checklist.State(state)) {
				return &exitError{Code: 2, Msg: "abcd checklist: --state must be one of " + checklistStateWords()}
			}
			root, err := checklistRoot("")
			if err != nil {
				return err
			}
			res := checklist.Read(root)
			out := checklistListOutput{Source: res.Source, Reason: res.Reason}
			if res.Source != checklist.FromNothing {
				out.Checklist = &res.Checklist
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				if list || state != "" {
					writeSummary(w, checklistRowsSummary(res, state), false)
					return
				}
				writeSummary(w, checklistSummary(res, checklistNow()), false)
			})
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "list every item, its id, state and title, one row each; writes nothing")
	enumFlag(cmd.Flags(), &state, "state", "", "list only the items in one state: ", enumWords(checklist.States()), "")
	cmd.AddCommand(newChecklistAddCommand(asJSON), newChecklistSetCommand(asJSON),
		newChecklistShowCommand(asJSON), newChecklistRenderCommand(asJSON))
	return cmd
}

func newChecklistAddCommand(asJSON *bool) *cobra.Command {
	var waitsOn, nextLook, promise string
	var ownerRefs []string
	cmd := &cobra.Command{
		Use: `add "<title>"`,
		Long: "Add one item under a new id: a short slug of the title, with -2, -3 and so on\n" +
			"when the slug is taken. The id never changes after; `set` and `show` take it.\n\n" +
			"The item is working, or waiting when --waits-on names what it waits on: a record\n" +
			"id, pr:<number>, person:<role> or slot:<kind>. --next-look is when to look again,\n" +
			"an RFC 3339 timestamp. --promise is \"<trigger> => <act>\", split at the first =>.\n" +
			"--owner-ref names the work the item is about, once per reference: " + checklistOwnerRefWords + ";\n" +
			"a repeat is kept once. The title is one line of at most 200 characters.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			it := checklist.Item{Title: args[0], State: checklist.Working, WaitsOn: waitsOn, NextLook: nextLook,
				OwnerRefs: appendOwnerRefs(nil, ownerRefs)}
			if waitsOn != "" {
				it.State = checklist.Waiting
			}
			if promise != "" {
				trigger, act, ok := strings.Cut(promise, "=>")
				if !ok {
					return &exitError{Code: 2, Msg: `abcd checklist add: --promise must be "<trigger> => <act>" (nothing written)`}
				}
				it.Promise = &checklist.Promise{Trigger: strings.TrimSpace(trigger), Act: strings.TrimSpace(act)}
			}
			return checklistWrite(cmd, *asJSON, "add", func(_ string, c *checklist.Checklist) (int, error) {
				it.ID = mintChecklistID(c.Items, it.Title)
				c.Items = append(c.Items, it)
				return len(c.Items) - 1, nil
			})
		},
	}
	cmd.Flags().StringVar(&waitsOn, "waits-on", "", "what the item waits on: a record id, pr:<number>, person:<role> or slot:<kind>")
	cmd.Flags().StringVar(&nextLook, "next-look", "", "when to look at the item again, an RFC 3339 timestamp")
	cmd.Flags().StringVar(&promise, "promise", "", `a trigger and the act it promises, as "<trigger> => <act>"`)
	cmd.Flags().StringArrayVar(&ownerRefs, "owner-ref", nil, "the work the item is about, repeatable: "+checklistOwnerRefWords)
	return cmd
}

func newChecklistSetCommand(asJSON *bool) *cobra.Command {
	var state string
	var ownerRefs []string
	var clearOwnerRefs bool
	cmd := &cobra.Command{
		Use: "set <id> [--state <state>] [--owner-ref <ref>]... [--clear-owner-refs]",
		Long: "Change one item, by the id `add` minted, which stays the same. --state sets its\n" +
			"state: " + checklistStateWords() + ". --owner-ref adds a reference to the work the\n" +
			"item is about, once per reference (" + checklistOwnerRefWords + "), after the\n" +
			"ones it holds, a repeat kept once. --clear-owner-refs empties the list first, so\n" +
			"with --owner-ref it replaces the list. What no flag names is left as it was, and\n" +
			"at least one of the three is required. An unknown id, state or reference is\n" +
			"refused (exit 2).\n\n" +
			"--state dropped records the tip of each branch:<name> the item names\n" +
			"(dropped_heads), beside the list and never in it: the stop check leaves a\n" +
			"dropped branch out of the owed work only while its tip is still that one.\n" +
			"Changing a dropped item's references leaves the tip of a branch it still\n" +
			"names as it is. Removing a branch and naming it again in a later change\n" +
			"makes abcd note where it points by then.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if state == "" && len(ownerRefs) == 0 && !clearOwnerRefs {
				return &exitError{Code: 2, Msg: "abcd checklist set: name what to change: --state (one of " + checklistStateWords() +
					"), --owner-ref or --clear-owner-refs (nothing written)"}
			}
			return checklistWrite(cmd, *asJSON, "set", func(root string, c *checklist.Checklist) (int, error) {
				i := checklistIndex(c.Items, args[0])
				if i < 0 {
					return 0, errChecklistNoItem
				}
				it := &c.Items[i]
				refsBefore := slices.Clone(it.OwnerRefs)
				if state != "" {
					it.State = checklist.State(state)
				}
				if clearOwnerRefs {
					it.OwnerRefs = nil
				}
				it.OwnerRefs = appendOwnerRefs(it.OwnerRefs, ownerRefs)
				// A drop records each named branch's tip, so the stop check
				// retires the branch only while it stays there
				// (iss-2612162309243963); a state set to dropped again reads
				// the tips afresh.
				checklist.RecordDroppedHeads(context.Background(), root, it, refsBefore, state == string(checklist.Dropped))
				return i, nil
			})
		},
	}
	enumFlag(cmd.Flags(), &state, "state", "", "the item's new state: ", enumWords(checklist.States()), "")
	cmd.Flags().StringArrayVar(&ownerRefs, "owner-ref", nil, "add a reference to the work the item is about, repeatable: "+checklistOwnerRefWords)
	cmd.Flags().BoolVar(&clearOwnerRefs, "clear-owner-refs", false, "empty the item's references before any --owner-ref is added")
	return cmd
}

// checklistOwnerRefWords is the shapes an owner ref takes, as the help lines
// name them; the schema's own rule (checklist.Item.validate) is what checks
// them, on the write.
const checklistOwnerRefWords = "a record id, pr:<number> or branch:<name>"

// appendOwnerRefs is held with each of add not already in it appended, in the
// order given. The refs are not checked here: the write validates the whole
// item, so a refusal names the field's index in the list as written.
func appendOwnerRefs(held, add []string) []string {
	for _, ref := range add {
		if !slices.Contains(held, ref) {
			held = append(held, ref)
		}
	}
	return held
}

func newChecklistShowCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "show <id>",
		Long: "Show one item, every field, by the id `add` minted. Bare `abcd checklist`\n" +
			"lists them all. Writes nothing.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := checklistRoot("show")
			if err != nil {
				return err
			}
			res := checklist.Read(root)
			i := checklistIndex(res.Checklist.Items, args[0])
			if i < 0 {
				return checklistNotFound("show", res)
			}
			out := checklistItemOutput{ID: res.Checklist.Items[i].ID, Item: res.Checklist.Items[i]}
			if res.Source != checklist.FromFile || res.Warn {
				out.Notice = res.Reason
			}
			if res.TipsPassedOver && out.Notice == "" {
				out.Notice = checklist.TipsPassedOverLine
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				if out.Notice != "" {
					fmt.Fprintln(w, out.Notice)
				}
				writeChecklistItem(w, out.Item)
			})
		},
	}
}

func newChecklistRenderCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "render",
		Long: "Print the checklist as the text a session's context is given: the open items\n" +
			"first, then the done and dropped ones, each on one line. A checklist that fails\n" +
			"the reader's checks is passed over for the last good copy, with one line saying\n" +
			"why. Writes nothing.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := checklistRoot("render")
			if err != nil {
				return err
			}
			res := checklist.Read(root)
			text := checklist.Render(res, checklistRenderBudget)
			return render(cmd.OutOrStdout(), *asJSON, checklistRenderOutput{Source: res.Source, Text: text}, func(w io.Writer) {
				io.WriteString(w, text)
			})
		},
	}
}

// checklistUnreadableError is the refusal for a write over a checklist file
// that exists when neither it nor the last good copy can be read. It carries
// the reader's reason, which is fixed text naming abcd's own files and causes
// in abcd's own words (checklist.Result), so it names no file's content; the
// reason matters because the read fails for more than one cause (a field a
// newer abcd wrote, a scanner that cannot run, a matched secret, a hard link,
// a git that does not answer), and the remedy differs with each.
type checklistUnreadableError struct{ reason string }

func (e *checklistUnreadableError) Error() string {
	return "a checklist file exists and no list of this working copy, nor checklist.last-good.json, its last good copy, can be read, " +
		"so nothing was changed. The reader says: " + e.reason + " " +
		"A newer abcd that wrote a field this one does not know is one possible cause, not the only one. " +
		"First read the reason, which `abcd checklist --json` also shows, and fix what it names. " +
		"Update abcd if a newer one wrote the files. " +
		"Moving the files the reason names aside comes last, as the deliberate way to start a new list. " +
		"If .abcd/.work.local/checklist.json is a folder, leave it where it is."
}

// errChecklistNoItem is the refusal for an id the checklist does not hold. It
// does not repeat the id: an operand is as able to carry a pasted secret as a
// field is.
var errChecklistNoItem = errors.New("no item has that id; `abcd checklist` lists them")

// checklistRoot resolves the checkout root the store lives under, refusing at
// exit 2 outside any checkout.
func checklistRoot(verb string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := gitutil.CheckoutRoot(cwd, checklistStoreName)
	if err != nil {
		return "", checklistRefusal(verb, err)
	}
	return root, nil
}

// checklistWrite is add's and set's shared path: read the checklist, apply
// change, stamp it and write it, all under the lock checklist.UpdateKept holds,
// then print the item change answers the index of.
//
// A write starts from what the reader returns. When the list fails its checks
// the reader returns the last good copy, and the write builds on that, setting
// the file it replaces aside, unchanged, as
// checklist.unreadable-<UTC stamp>.json (checklist.UpdateKept). The notice says
// both, that the file still holds any secret the reader found, and what is
// kept beside the list that nobody has been told of (checklist.Beside), on
// stderr in text form and as a field with --json. Only a file judged bad, or
// one under a lasting cause, gets that far; a transient cause refuses the
// write instead. A new list starts only where no checklist file exists: when
// a file exists and none can be read, the write is refused with the reader's
// reason and changes nothing.
func checklistWrite(cmd *cobra.Command, asJSON bool, verb string, change func(root string, c *checklist.Checklist) (int, error)) error {
	root, err := checklistRoot(verb)
	if err != nil {
		return err
	}
	// The whole cycle runs under the checklist's lock (checklist.UpdateKept), so a
	// concurrent writer's item is never lost to this one's write.
	var (
		c      checklist.Checklist
		i      int
		read   checklist.Result
		beside checklist.Beside
	)
	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		c, read = res.Checklist, res
		if res.Source == checklist.FromNothing {
			if checklistFilesExist(root) {
				// A new list written here would replace files that hold items
				// this build cannot read; returning before change writes nothing.
				return c, &checklistUnreadableError{reason: res.Reason}
			}
			c = checklist.Checklist{}
		}
		var cerr error
		if i, cerr = change(root, &c); cerr != nil {
			return c, cerr
		}
		c.Schema = checklist.Schema
		c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		c.UpdatedBy = checklistWriter(root)
		return c, nil
	}, &beside)
	if errors.Is(err, errChecklistNoItem) {
		return checklistNotFound(verb, read)
	}
	if err != nil {
		return checklistRefusal(verb, err)
	}
	notice := checklistWriteNotice(read, kept, beside)
	out := checklistItemOutput{ID: c.Items[i].ID, Item: c.Items[i], Notice: notice}
	if !asJSON && notice != "" {
		fmt.Fprintln(cmd.ErrOrStderr(), "abcd checklist "+verb+": "+notice)
	}
	err = render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) {
		fmt.Fprintf(w, "%s %s\n", out.ID, out.Item.State)
	})
	if err == nil {
		checklist.Told(root, beside)
	}
	return err
}

// checklistWriteNotice is what a write that did not start from one clean list
// says, and "" when it did.
func checklistWriteNotice(read checklist.Result, kept string, beside checklist.Beside) string {
	// What the read still had to tell is among what beside names.
	read, _ = read.Apart()
	// A remedy the read gave for a file this write renamed is said anew.
	reason := read.ReasonAfter(beside)
	var says []string
	switch {
	case read.Source == checklist.FromLastGood:
		says = append(says, reason+" The write builds on that copy.")
	case kept != "":
		says = append(says, reason)
	case read.Source == checklist.FromNothing && !checklistNeverWritten(read):
		says = append(says, reason+" A new list was started.")
	}
	if kept != "" {
		says = append(says, "The "+path.Base(beside.Replaced)+" it replaced was set aside, unchanged, as "+kept+".")
		for _, name := range beside.Aside {
			says = append(says, "Another file it replaced was set aside as "+name+".")
		}
		if held := beside.SecretHeld(); held != "" {
			says = append(says, held)
		}
	}
	if differed := beside.Differed(); differed != "" {
		says = append(says, differed)
	}
	return strings.Join(says, " ")
}

// checklistFilesExist reports whether a checklist file may be present,
// so a reader's "nothing" over a file that failed is told from one never
// written. It fails closed: only a not-exist answer counts as absent, so an
// Lstat that fails for any other cause refuses the write rather than letting
// a new list replace a file it could not see.
func checklistFilesExist(root string) bool {
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath, checklist.OldFileRelPath} {
		fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		// The folder that keeps an earlier abcd off the list holds none.
		if errors.Is(err, fs.ErrNotExist) || (rel == checklist.OldFileRelPath && err == nil && fi.IsDir()) {
			continue
		}
		return true
	}
	return false
}

// checklistNotFound is the refusal for an id the reading does not hold. Where
// the list could not be read, or a file was passed over, it says that and why:
// there being no such item is not something such a reading knows.
func checklistNotFound(verb string, read checklist.Result) error {
	if read.Source == checklist.FromNothing && !checklistNeverWritten(read) {
		return &exitError{Code: 2, Msg: "abcd checklist " + verb +
			": the list could not be read, so no item can be looked up (nothing written). " + read.Reason}
	}
	if read.PassedOver {
		return &exitError{Code: 2, Msg: "abcd checklist " + verb +
			": no item read has that id, and a file that was passed over may hold it (nothing written). " + read.Reason}
	}
	return checklistRefusal(verb, errChecklistNoItem)
}

// checklistRefusal maps the store's refusals to exit 2 with nothing written:
// a schema violation, a secret, no local tier, a scanner that cannot vouch
// for the text, no checkout, an unknown id, and a lock another writer held past the wait. The store's wording names the
// field and the rule or pattern kind and never the value. Anything else is an
// I/O failure at exit 1.
func checklistRefusal(verb string, err error) error {
	prefix := "abcd checklist"
	if verb != "" {
		prefix += " " + verb
	}
	if ue := (*checklistUnreadableError)(nil); errors.As(err, &ue) {
		return refused(2, refusal.ChecklistUnreadable, prefix+": "+ue.Error())
	}
	if de := (*checklist.DroppedHeadsError)(nil); errors.As(err, &de) && !errors.Is(de, checklist.ErrTracked) {
		return refused(2, refusal.ChecklistUnreadable, prefix+": checklist.dropped-heads.json "+de.Why+
			", so nothing was changed. It holds the branch tips the dropped items record. "+
			"A newer abcd that wrote a field this one does not know is one possible cause, not the only one. "+
			"First fix what the reason names, or update abcd if a newer one wrote the file. "+
			"Moving the file aside comes last: the list stays; a tip the list itself still carries, "+
			"as v0.19.2 wrote one into a list not yet moved, then counts, and every other dropped branch "+
			"counts as owed until its item is set to dropped again.")
	}
	var fe *checklist.FieldError
	var se *checklist.SecretError
	switch {
	case errors.As(err, &fe), errors.As(err, &se),
		errors.Is(err, checklist.ErrNoLocalTier), errors.Is(err, checklist.ErrScannerUnavailable),
		errors.Is(err, gitutil.ErrNoCheckoutRoot), errors.Is(err, errChecklistNoItem),
		errors.Is(err, checklist.ErrLockHeld), errors.Is(err, checklist.ErrChanged), errors.Is(err, checklist.ErrFolder), errors.Is(err, checklist.ErrTracked), errors.Is(err, checklist.ErrLaneHeld), errors.Is(err, checklist.ErrNotKept):
		msg := strings.TrimPrefix(err.Error(), "checklist: ")
		// A refusal raised after the write changed a file or set one aside
		// says so itself; the tail would contradict it.
		if !checklist.Wrote(err) && !strings.Contains(msg, "nothing was written") {
			msg += " (nothing written)"
		}
		return &exitError{Code: 2, Msg: prefix + ": " + msg}
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

// checklistWriter is updated_by: the host's session id where the host exports
// one shaped like a session id, otherwise the away record's writer name (the
// holder name reservations resolve without a network read, else git's
// user.name), otherwise "unknown".
func checklistWriter(root string) string {
	if id := os.Getenv(hostSessionIDEnv); autonomy.ValidSessionID(id) {
		return id
	}
	if h := claim.ReaderHolder(root, claim.Options{}); h != "" {
		return h
	}
	if id, err := identity.EffectiveIdentity(root); err == nil && strings.TrimSpace(id.Name) != "" {
		return id.Name
	}
	return "unknown"
}

// mintChecklistID is a new item's id: the title's slug, or "item" for a title
// with nothing slug-able, suffixed -2, -3 and so on past the ids already held.
func mintChecklistID(items []checklist.Item, title string) string {
	base := recordid.Slug(title, checklistIDCap)
	if base == "" {
		base = "item"
	}
	id := base
	for n := 2; checklistIndex(items, id) >= 0; n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	return id
}

func checklistIndex(items []checklist.Item, id string) int {
	for i, it := range items {
		if it.ID == id {
			return i
		}
	}
	return -1
}

func checklistStateWords() string {
	words := make([]string, 0, len(checklist.States()))
	for _, s := range checklist.States() {
		words = append(words, string(s))
	}
	return strings.Join(words, ", ")
}

// writeChecklistItem prints one item: its id, state and title, then one
// indented line per optional field it carries.
func writeChecklistItem(w io.Writer, it checklist.Item) {
	fmt.Fprintf(w, "- %s [%s] %s\n", it.ID, it.State, it.Title)
	if it.WaitsOn != "" {
		fmt.Fprintf(w, "    waits on: %s\n", it.WaitsOn)
	}
	if it.NextLook != "" {
		fmt.Fprintf(w, "    next look: %s\n", it.NextLook)
	}
	if it.Promise != nil {
		fmt.Fprintf(w, "    promise: %s => %s\n", it.Promise.Trigger, it.Promise.Act)
	}
	if len(it.OwnerRefs) > 0 {
		fmt.Fprintf(w, "    about: %s\n", strings.Join(it.OwnerRefs, ", "))
	}
	if cr := it.Credential; cr != nil {
		scopes := make([]string, len(cr.Scope))
		for i, s := range cr.Scope {
			scopes[i] = string(s)
		}
		fmt.Fprintf(w, "    credential: %s, scope %s, expiry %s\n", cr.Kind, strings.Join(scopes, ", "), cr.Expiry)
	}
}
