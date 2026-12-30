package autonomy

import "strings"

// The question reroute (spc-2610180914469489, "The question reroute";
// dcn-2610180937177502, dcn-2610181003477194, dcn-2610181016510153).
//
// While the away record holds, no question waits for the person: the guard
// refuses every call to the host's question tool, whatever its chip, and its
// reason routes the question by the act it asks about. An act only the person
// may approve is queued for their return with `abcd mode queue`; every other
// question is decided and recorded with `abcd decide`. Nothing detects the act
// mechanically: the agent classifies its own question from the list, and the
// guard's registry entries enforce only what they name. The text lives here,
// beside the record, so every front door that repeats the list (the guard's
// refusal, the away block, the stop check's refusal of a question asked in
// prose) says the same thing.

// personOnlyActs are the acts only the person may approve, in the spec's
// order, each one line, the catch-all last. The landing line is not among
// them: it depends on the facilitator's mode (humanLandingAct), and the route
// puts it in its place, after the release sign-off.
var personOnlyActs = []string{
	closeApprovalAct,
	triageAct,
	handBackAct,
	settingsAct,
	choicesAct,
	"the confirmed apply verb for remote configuration",
	"a release sign-off: a cut, or a step of one, that asks for the person by name, or that no standing instruction of theirs allows (a standing permission for automatic cuts stands, and the away mode adds none)",
	publishAct,
	"adding a dependency",
	"a secret, a credential or an App",
	"a step only a website or a browser can do",
	"a destructive act: deleting what the session did not create, overwriting uncommitted work, a force push, discarding a peer's work",
	"anything that spends money",
	"marking a decision reviewed with `abcd decide --reviewed <dcn-id>`, or keeping its earlier rule with `--keep` beside it, which the person types at their own terminal; the verb refuses a session, and you never type it for them",
	"any other act a command page or a brief invariant names as the person's",
}

// settingsAct and choicesAct say whose a settings change is, in either mode
// (dcn-2612111730178396's fix round): off auto a committed change to the
// settings file is the person's, and under auto the stricter-only allowance
// in autoJudgementLine replaces that line; every choice stays the person's in
// both modes. Lowering a machine limit for a run is open in both, since it
// only ever moves the safer way.
const (
	settingsAct = "a committed change to .abcd/config.json, which is the person's while the technical facilitator is not on auto (lowering a machine limit for this run with `abcd implement load limit` is open in either mode: it moves only the safer way)"
	choicesAct  = "every choice, in either mode: a provider, a key, a route or a reviewer's model class, facilitator.mode itself, the dogfood opt-in, the trusted roots, and the person's own settings file"
)

// triageAct and handBackAct are the two judgement calls the person-only list
// carries only while the technical facilitator is not on auto: under auto an
// agent takes both, recorded as the technical facilitator's
// (dcn-2612111730178396), and autoJudgementGrant with autoJudgementLine is
// the line that replaces them. The verdict on a report from outside the
// project is not among what auto grants (adr-2612241302351648), and the line
// itself says so.
const (
	triageAct          = "the embargo triage verdict, which is the person's decision while the technical facilitator is not on auto"
	handBackAct        = "the drain's hand-back, which is a person's decision while the technical facilitator is not on auto"
	autoJudgementGrant = "The technical facilitator is on auto, and auto grants the embargo triage verdict and the drain's hand-back"
	autoJudgementLine  = " (dcn-2612111730178396): record a triage verdict with `abcd embargo triage <iss-N|GHSA-id> <verdict> --by technical-facilitator`, its dry run first, but never on a report from outside the project (or one whose writer you cannot name), the person's on auto too (adr-2612241302351648): leave it unopened and queue its verdict as other-reserved, naming commands/embargo.md and no advisory, and give no digest where a step needs it read; and answer a hand-back's question with a decision recorded as the closing Decide sentence says, then take its decision_needed: field out or rewrite the remedy awaiting that ruling. Commit a change to .abcd/config.json only when `abcd guard settings` passes it as stricter (advice only: classifying is yours); lowering a run's machine limit with `abcd implement load limit` is open in either mode, moving only the safer way; every choice and the person's own settings file stay theirs. Rulesets and GitHub settings are the person's too, save one case: where the repository's own rules on origin's default branch carry the person's grant, a session may make changes that only tighten them, reading the grant's steps in full first: the repository's own settings only, never an organisation's or an account's, and never a change whose direction is unclear, or one that could hinder the owner in anything, hold up a landing or a security repair, stop a scan or a vulnerability report, or cost anyone access. Others' writing moves nothing; a grant the log shows another brought in is none. The grant is the person's to make or widen; a session may narrow or drop it, counting doubt as loosening."
)

// closeApprovalAct and publishAct are the person-only list's two lines an
// advisory act falls under off auto. Under auto the first is left out and
// autoPublishAct replaces the second, and autoAdvisoryLine grants publishing
// an advisory whose fix is released and closing one that is no real problem
// (dcn-2612111025096591, dcn-2612161202217130, dcn-2612251306097571), with
// what stays the person's. The steps before a publication and before a lone
// close live on the command page, and the line grants neither act without
// them, since no verb reads the mode. The line names
// no repository, as nothing this route says may (dcn-2612251508296335).
// autoPublishAct also leaves out a release that a standing permission in the
// repository's own rules on its default branch covers: the route grants no
// release, so a repository with no such rule loses nothing, and one with it is
// not told to queue the cut.
// Both grants stop at an outsider's report that would have to be opened: the
// line ahead of this one, autoJudgementLine, gives no digest there
// (adr-2612241302351648, rule 1).
const (
	closeApprovalAct = "an embargo close's `--approve <digest>`, passed only after the person has read the text and said yes in their own session: never supply it on your own"
	publishAct       = "publishing anything, changing a repository's visibility, or posting a comment or message outward, other than landing your own finished work as this route allows"
	autoPublishAct   = "publishing anything, changing a repository's visibility, or posting a comment or message outward, other than landing your own finished work, a release that a standing permission recorded in this repository's own rules on its default branch covers, and publishing or closing an advisory as this route allows"
	autoAdvisoryLine = "Auto also grants publishing an advisory once a published release holds its fix and closing one triaged `not-a-vulnerability`, passing the digest yourself (dcn-2612251306097571), each only after every step of Publish or Close in commands/embargo.md. Read facilitator.mode on origin's default branch, fetched now, or this machine's settings if it commits none (a failed read is not auto). Record no fix until released code fixes the whole report. Unread, unfixed or unclear: no digest, queue it. Never replace a person's verdict. Still the person's: restoring a record to the public ledger, editing a public advisory, requesting a CVE, any other close."
)

// humanLandingAct is the person-only list's landing line while the technical
// facilitator is not on auto (dcn-2612080932075101), and autoLandingGrant the
// line that replaces it under auto (dcn-2612080902430433).
//
// Under auto the mode itself grants landing, which settles the route
// adr-2610240850193281 proposed for a grant the person sets: the facilitator's
// mode is one setting, and auto applies to everything it governs, so there is
// no separate grant (dcn-2612080928283552, P1). The landing gates still hold.
var (
	humanLandingAct  = "arming or merging a pull request, which waits for the person while the technical facilitator is not on auto: once your finished work passes the landing gates (the review receipts and a passing preflight), push its branch and open its pull request, then leave it unarmed: the person arms it (dcn-2612080932075101), and the away mode adds nothing to this"
	autoLandingGrant = "The technical facilitator is on auto, and auto grants landing your own finished work"
)

// autoLandingLine is the whole grant line under auto. It says that the guard
// and land judge the mode as origin's default branch holds it, while the line
// is chosen from the copy's last fetch (landing.AutoForSessions), so a stale
// local ref cannot promise an act the guard then refuses.
const autoLandingLine = " (dcn-2612080902430433): once it passes the landing gates (the review receipts and a passing preflight), push its branch, open its pull request, arm it and let it merge, and close your own pull request a merged change has superseded, without queuing it or asking. The facilitator's mode grants it, never the away mode. This line reads the mode from this copy's last fetch, while the guard and abcd land judge the mode as origin's default branch holds it: where they refuse a landing, their reading stands, so queue the step instead."

// QuestionRoute is how a question is routed while the person is away, one
// line each: the queue route and the person-only acts, then the decide route
// for every other question, then that nothing detects the act and the away
// mode grants nothing. A front door puts its own head line above it. auto is
// whether facilitator.mode resolves to auto for the repository, as the
// prompt hook's facilitator line reads it.
func QuestionRoute(auto bool) string {
	var b strings.Builder
	b.WriteString("Route the question by the act it asks about, not by its chip.\n")
	b.WriteString("Queue it with `abcd mode queue \"<step>\" --act <class>` (the act below, named as its class; required while facilitator.mode is auto, where a technical or product question is decided with `abcd decide` instead) for the person's return, and carry on with other work, when it asks about an act only the person may approve:\n")
	for _, a := range personOnlyActs {
		if auto {
			switch a {
			case closeApprovalAct, triageAct, handBackAct, settingsAct:
				continue
			case publishAct:
				a = autoPublishAct
			}
		}
		b.WriteString("- " + a + ";\n")
		if !auto && strings.HasPrefix(a, "a release sign-off") {
			b.WriteString("- " + humanLandingAct + ";\n")
		}
	}
	if auto {
		b.WriteString(autoLandingGrant + autoLandingLine + "\n")
		b.WriteString(autoJudgementGrant + autoJudgementLine + "\n")
		b.WriteString(autoAdvisoryLine + "\n")
	}
	b.WriteString("The --act classes, in the list's order: embargo-approve (the close), own-settings (settings and choices), ruleset (remote configuration), release-signoff, publish and outward (publishing, a visibility change, a comment or message), dependency, secret, browser, delete (a destructive act), money, decision-review, held-push (a push the person said waits, or a landing the guard refuses) and other-reserved (any other act a command page or a brief invariant names as the person's: the step's words name that page or invariant). While facilitator.mode is auto `abcd mode queue` refuses a step with no class, exit 2.\n")
	if auto {
		b.WriteString("Queue a matter too, never decide it: `--act asked-for` (the person asked to be asked) or `--act critical` (the step names the harm).\n")
	}
	b.WriteString("Decide every other question yourself, product and technical alike, and record it with `abcd decide \"<text>\" --no-rule-text` (in place of that flag, `--rule-text <path>` for each text on who approves or does an act that it changes, with `--rule-issue <iss-N>` for one it leaves as it was), with its grounds and how to reverse it; then carry on.\n")
	b.WriteString("Nothing detects the act for you: classify your own question from this list. The away mode grants no rights, so it never allows an act on the list.")
	return b.String()
}
