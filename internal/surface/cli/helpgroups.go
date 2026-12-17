package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// helpgroups.go — itd-146: `abcd --help` lists the person's verbs under labelled
// groups, and `abcd --help --agent` adds a second block of the verbs agents and
// hosts call, each line naming the page an agent reads next.
//
// Placement is presentation only. No verb is hidden, renamed, moved or nested by
// it, and every verb runs the same whichever block lists it; the group titles
// carry no adr-40 bucket meaning. What makes the placement last is the gate
// around it: the surface snapshot records each placement (surface.Command.Group
// and .Block), TestEveryVisibleVerbHasAGroup fails on a visible top-level verb
// with no group, and TestCommandPagesDeclareTheirBlock holds each command page's
// `block:` frontmatter to the tree. The plugin menu follows the same placement
// (itd-2610090831227812): TestCommandPagesMatchTheMenu holds every agents page
// to the host's `user-invocable: false`, which hides it from a person's
// `/abcd:` menu, and TestPluginPersonListEqualsTheCLIs holds the people pages
// equal to the person's groups here.

// The help group ids. The first five are the person's groups, in the order the
// help lists them; groupAgents is the agents-and-hosts block, which is one
// group because it is one list.
const (
	groupSetUp       = "set-up"
	groupRecords     = "records"
	groupChecks      = "checks"
	groupPortability = "portability"
	groupRelease     = "release"
	groupAgents      = "agents"
)

// The two blocks a listed entry belongs to, as the snapshot and the command
// pages' `block:` frontmatter spell them.
const (
	blockPeople = "people"
	blockAgents = "agents"
)

// helpPeopleGroups is the person's groups in the order the help renders them.
var helpPeopleGroups = []*cobra.Group{
	{ID: groupSetUp, Title: "Set-up:"},
	{ID: groupRecords, Title: "Records:"},
	{ID: groupChecks, Title: "Checks:"},
	{ID: groupPortability, Title: "Portability:"},
	{ID: groupRelease, Title: "Release:"},
}

// The lines the root help renders around the groups.
const (
	// helpPeopleTitle heads the person's block in `abcd --help --agent`.
	helpPeopleTitle = "For people:"
	// helpAgentsTitle heads the agents-and-hosts block. It is also the cobra
	// title of groupAgents, so the one list has one name.
	helpAgentsTitle = "For agents and hosts (each line names the page to read next):"
	// helpAgentRefusal is the refusal of --agent anywhere but beside --help:
	// on the bare board and on the help verb alike, it names the spelling that
	// works.
	helpAgentRefusal = "--agent expands the help listing; run `abcd --help --agent`"
)

// Annotation keys the placement writes onto a command.
const (
	// annotationHelpBlock marks a SUB-verb listed in its own right; a top-level
	// verb's block derives from its group.
	annotationHelpBlock = "abcd.help.block"
	// annotationHelpPage is the page an agents-block line names.
	annotationHelpPage = "abcd.help.page"
)

// helpPlacement is where one entry is listed. A top-level verb carries a group;
// an entry of the agents block carries the page an agent reads next. A sub-verb
// is listed in its own right only in the agents block (the person's groups list
// top-level verbs), so a sub-verb placement is always an agents-block one.
type helpPlacement struct {
	group string
	page  string
}

// helpPlacements is every placement, keyed by the path below the root. The
// product thinker placed every verb on 2026-10-09 and 2026-10-10, by who types
// it: a command a person needs to do their job is a person's, and only a
// command no person types leaves the person's list (itd-2610090831227812; the
// entries P1 to P6 in spc-2610100613109045's verb audit). P1 puts abcd (the
// board), ahoy, build, capture, decide, disembark, embark, intent, land, launch,
// update, ideate, dashboard, lab and reading with people, and lint, reflect,
// inbox, implement, history, site, docs, scribe, identity, guard, hook and
// statusline with agents. P2 keeps drain with agents until itd-82 ships. P3
// makes peers and mode agents only, P4 report, spec and rules, and P6 banlist.
// The old memory and source verbs merged into library, a person's verb under
// records (P4 and decision 1), and changelog into launch as its preview
// (`launch --dry-run`, P4), so neither source nor changelog has a placement;
// the memory name returned as the agents' memory-notes verb
// (itd-2610091918433290), which the verb split gave it. Neither
// surface caps the person's list (the 2026-10-09 menu ruling), and the plugin menu lists the
// same commands (TestPluginPersonListEqualsTheCLIs). The groups are the spec's
// decision 1: ideate under records, reading and lab under checks, dashboard
// under set-up. cobra's own `help` and `completion` are filed under set-up by
// applyHelpPlacement, because they exist only once the tree executes.
var helpPlacements = map[string]helpPlacement{
	// The person's groups.
	"ahoy":      {group: groupSetUp},
	"dashboard": {group: groupSetUp},
	"session":   {group: groupSetUp},
	// start is a person's verb and theirs alone: it refuses off a terminal, and
	// its first run sets up the account's profile (itd-2611251725203320).
	"start": {group: groupSetUp},
	// sweep is a person's verb under set-up, beside ahoy, whose worktree
	// prune it calls (itd-2610222214476887): the person asked for one verb
	// that clears what a repository has left lying around.
	"sweep": {group: groupSetUp},
	// needs is a person's verb under set-up: its acts refuse off a terminal, and
	// registering where a tool lives is part of setting up this computer
	// (itd-2611041815429986).
	"needs":   {group: groupSetUp},
	"update":  {group: groupSetUp},
	"agents":  {group: groupRecords},
	"build":   {group: groupRecords},
	"capture": {group: groupRecords},
	"decide":  {group: groupRecords},
	"ideate":  {group: groupRecords},
	"intent":  {group: groupRecords},
	"land":    {group: groupRecords},
	// landings is the reader of how each change landed, beside status and
	// land (spc-2610301950480609 approach 8): land pushes and arms, status
	// lists what lapses within the hour.
	"landings": {group: groupRecords},
	"library":  {group: groupRecords},
	// status is the people's view of what everyone else is doing
	// (itd-2609151838312703 decision 21): the announcements, who holds which
	// reservation and any release being cut.
	"status": {group: groupRecords},
	// experiment is a person's verb under checks, beside lab, whose runs its
	// report reads (itd-2612141509467149).
	"experiment": {group: groupChecks},
	"lab":        {group: groupChecks},
	"reading":    {group: groupChecks},
	"disembark":  {group: groupPortability},
	"embark":     {group: groupPortability},
	"launch":     {group: groupRelease},
	// embargo is a person's verb under release (spc-2610120557432880, step
	// 10): the person decides every verdict and approves every act on GitHub.
	"embargo": {group: groupRelease},

	// The agents-and-hosts block. rules names the page that installs the rule
	// loader, and spec the user-facing half of the spec lifecycle (the spec's
	// decision 2). explain is the agents' answer to how a command is called
	// (spc-2610301431075964 approach 3).
	"announce":            {group: groupAgents, page: "commands/announce.md"},
	"banlist":             {group: groupAgents, page: "commands/banlist.md"},
	"checklist":           {group: groupAgents, page: "commands/checklist.md"},
	"docs":                {group: groupAgents, page: "commands/docs.md"},
	"explain":             {group: groupAgents, page: "commands/explain.md"},
	"guard":               {group: groupAgents, page: "commands/guard.md"},
	"guard hook":          {page: "commands/guard.md"},
	"guard approve":       {page: "commands/guard.md"},
	"history":             {group: groupAgents, page: "commands/history.md"},
	"ideate record":       {page: "commands/ideate.md"},
	"identity":            {group: groupAgents, page: "commands/identity.md"},
	"implement":           {group: groupAgents, page: "commands/implement.md"},
	"inbox":               {group: groupAgents, page: "commands/inbox.md"},
	"intent audit ingest": {page: "commands/intent.md"},
	"lint":                {group: groupAgents, page: "commands/lint.md"},
	"memory":              {group: groupAgents, page: "commands/memory.md"},
	"mode":                {group: groupAgents, page: "commands/mode.md"},
	"peers":               {group: groupAgents, page: "commands/peers.md"},
	"reflect":             {group: groupAgents, page: "commands/reflect.md"},
	"reserve":             {group: groupAgents, page: "commands/reserve.md"},
	"report":              {group: groupAgents, page: "commands/report.md"},
	"rules":               {group: groupAgents, page: "commands/ahoy.md"},
	"scribe":              {group: groupAgents, page: "commands/scribe.md"},
	"site":                {group: groupAgents, page: "commands/site.md"},
	"spec":                {group: groupAgents, page: "commands/intent.md"},
	"statusline":          {group: groupAgents, page: "commands/ahoy.md"},

	// Role 2's ingest sits in the agents block beside Role 1's.
	"intent consistency ingest": {page: "commands/intent.md"},

	// The pre-pass is the host's half of the planning interview (itd-42): the
	// page runs it either side of its own judgement, so it lists with the agents.
	"intent prepass": {page: "commands/intent.md"},

	// Each drain run performs one move and names the run an agent drives with
	// `implement step`, so it stays with the agents until itd-82 ships (ruling
	// BX1 of 2026-09-29, P2), when it joins the person's list.
	"drain": {group: groupAgents, page: "commands/drain.md"},
}

// applyHelpPlacement declares the groups on root, files every placed entry, and
// installs the grouped help render. agent is the root's --agent flag.
//
// A placement naming a path the tree does not register is skipped here and
// named by TestPlacementChangesNoInvocation, so construction never panics over a
// table entry.
func applyHelpPlacement(root *cobra.Command, agent *bool) {
	root.AddGroup(helpPeopleGroups...)
	root.AddGroup(&cobra.Group{ID: groupAgents, Title: helpAgentsTitle})
	root.SetHelpCommandGroupID(groupSetUp)
	root.SetCompletionCommandGroupID(groupSetUp)

	for path, p := range helpPlacements {
		cmd := findByPath(root, strings.Fields(path))
		if cmd == nil {
			continue
		}
		if p.group != "" {
			cmd.GroupID = p.group
		}
		if cmd.Parent() != root && p.page != "" {
			annotate(cmd, annotationHelpBlock, blockAgents)
		}
		if p.page != "" {
			annotate(cmd, annotationHelpPage, p.page)
		}
	}

	// Every other command draws its own help in the same style
	// (verbhelp.go); its long text is behind `abcd explain <path>`.
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		w := cmd.OutOrStdout()
		if cmd != root {
			renderPlainVerbHelp(w, cmd, summaryFrame(w, false))
			return
		}
		if *agent {
			renderRootHelp(w, root)
			return
		}
		noColor, _ := root.Flags().GetBool("no-color")
		renderPlainRootHelp(w, root, summaryFrame(w, noColor))
	})
}

// applyHelpVerbAgentRefusal answers `abcd help --agent` with the refusal the
// bare `abcd --agent` gives, naming the spelling that works, instead of cobra's
// bare "unknown flag: --agent" (iss-2609251645376019). cobra builds its help
// verb inside Execute, after every flag-error function in the tree is set, so
// the verb inherits the root's; the root's is wrapped here, after the generic
// tagging, and passes every other error through unchanged.
func applyHelpVerbAgentRefusal(root *cobra.Command) {
	inner := root.FlagErrorFunc()
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		if cmd != root && cmd.Parent() == root && cmd.Name() == "help" {
			if m := unknownFlagRe.FindStringSubmatch(err.Error()); m != nil && m[1] == "--agent" {
				return &exitError{Code: 2, Msg: helpAgentRefusal}
			}
		}
		return inner(cmd, err)
	})
}

func annotate(cmd *cobra.Command, key, value string) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[key] = value
}

// isTopLevel reports whether cmd sits directly under the root.
func isTopLevel(cmd *cobra.Command) bool {
	return cmd.HasParent() && !cmd.Parent().HasParent()
}

// helpGroup is the group the snapshot records: a visible top-level verb's
// GroupID, and nothing for any other command.
func helpGroup(cmd *cobra.Command) string {
	if !isTopLevel(cmd) || cmd.Hidden || cmd.Deprecated != "" {
		return ""
	}
	return cmd.GroupID
}

// helpBlock is the block that lists cmd, or "" when no line lists it on its own.
func helpBlock(cmd *cobra.Command) string {
	if isTopLevel(cmd) {
		switch helpGroup(cmd) {
		case "":
			return ""
		case groupAgents:
			return blockAgents
		default:
			return blockPeople
		}
	}
	if cmd.Deprecated != "" {
		return "" // a stub that moved whole is listed nowhere (itd-2609212130136102)
	}
	return cmd.Annotations[annotationHelpBlock]
}

// listed reports whether the root's help lists cmd: an available command, or
// cobra's help command, which cobra marks unavailable but lists all the same.
func listed(cmd *cobra.Command) bool {
	return cmd.IsAvailableCommand() || (isTopLevel(cmd) && cmd.Name() == "help")
}

// ungroupedVerbs names every listed top-level verb whose group is missing or is
// not one root declares — the verbs criterion 3 fails a test on. A hidden verb
// is exempt: it never renders, so a group would be a claim about nothing.
func ungroupedVerbs(root *cobra.Command) []string {
	var out []string
	for _, sub := range root.Commands() {
		if !listed(sub) {
			continue
		}
		if sub.GroupID == "" || !root.ContainsGroup(sub.GroupID) {
			out = append(out, sub.Name())
		}
	}
	sort.Strings(out)
	return out
}

// helpEntry is one line of the root's list.
type helpEntry struct {
	name, short, page string
}

// agentEntries collects the agents-and-hosts block from the whole tree, sorted
// by path, so a sub-verb sits beside its parent.
func agentEntries(root *cobra.Command) []helpEntry {
	var out []helpEntry
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if listed(sub) && helpBlock(sub) == blockAgents {
				out = append(out, helpEntry{
					name:  strings.TrimPrefix(sub.CommandPath(), root.Name()+" "),
					short: sub.Short,
					page:  sub.Annotations[annotationHelpPage],
				})
			}
			walk(sub)
		}
	}
	walk(root)
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// renderRootHelp writes the root's long help, `abcd --help --agent`: the
// sentence, the description and the usage, the person's block and then the
// agents-and-hosts block, each verb with its whole sentence, then the flags
// with their whole help. The layout follows cobra's own template. The plain
// `abcd --help` is renderPlainRootHelp, which leads here for the long text.
func renderRootHelp(w io.Writer, root *cobra.Command) {
	groups := personGroups(root)
	agents := agentEntries(root)
	// Each block is sized over its own names, so the person's block is never
	// padded to the agents block's longest path (iss-2609251645374557).
	width, agentWidth := 0, 0
	for _, e := range agents {
		agentWidth = max(agentWidth, len(e.name))
	}
	for _, entries := range groups {
		for _, e := range entries {
			width = max(width, len(e.name))
		}
	}

	// The root's help opens with its sentence, as every verb's does
	// (itd-2609212113220149), and the long help follows it.
	if short := strings.TrimSpace(root.Short); short != "" {
		fmt.Fprintf(w, "%s\n\n", short)
	}
	if long := strings.TrimSpace(root.Long); long != "" {
		fmt.Fprintf(w, "%s\n\n", long)
	}
	fmt.Fprintf(w, "Usage:\n  %s\n  %s [command]\n\n", root.UseLine(), root.CommandPath())
	fmt.Fprintf(w, "%s\n\n", helpPeopleTitle)
	for _, g := range helpPeopleGroups {
		entries := groups[g.ID]
		if len(entries) == 0 {
			continue
		}
		fmt.Fprintf(w, "%s\n", g.Title)
		for _, e := range entries {
			fmt.Fprintf(w, "  %-*s  %s\n", width, e.name, e.short)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%s\n", helpAgentsTitle)
	for _, e := range agents {
		fmt.Fprintf(w, "  %-*s  %s (read %s)\n", agentWidth, e.name, e.short, e.page)
	}
	fmt.Fprintln(w)
	if flags := strings.TrimRight(root.LocalFlags().FlagUsages(), " \n"); flags != "" {
		fmt.Fprintf(w, "Flags:\n%s\n\n", flags)
	}
	fmt.Fprintf(w, "Use \"%s [command] --help\" for more information about a command.\n", root.CommandPath())
}

// personGroups is the person's block, by group id, each entry with its whole
// sentence, in the order the root registers the verbs.
func personGroups(root *cobra.Command) map[string][]helpEntry {
	groups := map[string][]helpEntry{}
	for _, sub := range root.Commands() {
		if listed(sub) && helpBlock(sub) == blockPeople {
			groups[sub.GroupID] = append(groups[sub.GroupID], helpEntry{name: sub.Name(), short: sub.Short})
		}
	}
	return groups
}
