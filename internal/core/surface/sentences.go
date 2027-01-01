package surface

import (
	"sort"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// sentences.go — the sentence field of the surface manifest
// (itd-2609212113220149). One entry per visible command, keyed by the full
// command path a caller types, holding the one sentence every place the verb
// is listed renders: the parent's command list, the root's groups and agents
// block under `abcd --help --agent` (the plain help lists the phrase in
// phrases.go), the verb's own --help, and — for a top-level verb with a plugin page
// — the page's description, where a page may add its own "use when" clause
// after the sentence (pageUseWhen, internal/surface/cli). The front door (internal/surface/cli) sets each
// command's Short from here, the snapshot records it, and the generator writes
// the pages from it, so this table is the one place a sentence is worded.
//
// Every entry is the form ParseSentence checks: what the verb does, a colon,
// what it writes ("Writes nothing" when it writes nothing), a semicolon, and
// when it refuses, under docs/reference/writing-style.md, at most SentenceCap
// characters. "Refuses" names the case a caller most needs to know before the
// call; a verb whose only refusal is the usage error every verb has says so.
//
// A hidden command carries no entry: nothing lists it, so there is nothing to
// render. cobra's generated `help` and `completion` carry none either, because
// they are the framework's and exist only once the tree executes.
var sentences = map[string]string{
	"abcd": "Render the status board, or say what one record id is and its next move: " +
		"Writes nothing; refuses any other positional argument.",

	"abcd ahoy": "Detect abcd's install state and list its gaps, or report one mode a flag names: " +
		"Writes nothing; refuses any argument or two modes at once.",
	"abcd ahoy connect": "Verify a provider and configure it, or guide setup: " +
		"Writes " + abcdhome.Display() + "/ and the key's home, nothing guided; refuses no --model off a terminal.",
	"abcd ahoy credential": "List the credentials abcd reads, explain one, or verify and store it: " +
		"Writes the chosen home only with --home; refuses a value the adapter's call fails.",
	"abcd ahoy doctor": "Report every install gap, user-scope state included: " +
		"Writes nothing; refuses any argument.",
	"abcd ahoy install": "Apply the install gaps the detection finds: " +
		"Writes .abcd/, the name-guard hooks and the PATH entry, and installs a tool only on a yes; refuses a stale binary.",
	"abcd ahoy remote": "Apply abcd's GitHub settings baseline: " +
		"Writes nothing bare, only the settings, rulesets and their mirrors through apply; refuses an unknown sub-verb.",
	"abcd ahoy remote apply": "Apply every GitHub setting the remote audit finds differing: " +
		"Writes those settings, abcd's own rulesets and their mirrors; refuses an unconfirmed run.",
	"abcd ahoy uninstall": "Remove abcd from this repository, leaving .abcd/ in place: " +
		"Writes the removal of the marker block, PATH copy, and provenance record; refuses any argument.",
	"abcd ahoy shared-folder": "Say what the shared folder is for, or choose it so a stop can cross accounts: " +
		"Writes the choice given a folder; refuses no terminal or an unsafe folder.",
	"abcd ahoy worktree": "List this repository's worktrees and its lane in the worktree store: " +
		"Writes nothing; refuses a store it cannot trust or a directory outside a checkout.",
	"abcd ahoy worktree add": "Add a worktree in this repository's lane of the worktree store: " +
		"Writes the worktree, its start record and its local tier; refuses a taken or reserved name.",
	"abcd ahoy worktree list": "List this repository's worktrees and its lane, or every lane with --all: " +
		"Writes nothing; refuses a store it cannot trust, or outside a checkout without --all.",
	"abcd ahoy worktree prune": "Reclaim this lane's merged, clean worktrees and trim the Go cache: " +
		"Writes the notes archive and removes both; refuses with no dry run or an untrusted store.",
	"abcd ahoy worktree trim-cache": "Delete the Go build cache's oldest entries down to its size limit: " +
		"Writes its answer for the next lane; refuses a cache it cannot prove is Go's.",

	"abcd banlist": "Count both banned-names layers' entries, keys only: " +
		"Writes nothing; refuses an unknown word without echoing it.",
	"abcd banlist add": "Add one banned-name entry to the layer a flag names: " +
		"Writes that layer's store; refuses without exactly one of --private or --public.",
	"abcd banlist list": "Render the banned-names layers, private entries by key only: " +
		"Writes nothing; refuses --private and --public together.",
	"abcd banlist migrate": "Key a legacy private store in place, every line matching what it matched: " +
		"Writes the private store; refuses when no private store exists.",
	"abcd banlist remove": "Remove one banned-name entry from the layer a flag names: " +
		"Writes that layer's store; refuses a public entry curated by hand.",

	"abcd build": "Start the loop that takes one READY intent to delivered: " +
		"Writes the run's state and its reservation; refuses an open question, a hold or a peer holding it.",
	"abcd build next": "Pick the readiest planned intent and start its run: " +
		"Writes the run's state and the reason as the lane's first commit; refuses when nothing passes the checks.",

	"abcd capture": "File an issue from quoted text, or render the ledger's status bare: " +
		"Writes one record, open or resolved; refuses a missing --remedy, a lone word or no checkout.",
	"abcd capture admit": "Admit one widening proposal into its run's candidate set: " +
		"Writes its accepted disposition and an adm-N record; refuses before a committed comparative run.",
	"abcd capture defer": "Carry an open major or critical issue past one release cut: " +
		"Writes deferred_after and deferral_reason; refuses a minor or nitpick issue, or an empty reason.",
	"abcd capture disposition": "Answer one reading item with a disposition record: " +
		"Writes the record keyed to the item; refuses a second answer without --supersedes.",
	"abcd capture link": "Add or remove blocked_by edges on an issue: " +
		"Writes the issue's blocked_by list; refuses an id the ledger does not hold.",
	"abcd capture list": "List the issues in one status folder or all three: " +
		"Writes nothing; refuses when no status flag is given.",
	"abcd capture mentions": "List open issues that default-branch history names with no resolution behind them: " +
		"Writes nothing; refuses outside a git checkout.",
	"abcd capture owed": "List, put or settle the findings owed a capture: " +
		"Writes only the findings list under " + abcdhome.Display() + "/; refuses an act the entry's kind does not take.",
	"abcd capture migrate": "Rewrite retired promote back-links as related_intents and related_issues: " +
		"Writes the records only with --apply, after its report; refuses outside a checkout.",
	"abcd capture remedy": "Write or replace the fix an open issue proposes: " +
		"Writes the issue's remedy; refuses an empty text, the automatic filers' value or an issue that is not open.",
	"abcd capture reported": "Add an outside report's address to an open issue: " +
		"Writes the issue's reported_in; refuses an address outside origin's repository or an issue that is not open.",
	"abcd capture promote": "Graduate an issue or an accepted reading item into an intent draft: " +
		"Writes the draft and both back-links; refuses a promoted issue or an unaccepted item.",
	"abcd capture reframe": "Record a reframe a reading occasioned: " +
		"Writes one rfm-N fingerprinting the frame before and after; refuses an uncommitted occasion or frame edit without --open.",
	"abcd capture resolve": "Move an open issue to resolved/, naming what fixed it: " +
		"Writes the moved record; refuses with no --impact or fresh dry run, or an id this ledger lacks.",
	"abcd capture surprise": "Record one surprise a reading item, admission or disposition occasioned: " +
		"Writes one srp-N record; refuses an unresolved occasion or a text below the floor.",
	"abcd capture wontfix": "Move an open issue to wontfix/ with the reason it is not acted on: " +
		"Writes the moved record; refuses with no fresh dry run, or an id this ledger lacks.",

	"abcd checklist": "Count this working copy's checklist items by state, rows with --list: " +
		"Writes nothing; refuses outside a git checkout.",
	"abcd checklist add": "Add an item under a new stable id: " +
		"Writes the list, its last-good copy and checklist.dropped-heads.json; refuses a schema violation or a secret.",
	"abcd checklist render": "Print the checklist as one block of text, open items first: " +
		"Writes nothing; refuses outside a git checkout.",
	"abcd checklist set": "Change an item's state or owner refs by its id: " +
		"Writes the list, its last-good copy and checklist.dropped-heads.json; refuses an unknown id, state or ref.",
	"abcd checklist show": "Show one checklist item, every field, by its id: " +
		"Writes nothing; refuses an id the checklist does not hold.",

	"abcd decide": "Record a decision, list them bare, or mint an ADR with --adr: " +
		"Writes one decision record or one proposed ADR; refuses a text with nothing slug-able.",
	"abcd decide accept": "Accept a proposed ADR, stamping who accepted it and when: " +
		"Writes its status and the stamp; refuses a record that is not proposed.",

	"abcd disembark": "Pack a repository into a lifeboat, probing and planning first: " +
		"Writes nothing in the source, only inside the lifeboat; refuses an unknown sub-verb.",
	"abcd disembark coverage": "Aggregate saved probe reports into the section-by-repository coverage table: " +
		"Writes nothing; refuses a file that is not a probe report.",
	"abcd disembark graveyard": "Validate host-produced lesson JSON against a packed lifeboat: " +
		"Writes the lessons that cite their evidence; refuses without --lessons-json.",
	"abcd disembark pack": "Pack a lifeboat from a repository into a destination directory: " +
		"Writes the destination only; refuses to remove later work unasked, or with no secret scanner.",
	"abcd disembark plan": "Show the file set a pack would write: " +
		"Writes nothing; refuses a repository path that is not a directory.",
	"abcd disembark press-release": "Compose a lifeboat's press release, or validate the host's: " +
		"Writes the press-release files in the lifeboat; refuses a host draft citing nothing resolvable.",
	"abcd disembark principles": "Distil a lifeboat's principles from its ADRs, or validate the host's: " +
		"Writes the principles files in the lifeboat; refuses a directory that is not a lifeboat.",
	"abcd disembark probe": "Report which brief sections a lifeboat could ground from a repository: " +
		"Writes nothing; refuses a repository path that is not a directory.",
	"abcd disembark review": "Review a packed lifeboat against its source repository, or validate the host's verdict: " +
		"Writes the review in the lifeboat; refuses an unregistered verdict.",

	"abcd docs": "Keep the citation baseline `abcd lint docs` enforces, and judge the brief against the binary: " +
		"Writes nothing bare; refuses an unknown sub-verb.",
	"abcd docs cite": "Keep the citation baseline the docs lint enforces offline: " +
		"Writes nothing bare, and only that baseline; refuses an unknown sub-verb.",
	"abcd docs cite confirm": "Record that a person verified a cited URL the fetcher could not read: " +
		"Writes a dated manual entry in the baseline; refuses a URL the docs do not cite.",
	"abcd docs cite refresh": "Fetch every cited URL once, the one documentation verb that reaches the network: " +
		"Writes the citation baseline; refuses an unreadable docs-lint configuration.",
	"abcd docs fidelity": "Judge the brief against every shipped surface and the saved docs review: " +
		"Writes drafted edits only with --apply; refuses a surface no chapter names.",
	"abcd docs fidelity record": "Save a docs review's verdict as the receipt for HEAD: " +
		"Writes the receipt in the local tier; refuses a verdict naming no judge.",

	"abcd drain": "Fix the issues needing no decision, one lane at a time, and hand the rest back: " +
		"Writes its state and a hand-back line; refuses without the rule's record.",

	"abcd embark": "Unpack a verified lifeboat into a target repository, probing first: " +
		"Writes only its record families and marker block; refuses the whole write on any conflict.",
	"abcd embark from": "Unpack a lifeboat's record families into a target repository: " +
		"Writes those families and the marker block; refuses the whole write on any conflict.",
	"abcd embark lessons": "Rank a lifeboat's retrospective lessons against the new voyage's brief: " +
		"Writes only shadow pairs to the lab home; refuses a lifeboat that fails its manifest.",
	"abcd embark probe": "Report what a lifeboat would write into a target, coverage blanks first: " +
		"Writes nothing; refuses a lifeboat whose manifest does not verify.",

	"abcd explain": "Print how to call one command, an input's shape, or what a refusal code means: " +
		"Writes nothing; refuses a command path or a code the binary does not have.",

	"abcd guard": "Judge a command, fetching origin for merges or settings: " +
		"Writes branch records, a question's mode, a sub-agent's facts; refuses a hazard or unknown sub-verb.",
	"abcd guard check": "Judge one shell command against the hazard registry: " +
		"Writes only a fetch, for a merge or setting; refuses with exit 1 on a hazard, exit 2 when it cannot judge.",
	"abcd guard probe": "Run shell lines in a sandbox to see what they do: " +
		"Writes only new temporary folders; refuses a delete, a hazard, or where no sandbox is proven.",
	"abcd guard question": "Check a draft question as the hook will judge it: " +
		"Writes nothing; refuses an unreadable draft, a store it cannot read, and any finding.",
	"abcd guard settings": "Say whether an agent may commit the change to .abcd/config.json: " +
		"Writes no file, only a fetch; refuses with exit 3 a loosening, or any change off auto.",
	"abcd guard approve": "Answer a headless agent's permission prompts over MCP: " +
		"Writes nothing; refuses every prompt but a shell command the guard reads whole and clears.",
	"abcd guard allow": "Let one exact unproven delete through the hook, once: " +
		"Writes one allow record in your home folder; refuses without --once, and when an agent runs it.",
	"abcd guard hook": "Judge a tool use, fetching origin for merges or settings: " +
		"Writes branch records, modes, facts, an allow's removal; refuses a hazard, bad question or held write.",

	"abcd history": "Keep session transcripts in the user-level store and read them back: " +
		"Writes nothing bare, and redacts each one it stores; refuses an unknown sub-verb.",
	"abcd history capture": "Redact and store a session transcript, or a whole session with --all: " +
		"Writes one record per transcript; refuses stdin or --all without --session.",
	"abcd history discard": "Delete one staged or quarantined raw transcript for good: " +
		"Writes the deletion; refuses without --yes or a fresh dry run.",
	"abcd history drain": "Redact and store every transcript staged for this repository: " +
		"Writes the records into the store; refuses outside a git checkout.",
	"abcd history ingest": "Redact and store transcripts already on disk into a named repository: " +
		"Writes that repository's store; refuses without --into.",
	"abcd history list": "List this repository's stored transcripts, newest first: " +
		"Writes only a missing store and a legacy corpus moved into it; refuses outside a git checkout.",
	"abcd history migrate": "Repair records filed under a composite session id: " +
		"Writes a missing store, and the repaired records only with --apply; refuses outside a git checkout.",
	"abcd history reconstruct": "Render one session and its sub-agents as one artefact plus telemetry: " +
		"Writes both files into --out; refuses an --out that is not an existing directory.",
	"abcd history resweep": "Re-mask the home path in records abcd's local stores hold: " +
		"Writes the rewritten files only with --apply; refuses --dry-run with --apply.",
	"abcd history separation": "Report whether a retained transcript held both a reading and one run's ledger: " +
		"Writes a missing store or a legacy corpus move; refuses outside a git checkout.",
	"abcd history show": "Show one stored transcript's metadata and redacted body: " +
		"Writes only a missing store and a legacy corpus moved into it; refuses an id the store does not hold.",
	"abcd history staged": "List the ended transcripts not yet redacted into the store: " +
		"Writes only a missing store and a legacy corpus moved into it; refuses outside a git checkout.",

	"abcd ideate": "Judge an idea through the host-run admission gauntlet: " +
		"Writes nothing bare, and one verdict record, private or public; refuses an unknown sub-verb.",
	"abcd ideate record": "Validate a host-composed gauntlet verdict: " +
		"Writes the dated record, private unless --public; refuses without an idea slug or --verdict-json.",

	"abcd identity": "Record the identity block and propose drift corrections: " +
		"Writes nothing bare, only the block and its pointer; refuses an unknown sub-verb.",
	"abcd identity init": "Record this repository's identity block and the pointer to it: " +
		"Writes the block and the pointer; refuses without --title and --tagline when no block exists.",
	"abcd identity render": "Print the correction for every drifted surface as a unified diff: " +
		"Writes nothing; refuses a repository that records no identity block.",

	"abcd implement": "Share one autonomous run between sessions and drive the implement loop: " +
		"Writes nothing bare, only the run state its sub-verbs name; refuses an unknown sub-verb.",
	"abcd implement check": "Ask whether this session may take a stage before taking it: " +
		"Writes a run-log line only on a refusal; refuses a stage the second session's bounds forbid.",
	"abcd implement claim": "Claim a record for this session before opening its lane: " +
		"Writes the claim and a run-log line; refuses a record another session holds.",
	"abcd implement join": "Join the run with a stated role: " +
		"Writes the session's record and a session_open line; refuses the other role on a resume.",
	"abcd implement leave": "Leave the run, releasing every claim this session holds: " +
		"Writes the releases and a session_close line; refuses without --session.",
	"abcd implement heartbeat": "Renew the run's reservations, report its pull requests and disk, say what changed: " +
		"Writes renewals and its state file; refuses an operand naming no branch.",
	"abcd implement load": "Check the load before abcd's tests start, or wait for capacity: " +
		"Writes a run-log event, the wait's hold and reservation renewals; refuses an unknown --site.",
	"abcd implement load limit": "List the load gate's limits, or move one at run time the safer way: " +
		"Writes only the run state; refuses a value past the person's own and any choice.",
	"abcd implement log": "Append one of the run's events to today's run log: " +
		"Writes one line; refuses the claim, window, session, load and outage events their own verbs write.",
	"abcd implement mode": "Open a window by logging its division mode: " +
		"Writes a window_mode line; refuses any session but the first.",
	"abcd implement outage": "Render the run's shared lost connection and when its next probe is due: " +
		"Writes nothing; refuses any argument.",
	"abcd implement outage ack": "Acknowledge the notification an outage's give-up raised: " +
		"Writes the outage record; refuses when no notification is pending.",
	"abcd implement outage clear": "Close the run's outage by hand, with the reason: " +
		"Writes an outage_end and an intervention line; refuses without --reason.",
	"abcd implement outage probe": "Run the shared outage probe when it is due: " +
		"Writes the probe's result and its run-log lines; refuses a run that gave up.",
	"abcd implement outage record": "Report a lost network or model-service connection: " +
		"Writes the outage record and, opening it, an outage_start line; refuses an unknown service or kind.",
	"abcd implement receipt": "Hand back the receipt an agent stage of a loop run awaits: " +
		"Writes the run's state when the receipt verifies; refuses a receipt that does not verify.",
	"abcd implement record": "Render a loop run's record and capture its transcripts: " +
		"Writes only with --transcript; refuses it on a run in progress.",
	"abcd implement release": "Release this session's claim on a record: " +
		"Writes the release and a claim_released line; refuses a claim another session holds.",
	"abcd implement report": "Derive the comparison of the division modes from the run log: " +
		"Writes nothing; refuses --date and --log together.",
	"abcd implement adopt": "Adopt a pull request opened outside the loop as a lane's landing: " +
		"Writes the run's state and a record line; refuses one not carrying the lane's work.",
	"abcd implement widen": "Widen a lane's hold to a path before it is edited: " +
		"Writes the reservation and a run record line; refuses another copy's live hold, with exit 3.",
	"abcd implement status": "Render the implement loop's runs in this checkout, lane by lane: " +
		"Writes a due renewal to origin, its outcome to the run record; refuses a --run naming no run.",
	"abcd implement stop": "Stop the unattended runs of each account that chose this folder, or lift it: " +
		"Writes the stop file; refuses no terminal, and a file no run would honour.",
	"abcd implement resume": "List every unfinished run on the machine, or take one over: " +
		"Writes nothing bare; refuses a take-over while a stop holds or another driver is alive.",
	"abcd implement step": "Perform the next stage of an implement loop run's lane and exit: " +
		"Writes the run's state and the lane's stages; refuses a push with no preflight receipt.",

	"abcd dashboard": "Report whether the dashboard runs, where, and the devices that opened it: " +
		"Writes nothing; refuses any argument.",
	"abcd dashboard start": "Start the dashboard on this computer's own Tailscale addresses: " +
		"Writes its run file under " + abcdhome.Display() + "/; refuses when Tailscale is not running.",
	"abcd dashboard status": "Report whether the dashboard runs, where, and the devices that opened it: " +
		"Writes nothing; refuses any argument.",
	"abcd dashboard stop": "Stop the dashboard after checking its process is the one start launched: " +
		"Writes the run file's removal; refuses when another start or stop holds the lock.",

	"abcd session": "Set up live brief sessions, start one here, or run, deploy or write the team's relay and page: " +
		"Writes nothing bare; refuses an unknown sub-verb.",
	"abcd session blueprint": "Write the team relay's Render blueprint and Dockerfile, pinned to a release: " +
		"Writes render.yaml and .abcd/relay/; refuses an edited file or no GitHub origin.",
	"abcd session page": "Write the brief session's static page and its editor bundle into a directory: " +
		"Writes only the page's six files; refuses a directory holding anything else.",
	"abcd session setup": "Set up live brief sessions with the team's own GitHub sign-in app: " +
		"Writes its client id, the answer and the blueprint; refuses no GitHub origin or no answer.",
	"abcd session start": "Start a live brief session on this computer, over your tailnet: " +
		"Writes only an answer it asks; refuses no recorded GitHub App, no Tailscale or no GitHub origin.",
	"abcd session serve": "Run the brief session relay in the foreground, on loopback by default: " +
		"Writes nothing; refuses a bad --listen, or no repository to serve beyond loopback.",

	"abcd inbox": "List the reports managed repositories filed back to abcd, newest first: " +
		"Writes nothing; refuses any argument.",
	"abcd inbox promote": "File one report as a capture in abcd's own ledger: " +
		"Writes the capture and marks the report promoted; refuses outside abcd's own checkout.",
	"abcd inbox show": "Render one report whole: " +
		"Writes nothing; refuses an id the inbox does not hold.",

	"abcd intent": "File a draft intent from quoted text, or render the intent store's status bare: " +
		"Writes the draft into drafts/; refuses a lone word.",
	"abcd intent audit": "List or drain owed fidelity reviews, emit an intent's request, or check issue drift: " +
		"Writes an OWED stub only for --owed or an id; refuses an unshipped intent.",
	"abcd intent audit ingest": "Ingest an intent-audit verdict into the shipped intent: " +
		"Writes its Audit Notes; refuses without --verdict-json.",
	"abcd intent condition": "Read or disposition a shipped intent's scope conditions: " +
		"Writes a dated condition block; refuses an unresolved occasion or thin grounds.",
	"abcd intent consistency": "Emit the consistency request over the brief and every intent, or one intent against them: " +
		"Writes the request locally; refuses a superseded intent.",
	"abcd intent consistency ingest": "Ingest consistency findings as a dated review and a capture per finding: " +
		"Writes the report and the ledger records; refuses without --findings-json.",
	"abcd intent edge": "Add or remove an intent's blocked_by and builds_on edges: " +
		"Writes the two lists in place; refuses an id no intent store holds.",
	"abcd intent hold": "Hold a draft or planned intent so that planning refuses it: " +
		"Writes the held line with its reason; refuses without --reason.",
	"abcd intent link": "Link a planned intent to an existing spec: " +
		"Writes the intent's spec_id; refuses an intent that is not planned.",
	"abcd intent plan": "Plan a draft, or several as a named bundle, or stamp a planned one's conditions: " +
		"Writes the intents and their spec; refuses a held intent or a bundle's blocker.",
	"abcd intent interview": "Run an intent's planning interview in a plain Terminal on your own route: " +
		"Writes the answers record and the role's edits; refuses with no route of yours.",
	"abcd intent prepass": "Print a draft's pre-pass input, or write its planning brief from the host's findings: " +
		"Writes only the brief; refuses a record not on drafts/.",
	"abcd intent reclassify": "Change an intent's kind, or retire it as superseded by a named successor: " +
		"Writes the record and its successor together; refuses a shipped intent's kind change.",
	"abcd intent ready": "Report whether an intent is ready to implement, exiting 1 when not: " +
		"Writes its grounds only with --grounds; refuses malformed grounds.",
	"abcd intent target": "Name the release a planned intent must land by: " +
		"Writes its target_release line; refuses a draft, a shipped intent, or a value not vX.Y.Z or next.",
	"abcd intent unhold": "Lift an intent's hold: " +
		"Writes the removal of its held line; refuses a record not held.",

	"abcd embargo": "Keep private advisories off the public ledger, counting those ready to publish: " +
		"Writes nothing bare, only the embargo store; refuses an unknown sub-verb.",
	"abcd embargo check": "Check a commit range or texts for what would disclose an advisory under embargo: " +
		"Writes nothing; refuses on each id, reserved CVE id, title or store path found.",
	"abcd embargo close": "Show an advisory's closing text and digest, or close it on GitHub with it: " +
		"Writes GitHub and the store only with --approve; refuses a digest for other text.",
	"abcd embargo fixed": "Record the commits that fix an advisory under embargo: " +
		"Writes only the embargo store; refuses a commit id that is not a commit of this repository.",
	"abcd embargo queue": "Queue each ready advisory's publish step for the person's return: " +
		"Writes only the away queue, each step once; refuses while the person is not away.",
	"abcd embargo intake": "Take this repository's private advisories into private records in the embargo store: " +
		"Writes only the embargo store; refuses a remote that is not on GitHub.",
	"abcd embargo publish": "Show the publication plan with computed patched versions, or publish it: " +
		"Writes GitHub and the store only with --approve; refuses a digest for another plan.",
	"abcd embargo triage": "Record a verdict on a private advisory, drafting a closing verdict's text: " +
		"Writes the embargo store; refuses an unknown verdict, no reason, or no fresh dry run.",

	"abcd experiment": "Start a model comparison on a typed y, or read one with report: " +
		"Writes a lab and its results; refuses an agent's session, no terminal and no check to score by.",
	"abcd experiment report": "Print what a recorded model run found, the latest when none is named: " +
		"Writes nothing; refuses a run this repository's labs do not hold.",
	"abcd experiment resume": "Go on with a stopped model run, on a typed y: " +
		"Writes the run's copies and results; refuses an agent's session, no terminal and a finished run.",

	"abcd lab": "Count this repository's labs by what moves each on, rows with --list: " +
		"Writes nothing; refuses outside a git checkout.",
	"abcd lab harvest": "Assemble a lab's harvest with its capture candidates: " +
		"Writes harvest/harvest.md; refuses a finding its probe records cannot back, or a hand-written harvest.",
	"abcd lab matrix": "Show a model matrix run's plan, or record the consented run and hand off its copies: " +
		"Writes only with --approve; refuses a metered run with no cap.",
	"abcd lab matrix report": "Print a recorded matrix run's report, its limitations and suggested improvements: " +
		"Writes nothing; refuses a run the lab never recorded.",
	"abcd lab matrix rerun": "Plan a re-run of a recorded matrix run, or record the re-run its digest consents to: " +
		"Writes only with --approve; refuses a run of another frozen commit.",
	"abcd lab matrix copy": "Show a matrix copy's hand-off, or hand a host cell's copy back as its trial: " +
		"Writes only with --receipt; refuses a runner cell's copy.",
	"abcd lab matrix launch": "Launch a run's waiting copies through their cells' runners, each in its clone: " +
		"Writes each copy's trial; refuses a host cell's copy or a run being launched.",
	"abcd lab matrix review": "Draw a code task's blinded reviewer requests, or record the reviewers' answers: " +
		"Writes the requests once; refuses an answer that does not validate.",
	"abcd lab matrix judge": "Draw a writing or check task's judging packet, or record its verdicts: " +
		"Writes the packet once; refuses a verdict file that does not validate.",
	"abcd lab mint": "Mint a lab for one question, with a standalone snapshot at the pin: " +
		"Writes only under the lab store; refuses a multi-line question or a pin naming no commit.",
	"abcd lab preflight": "Run a lab's harness-isolation and dual-binary checks: " +
		"Writes the preflight artefact, and a finding and halt on a failure; refuses an unknown lab.",
	"abcd lab record": "Scaffold one probe record naming the artefact it observes: " +
		"Writes the probe's files under state/probes/; refuses a halted lab or a probe already recorded.",
	"abcd lab sweep": "Sweep a lab's documents for every retracted pattern: " +
		"Writes the sweep artefact, and a finding and halt on an unapplied correction; refuses an unknown lab.",

	"abcd launch": "Preview the release cut, the launch bundle, its secret scan and the gates: " +
		"Writes its pre-flight report and timing to the local tier; refuses without --dry-run.",
	"abcd launch archive": "Render the release's plugin archive: " +
		"Writes the archive into --out; refuses a dirty tree without --verify, and exits 1 when --verify finds it unpinned.",
	"abcd launch pin": "Move the marketplace entry to a published release archive: " +
		"Writes the catalog and surface snapshot; refuses an archive not yet served or failing its checksum.",
	"abcd launch manifests": "Check the release manifests agree on the version, or carry none on a dev tree: " +
		"Writes nothing; refuses with exit 1 on drift and exit 2 on an unreadable input.",
	"abcd launch receipts": "Run the release job's receipt gate locally, or carry receipts to HEAD: " +
		"Writes only what --carry moves; refuses with exit 1 where the release job would.",
	"abcd launch receipts write": "Write each required gate's receipt for the roll from its reviewer's return: " +
		"Writes one receipt per gate; refuses with exit 1 where the release gate would.",
	"abcd launch reland": "Reland a bot's dependency bump as your own commit, or list those waiting: " +
		"Writes one local branch, pushing nothing; refuses a bump outside the bound.",
	"abcd launch scaffold": "Scaffold the release gate, asking GitHub for the default branch: " +
		"Writes workflows and runbook; refuses an undeclared kind, or an edited file without --confirm.",
	"abcd launch ship": "Cut a release, deriving its version and records from what shipped: " +
		"Writes the CHANGELOG heading and RELEASE.md, not the catalog; refuses a cut its gates stop.",

	"abcd library": "Render the sources corpus and the checkout's memory store, read-only: " +
		"Writes nothing; refuses only when neither store can be read.",
	"abcd library add": "Register a source in its class folder, with its entry and text: " +
		"Writes the corpus and commits it, asking its class at a terminal; refuses off one with no class.",
	"abcd library ask": "Query memory and synthesise a cited answer: " +
		"Writes a memory page only with --file-back; refuses outside a git checkout.",
	"abcd library cite-check": "Scan text for confidential sources and report each hit by key only: " +
		"Writes nothing; refuses without a corpus, and exits 1 on a hit.",
	"abcd library declassify": "Move a published confidential source to public/ in one visible commit: " +
		"Writes the corpus and commits it; refuses a key that is not confidential.",
	"abcd library ingest": "Distil a local file or an https source into cited memory pages: " +
		"Writes the pages; refuses a URL that is not https.",
	"abcd library init": "Create an empty sources corpus, a git repository with no remote: " +
		"Writes the corpus in one commit; refuses an existing corpus or one inside another working tree.",
	"abcd library ledger": "Append an influence line to this repository's ledger, or flip one to cited: " +
		"Writes one ledger line; refuses a flip for a source that is not public and citable.",
	"abcd library lint": "Health-check the whole memory store: " +
		"Writes a lint report; refuses a store with a blocker finding.",
	"abcd library sync-banlist": "Project confidential titles and aliases into the private banlist: " +
		"Writes the store's generated block; refuses a corpus whose folders and entries disagree.",

	"abcd lint": "Check this repository against the conventions, every target but outbound: " +
		"Writes nothing; refuses with exit 2 on an error finding and exit 1 on warnings alone.",
	"abcd lint docs": "Lint the docs for change-narration, broken links, citations, and stray root markdown: " +
		"Writes nothing; refuses a tree with a blocker finding.",
	"abcd lint identity": "Show this repository's identity block and every surface held to it: " +
		"Writes nothing; refuses a repository that records no identity block.",
	"abcd lint outbound": "Judge one outbound text against the session-URL, tool-footer and quoted-person policy: " +
		"Writes nothing; refuses a text carrying any of the three with exit 1.",
	"abcd lint site": "Gate the built website, rendering it first when absent: " +
		"Writes only inside the output directory; refuses a site failing any gate with exit 1.",

	"abcd memory": "Count the memory notes in both layers and name any layer it cannot read: " +
		"Writes nothing; refuses an unknown sub-verb.",
	"abcd memory add": "Write one memory note, its body read from stdin: " +
		"Writes " + abcdhome.Display("memory.json") + " only; refuses a secret, a network address or a private name.",
	"abcd memory list": "List every memory note with its body, recall words, stamps and reach: " +
		"Writes nothing; refuses any argument.",
	"abcd memory remove": "Remove one personal memory note, whoever wrote it: " +
		"Writes " + abcdhome.Display("memory.json") + " only; refuses a note in the project's file.",

	"abcd mode": "Print or set whose answer the agent loop is waiting on: " +
		"Writes the state only when setting it; refuses an unknown state or a checkout with no local tier.",
	"abcd mode autonomous": "Record that the person is away and sessions work on, until a time or open-ended: " +
		"Writes the away record; refuses an end already past or past seven days.",
	"abcd mode back": "End the away mode, printing what was queued and recorded one line each: " +
		"Writes its ending whatever the record's or lock's state; refuses outside a git checkout.",
	"abcd mode queue": "Queue a step for the person's return, or list the queue bare: " +
		"Writes nothing bare, only the away record; refuses with no away record, or on auto no --act.",

	"abcd peers": "List what peers hold that this checkout lacks, and the reservations: " +
		"Writes the fetched reservations, re-arms withdrawn merges; refuses outside a git checkout.",

	"abcd status": "List everyone's announcements, reservations and releases being cut: " +
		"Writes the fetched status branches and reservations; refuses outside a git checkout.",

	"abcd start": "Start a session on abcd alone, making its separate login where none exists: " +
		"Writes that profile once, a copy of abcd, a ledger entry; refuses off a terminal.",

	"abcd needs": "Read the repository's tool list and what this computer registered or waived for it: " +
		"Writes nothing bare; refuses a list or registrations file it cannot read.",
	"abcd needs add": "Put a tool on the repository's list, with why it is needed: " +
		"Writes the list, and a typed path's registration; refuses no terminal or an entry off its grammar.",
	"abcd needs register": "Record where a tool lives on this computer, with its fingerprint: " +
		"Writes the registrations file on a yes; refuses no terminal, and a copy the judge refuses.",
	"abcd needs waive": "Pass a tool for this repository on this computer: " +
		"Writes the registrations file; refuses no terminal or a shallow checkout.",

	"abcd sweep": "List the worktrees, branches, reservations and reports left lying around, or clear the spent: " +
		"Writes a fetch and receipt bare; refuses --apply with no dry run.",

	"abcd landings": "List how each change landed on the default branch and what admitted it: " +
		"Writes only its forge cache in the local tier; refuses no default branch or no range.",

	"abcd announce": "Post a fixed-form announcement on the shared remote: " +
		"Writes one commit to your status branch; refuses free text, a record not yet public and an embargoed one.",

	"abcd agents": "List the agents abcd started for this session and add them up: " +
		"Writes nothing; refuses when launches are on record and no session or scope says whose.",

	"abcd agents held": "Name each sub-agent tool call waiting on a person, or watch for one: " +
		"Writes nothing; refuses without --session-dir, and exits 1 when a call is held.",

	"abcd land": "Push a branch whose preflight passed and queue its pull request: " +
		"Writes a push to origin and arms a merge; refuses the default branch or a dirty tree.",

	"abcd land review": "Have the branch reviewed, or write the folder a reviewer reads: " +
		"Writes a return or a new folder; refuses the default branch, a dirty tree or oversize material.",

	"abcd reserve": "Reserve an issue, intent or release on the shared remote, or release it: " +
		"Writes one commit to its origin branch; refuses what someone else holds, with exit 3.",

	"abcd reading": "Render the cold-reading assembler's state: " +
		"Writes nothing; refuses any argument.",
	"abcd reading assemble": "Assemble one reading's input and its hashed manifest at one position: " +
		"Writes both artefacts; refuses a target that is not HEAD or a commit sha.",
	"abcd reading ingest": "Validate the JSON one cold reading returned: " +
		"Writes its reading records; refuses output the position's licence does not allow.",

	"abcd reflect": "Render the seed a cut release's retrospective interview opens from: " +
		"Writes nothing; refuses a release that shipped no intent, or an intent id.",
	"abcd reflect interview": "Run a cut release's retrospective interview in a plain Terminal on your own route: " +
		"Writes the answers record and README; refuses with no route of yours.",
	"abcd reflect write": "Write a cut release's retrospective from the interview's answers: " +
		"Writes its README once; refuses a thin answer or unconfirmed unshipped work.",

	"abcd report": "File a defect report or an enhancement proposal about abcd: " +
		"Writes it into your account's inbox; refuses a malformed field or a filesystem path.",

	"abcd rules": "Render the active rule set, or the one domain named: " +
		"Writes nothing; refuses an unknown domain.",

	"abcd scribe": "Assemble a ledger scribe's context and ingest what it transcribed: " +
		"Writes nothing bare; refuses an unknown sub-verb.",
	"abcd scribe assemble": "Build a scribe session's context from the ledger and supplied dispositions: " +
		"Writes it and a hashed manifest; refuses an uningested run or a symlinked ledger.",
	"abcd scribe ingest": "Validate a scribe's output against the supplied dispositions: " +
		"Writes what it transcribed through the capture verbs; refuses anything the scribe authored.",

	"abcd site": "Report what the website declares and what was built: " +
		"Writes nothing; refuses any argument.",
	"abcd site build": "Render the website into the output directory: " +
		"Writes there, plus a missing label into site-src/ui.json; refuses a non-empty directory it did not write.",
	"abcd site setup": "Take the website from this checkout to a live address: " +
		"Writes its files, and the forge and host changes once confirmed; refuses a folder abcd does not manage.",

	"abcd spec": "Render the spec store's status: " +
		"Writes nothing; refuses outside a git checkout.",
	"abcd spec close": "Close a spec, and ship its intent when no open spec names it: " +
		"Writes the moves to closed/ and shipped/; refuses with no fresh dry run or no impact to ship.",

	"abcd statusline": "Render abcd's status-line row from the host's payload on stdin: " +
		"Writes only the session's fill file; never refuses.",

	"abcd update": "Swap the PATH-installed binary for a verified release, or with --check only compare: " +
		"Writes the swapped binary; refuses a binary it cannot prove is abcd's.",
	"abcd update news": "Say what changed since the update, and offer the setup that waits: " +
		"Writes only an answer or --seen, to " + abcdhome.Display() + "/; refuses --answer with --full or --seen.",
}

// SentenceFor returns the sentence the manifest declares for the command at
// path ("abcd capture list"), and whether it declares one.
func SentenceFor(path string) (string, bool) {
	s, ok := sentences[path]
	return s, ok
}

// SentencePaths returns every command path the manifest declares a sentence
// for, sorted.
func SentencePaths() []string {
	out := make([]string, 0, len(sentences))
	for p := range sentences {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
