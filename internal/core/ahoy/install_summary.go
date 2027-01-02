package ahoy

import (
	"slices"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// SummaryItem explains one thing an install reports, for the person who ran it
// rather than for abcd's implementers (iss-164): what it is, why it matters for
// their work, and what, if anything, they should do. Refs names the exact
// entries of the result it explains (write paths, category names, step ids), so
// the plain words and the precise record can always be matched up.
type SummaryItem struct {
	What   string   `json:"what"`
	Why    string   `json:"why"`
	Action string   `json:"action"`
	Refs   []string `json:"refs,omitempty"`
}

// writeKind says what one write of the install is, in the terms the summary
// explains it in. Every write carries one (applyCtx.note takes it), so no write
// reaches the person as a bare path.
type writeKind string

const (
	writeSettings                writeKind = "settings"
	writeSetupRecord             writeKind = "setup-record"
	writeGitignore               writeKind = "gitignore"
	writeGitignoreOpened         writeKind = "gitignore-opened"
	writeLocalTier               writeKind = "local-tier"
	writeRecordTiers             writeKind = "record-tiers"
	writeDecisionsFolder         writeKind = "decisions-folder"
	writeDevelopmentReadme       writeKind = "development-readme"
	writeNameGuard               writeKind = "name-guard"
	writePrivateNames            writeKind = "private-names"
	writeDocsCheck               writeKind = "docs-check"
	writeAttributionHook         writeKind = "attribution-hook"
	writeOutboundHook            writeKind = "outbound-hook"
	writeOutboundForge           writeKind = "outbound-forge"
	writeOutboundBinary          writeKind = "outbound-binary"
	writeOutboundShim            writeKind = "outbound-shim"
	writeOutboundChain           writeKind = "outbound-chain"
	writeSessionStore            writeKind = "session-store"
	writeConventionsBlock        writeKind = "conventions-block"
	writeConventionsBlockRemoved writeKind = "conventions-block-removed"
	writeCommandEntry            writeKind = "command-entry"
	writeStatusLine              writeKind = "status-line"
	writeStatusLineBackup        writeKind = "status-line-backup"
	writeRouting                 writeKind = "routing"
	writeDrainRule               writeKind = "drain-rule"
	writeShellPath               writeKind = "shell-path"
	writeShellPathBackup         writeKind = "shell-path-backup"
	writeToolFileRetired         writeKind = "conventions-file-retired"
	writeRules                   writeKind = "rules"
	writeIdentityRecord          writeKind = "identity-record"
	writeIdentityPinRemoved      writeKind = "identity-pin-removed"
	writeProductionMode          writeKind = "production-mode"
	writeGitIdentity             writeKind = "git-identity"
	writeArtefactKind            writeKind = "artefact-kind"
	writeReadmeParts             writeKind = "readme-parts"
	writeReadmeCreated           writeKind = "readme-created"
	writeReadmePartsRemoved      writeKind = "readme-parts-removed"
	writeEntryRemoved            writeKind = "command-entry-removed"
)

// allWriteKinds is every kind, in the order the summary lists them: the
// repository's own files first, then this machine, then the optional extras.
var allWriteKinds = []writeKind{
	writeSettings, writeSetupRecord, writeGitignore, writeGitignoreOpened, writeLocalTier, writeRecordTiers, writeDevelopmentReadme, writeDecisionsFolder, writeNameGuard, writePrivateNames,
	writeDocsCheck, writeAttributionHook, writeOutboundHook, writeOutboundForge, writeOutboundBinary, writeOutboundShim, writeOutboundChain, writeRules, writeConventionsBlock,
	writeConventionsBlockRemoved, writeReadmeParts, writeReadmeCreated, writeReadmePartsRemoved, writeToolFileRetired, writeGitIdentity, writeIdentityPinRemoved, writeProductionMode, writeArtefactKind, writeEntryRemoved, writeCommandEntry, writeSessionStore, writeIdentityRecord,
	writeStatusLine, writeStatusLineBackup, writeRouting, writeDrainRule, writeShellPath, writeShellPathBackup,
}

// writeKindHelp is the plain-language explanation of each kind of write.
var writeKindHelp = map[writeKind]SummaryItem{
	writeSettings: {
		What:   "Saved this repository's abcd settings in .abcd/config.json.",
		Why:    "Later runs read your answers from there instead of asking again.",
		Action: "Nothing. To change a setting, run abcd ahoy install with its option, for example --visibility public, and answer y to the config-change question.",
	},
	writeSetupRecord: {
		What:   "Recorded abcd's own set-up details in .abcd/config.json: the file itself, and which version of abcd set this repository up.",
		Why:    "Later runs read them to tell what is already done here; none of your settings is among them.",
		Action: "Nothing. Commit the file with the rest.",
	},
	writeGitignore: {
		What:   "Made sure .gitignore tells git which abcd files stay on this machine, putting in abcd's fenced block only what the file did not already list.",
		Why:    "So that your private notes and scratch files, and for a public repository abcd's records, are not committed by accident.",
		Action: "Nothing. Leave the fenced block as it is; abcd keeps it up to date.",
	},
	writeGitignoreOpened: {
		What:   "Rewrote abcd's fenced block in .gitignore, which now keeps less out of git.",
		Why:    "git now lists files it ignored before; the changes list names the lines gone and the files.",
		Action: "Read git status before your next git add.",
	},
	writeLocalTier: {
		What:   "Created .abcd/.work.local/, a private working folder for this machine only.",
		Why:    "abcd keeps handover notes, logs and scratch work there. It is to stay on this machine, and setup lists it under what needs you where git does not ignore it.",
		Action: "Nothing to do.",
	},
	writeRecordTiers: {
		What:   "Created abcd's shared record folders: .abcd/development/ for the lasting record and .abcd/work/ for working notes the team shares.",
		Why:    "They are committed with the repository, so everyone working on it finds the same record, and abcd lint checks that both are there.",
		Action: "Commit them, with the starter file abcd put in each.",
	},
	writeDevelopmentReadme: {
		What:   "Started .abcd/development/README.md, a short note saying what the lasting-record folder is for.",
		Why:    "git keeps a folder only once a file is in it, so the folder now reaches every clone of the repository.",
		Action: "Commit it. Rewrite it for this repository whenever you like.",
	},
	writeDecisionsFolder: {
		What:   "Started .abcd/work/decisions/, the folder for the decisions made in this repository, with a README saying what it holds.",
		Why:    "Each decision is a file of its own there, committed, so it survives a fresh clone, the next session can find it, and two branches that each record one merge without a conflict.",
		Action: "Commit it. Record a decision with abcd decide \"<text>\" --no-rule-text, and list them with abcd decide.",
	},
	writeNameGuard: {
		What:   "Added a check that runs before every commit and merge and stops one that contains a name you have banned.",
		Why:    "Names you want kept private, such as people, clients or machines, never reach the repository's history.",
		Action: "Nothing now. To ban a name, use abcd banlist add.",
	},
	writePrivateNames: {
		What:   "Created an empty private list of banned names for this machine, which is never committed.",
		Why:    "It is where names too sensitive to write into the repository go, and the pre-commit check reads it.",
		Action: "Add names to it with abcd banlist add when you have any.",
	},
	writeDocsCheck: {
		What:   "Set up the documentation check's settings in .abcd/docs-lint.json.",
		Why:    "The check flags writing in your documentation that is out of date or breaks the house style, and this file says how strict it is.",
		Action: "Nothing. Edit the file if you want a rule stricter or looser.",
	},
	writeAttributionHook: {
		What:   "Added a commit-message prompt that asks every commit to say whether an AI tool helped write it.",
		Why:    "It keeps an honest record of AI assistance in the repository's history.",
		Action: "Nothing. Answer the prompt when you commit.",
	},
	writeOutboundHook: {
		What:   "Added a commit-message check that stops a commit whose message carries a live AI-session link or an AI tool's sign-off line.",
		Why:    "Once pushed, either one can be removed from the repository's history only by rewriting it.",
		Action: "In each clone, run abcd ahoy install --outbound once: it tells the check where the abcd it verified is and, where git has no hooks path set and no commit-msg hook of its own, places abcd's copy of the check in the hooks directory the clone's worktrees share (.git/hooks in the main checkout); a note says why when it could do neither. Until a clone names an abcd, the check warns and lets each commit through.",
	},
	writeOutboundForge: {
		What:   "Switched on a check that stops your AI assistant posting a pull request, issue or comment whose text carries a live AI-session link or an AI tool's sign-off line.",
		Why:    "The forge keeps the earlier version of anything posted, so either one cannot be taken back once it is sent.",
		Action: "Nothing. Your assistant is told what to remove when a post is stopped.",
	},
	writeOutboundBinary: {
		What:   "Told this clone's commit-message check where abcd is: abcd.binary in .git/config now names the abcd command this install verified.",
		Why:    "The check runs only an abcd named by an absolute path outside the repository, never one found on the command path or in the repository's own files.",
		Action: "Nothing. It is this clone's own setting and is never committed; to undo it, run git config --local --unset abcd.binary.",
	},
	writeOutboundShim: {
		What:   "Switched on this clone's commit-message check: abcd's own copy of it is now the commit-msg hook in the hooks directory the clone's worktrees share (.git/hooks in the main checkout), which git runs on every commit.",
		Why:    "No hooks path was set and no commit-msg hook was there, so this needed no setting changed; the copy runs only the abcd that abcd.binary names, never anything the repository carries.",
		Action: "Nothing. It is this clone's own hook and is never committed; abcd never replaces a commit-msg hook it did not write. The abcd it runs is not checked again at commit time. To undo it, delete hooks/commit-msg in the directory git rev-parse --git-common-dir names.",
	},
	writeOutboundChain: {
		What:   "Saved abcd's own copy of the commit-message check as hooks/abcd-commit-msg in the directory the clone's worktrees share (.git/hooks in the main checkout), a name git never runs.",
		Why:    "git runs a commit-msg hook abcd did not write, or none at all, and abcd never replaces a hook or changes a hooks setting, so the check runs only once your own hook calls this copy.",
		Action: "Add the line the note gives to the commit-msg hook git runs: it blocks a commit only when abcd refuses the message, and lets it through when abcd is missing. To undo it, delete hooks/abcd-commit-msg in the directory git rev-parse --git-common-dir names.",
	},
	writeRules: {
		What:   "Created .abcd/rules.json, which switches abcd's working-rule reminders on or off for this repository.",
		Why:    "abcd reminds your AI assistant of the relevant rules only when a request touches them; this file lets the repository turn a rule off or add its own.",
		Action: "Nothing, unless you want to change a rule.",
	},
	writeConventionsBlock: {
		What:   "Added a short block describing how abcd works here to the conventions file you chose.",
		Why:    "AI assistants read that file at the start of every session, so they follow this repository's abcd conventions.",
		Action: "Nothing. Do not edit inside the block; abcd rewrites it on each run.",
	},
	writeConventionsBlockRemoved: {
		What:   "Removed abcd's block from a conventions file you no longer chose.",
		Why:    "abcd names itself only in the files you pick.",
		Action: "Nothing to do.",
	},
	writeReadmeParts: {
		What:   "Wrote the README parts you chose into README.md, each inside its own marked place.",
		Why:    "abcd reads them from the project itself and rewrites them on each run, so they do not go stale; your own words in README.md are never changed.",
		Action: "Commit README.md. A part you edit by hand is left as it is; to change which parts abcd keeps, run abcd ahoy install --readme-parts with the parts you want, or none.",
	},
	writeReadmeCreated: {
		What:   "Created README.md holding only the README parts you chose, with no title and no other text.",
		Why:    "The project had no README.md, and you chose parts for abcd to keep in one.",
		Action: "Commit README.md, and add your own title and words around the marked parts whenever you like.",
	},
	writeReadmePartsRemoved: {
		What:   "Removed from README.md the parts abcd kept there that you no longer chose, or that can no longer be read from the project.",
		Why:    "abcd keeps only the parts you choose; a part you edited by hand is left as it is.",
		Action: "Commit README.md. To have abcd keep a part again, run abcd ahoy install --readme-parts with that part among the ones you want.",
	},
	writeToolFileRetired: {
		What:   "Removed an agent tool's own conventions file that only repeated AGENTS.md, as you answered.",
		Why:    "That tool read the file in place of AGENTS.md; without it, the tool reads AGENTS.md, the one conventions file abcd writes.",
		Action: "Commit the removal; abcd removed the file from your working tree only.",
	},
	writeGitIdentity: {
		What:   "Set the git name and email this repository commits under, in its own .git/config, to the identity you confirmed.",
		Why:    "Commits here were about to be made under a different identity, such as a leftover test account or an agent's, and the human is the author of record.",
		Action: "Nothing. Your global git settings are unchanged; to undo it, run git config --local --unset user.name and git config --local --unset user.email.",
	},
	writeIdentityRecord: {
		What:   "Recorded on this machine the git name and email you commit as, in abcd's folder in your home directory.",
		Why:    "abcd then refuses a commit made under a different identity, such as an agent's or a mistyped email, and it names only you: nothing in the repository says who may commit to it.",
		Action: "Nothing, unless the recorded name or email is wrong; then edit the file named above, or remove it and run abcd ahoy install again at a terminal to be asked.",
	},
	writeIdentityPinRemoved: {
		What:   "Removed .abcd/config/identity.json, the commit identity this repository stored, after recording it on your machine.",
		Why:    "A committed identity told every other contributor to commit as you; each person's identity now lives on their own machine.",
		Action: "Commit the removal; your own record stays on your machine, and the repository no longer names who may commit to it.",
	},
	writeProductionMode: {
		What:   "Kept the repository's production mode, which .abcd/config/identity.json declared, in .abcd/config/provenance.json.",
		Why:    "It is the repository's own setting, how the text of the records it mints was produced, so it stays committed when the identity leaves.",
		Action: "Commit .abcd/config/provenance.json with the removal; records minted here keep the production mode it declares.",
	},
	writeArtefactKind: {
		What:   "Recorded what this repository releases, a plugin, a binary or an application, in .abcd/config/artefact.json.",
		Why:    "abcd's release commands read it to choose what to preview, check and set up, and refuse to guess it.",
		Action: "Nothing, unless the kind is wrong; then correct it in .abcd/config/artefact.json, because running abcd ahoy install again leaves a recorded kind as it is.",
	},
	writeEntryRemoved: {
		What:   "Removed a link named abcd from a folder on your PATH that pointed at a program that is gone.",
		Why:    "It ran nothing, and whatever appeared later where it pointed would have answered abcd first.",
		Action: "Nothing to do.",
	},
	writeCommandEntry: {
		What:   "Made the abcd command available in your terminal.",
		Why:    "You can run abcd directly, and the plugin's automatic checks can find it.",
		Action: "Nothing, unless a note below says its folder is not on your command path; then follow that note.",
	},
	writeSessionStore: {
		What:   "Registered this repository on this machine, in abcd's folder in your home directory.",
		Why:    "abcd can keep a redacted record of your working sessions for this repository outside the repository itself.",
		Action: "Nothing to do.",
	},
	writeStatusLine: {
		What:   "Set up abcd's status line in your AI assistant.",
		Why:    "In abcd repositories the line shows whether abcd is active and whose answer the work is waiting on.",
		Action: "Nothing. Switch parts of it off in " + abcdhome.Display("statusline.json") + ", or remove it with abcd ahoy uninstall.",
	},
	writeStatusLineBackup: {
		What:   "Kept a copy of your AI assistant's settings file, as it was, before abcd changed its status line.",
		Why:    "If the assistant's settings look wrong afterwards, the copy is the file exactly as it stood.",
		Action: "Nothing. To undo the change by hand, copy the file listed back over the settings file.",
	},
	writeRouting: {
		What:   "Saved which size of AI model each of abcd's review steps asks for.",
		Why:    "Larger models cost more; the table keeps the expensive ones for the steps that need them.",
		Action: "Nothing. Edit the saved table if you want a different split.",
	},
	writeDrainRule: {
		What:   "Recorded which open issues abcd drain may fix without asking you, as a decision record in this repository.",
		Why:    "abcd drain refuses to run in a repository until it records that rule; this one is abcd's strict default.",
		Action: "Commit the record. Edit its drain_ fields to change the rule; abcd drain names any loosening.",
	},
	writeShellPath: {
		What:   "Added one line to your shell settings that puts the folder abcd is installed in on your PATH.",
		Why:    "Without it a new terminal cannot run abcd by name.",
		Action: "Open a new terminal. abcd ahoy uninstall takes the line out again.",
	},
	writeShellPathBackup: {
		What:   "Kept a copy of your shell settings file, as it was, before abcd added its PATH line.",
		Why:    "If your shell settings look wrong afterwards, the copy is the file exactly as it stood.",
		Action: "Nothing. To undo the change by hand, copy the file listed back over your shell settings file.",
	},
}

// unexplainedWriteHelp is what a write reaches the person as when it carries no
// kind, or a kind this table has no entry for. Every write site passes a kind
// today, so it is a fallback that should never be seen; if it is, it must say
// plainly that the summary cannot describe the write, rather than borrow another
// kind's explanation, and it must still list the path.
var unexplainedWriteHelp = SummaryItem{
	What:   "Wrote a file this summary has no plain description for.",
	Why:    "abcd lists every file it writes, so none is left out even when it cannot say what the file is for.",
	Action: "Look at the file listed; abcd ahoy doctor shows what abcd expects to find in this repository.",
}

// declinedCategoryHelp explains each kind of change the person declined.
var declinedCategoryHelp = map[GapCategory]SummaryItem{
	SafeAutocreate: {
		What:   "You declined creating abcd's folders and starter files in this repository.",
		Why:    "abcd has nowhere to keep its records here until they exist.",
		Action: "Run abcd ahoy install again and answer y to create them.",
	},
	ConfigChange: {
		What:   "You declined the settings changes abcd asked about (config-change), so none of them was made.",
		Why:    "abcd asks again on every run until they are made; a setting you passed as an option, such as --docs-target, is saved only with that yes.",
		Action: "Run abcd ahoy install again, with the options you want, and answer y to the config-change question.",
	},
	PluginOwned: {
		What:   "You declined writing abcd's description block into your conventions file.",
		Why:    "Your AI assistant will not be told how abcd works in this repository.",
		Action: "Run abcd ahoy install again and answer y if you want the block.",
	},
	Dependency: {
		What:   "You declined being shown how to install the optional extra scanners.",
		Why:    "abcd's own checks still run; only the deeper extra scans are missing.",
		Action: "Nothing, unless you want them; then run abcd ahoy install again and answer y.",
	},
	UserState: {
		What:   "You declined registering this repository on this machine.",
		Why:    "abcd cannot keep a record of your working sessions for this repository until it is registered.",
		Action: "Run abcd ahoy install again and answer y to register it.",
	},
	StatusLine: {
		What:   "You declined abcd's status line.",
		Why:    "Your assistant's status line stays exactly as it was.",
		Action: "Nothing. Run abcd ahoy install again if you change your mind.",
	},
	OracleRouting: {
		What:   "You declined abcd's suggested table of which AI model size each review step uses.",
		Why:    "Review steps use whatever model your assistant picks by default.",
		Action: "Nothing. Run abcd ahoy install again if you want the table.",
	},
	DrainRule: {
		What:   "You declined recording which open issues abcd drain may fix without asking you.",
		Why:    "abcd drain refuses to run in this repository until the rule is recorded.",
		Action: "Nothing, unless you want to drain; then run abcd ahoy install again and answer y.",
	},
	ConventionsFile: {
		What:   "You declined being asked about removing an agent tool's own conventions file that only repeats AGENTS.md.",
		Why:    "The file stays, and that tool keeps reading it in place of AGENTS.md.",
		Action: "Nothing, unless you want it gone; then run abcd ahoy install again at a terminal and answer y, or remove the file yourself.",
	},
}

// optionalSkippedHelp explains each optional step an unattended run left alone.
var optionalSkippedHelp = map[string]SummaryItem{
	IgnoreLineGapID: {
		What:   "abcd left the lines of its block in .gitignore as they are.",
		Why:    "Replacing the /.abcd/ line there would let records abcd kept on this machine be committed, so only your own answer at a terminal does it.",
		Action: "To commit those records, run abcd ahoy install at a terminal, without --yes, and answer the question about the /.abcd/ line; to leave .gitignore as it is, do nothing.",
	},
	UnrecordedGapID: {
		What:   "Recording who you commit as on this machine was left for you to confirm.",
		Why:    "It records a person's own identity, which only that person answers, at a terminal; an unattended run may be running as an agent.",
		Action: "Run abcd ahoy install at a terminal, without --yes, and answer the identity question; abcd proposes your usual git identity and records it only on your yes.",
	},
	LegacyPinGapID: {
		What:   "Moving the commit identity this repository stores to your machine was left for you to confirm.",
		Why:    "It writes to your home directory and removes a committed file, so only your own answer at a terminal does it.",
		Action: "Run abcd ahoy install at a terminal, without --yes, and answer the question about .abcd/config/identity.json.",
	},
	StatusLineOfferGapID: {
		What:   "abcd's status line was not set up.",
		Why:    "It changes a setting of your AI assistant that applies everywhere, so it needs your own yes.",
		Action: "Run abcd ahoy install without --yes and answer the status-line question.",
	},
	OracleRoutingMachineGapID: {
		What:   "abcd's suggested table of which AI model size each review step uses was not saved for this machine.",
		Why:    "The table decides which model, and so what cost, each review step asks for, so it needs your own yes.",
		Action: "Run abcd ahoy install without --yes and answer the question about the table.",
	},
	OracleRoutingRepoGapID: {
		What:   "abcd's suggested table of which AI model size each review step uses was not saved for this repository.",
		Why:    "The table decides which model, and so what cost, each review step asks for, so it needs your own yes.",
		Action: "Run abcd ahoy install without --yes and answer the question about the table.",
	},
	DrainRuleOfferGapID: {
		What:   "The rule for which open issues abcd drain may fix without asking you was not recorded.",
		Why:    "The rule decides what an unattended agent may change in this repository, so it needs your own yes; until it is recorded, abcd drain refuses to run here.",
		Action: "Run abcd ahoy install at a terminal, without --yes, and answer the question about the drain rule.",
	},
	ReadmeOfferGapID: {
		What:   "The README question was not asked; abcd keeps no part of README.md current until it is answered.",
		Why:    "Which parts of README.md abcd keeps current, if any, is the owner's choice, so abcd writes none without an answer.",
		Action: "Run abcd ahoy install at a terminal, without --yes, and answer it; or, to answer it without being asked, pass --readme-parts " + ReadmePartsChoices + " to abcd ahoy install; none answers no and is not asked again.",
	},
	SessionsOfferGapID: {
		What:   "The live brief session question was not asked; live sessions are not set up.",
		Why:    "Whether the team edits its brief live, and where sessions may run, is the owner's choice, so abcd sets nothing up without an answer.",
		Action: "Run abcd ahoy install at a terminal, without --yes, and answer it; or, to answer it without being asked, pass --live-sessions " + LiveSessionsChoices + " to abcd ahoy install; none answers no and is not asked again.",
	},
	HooksArmGapID: {
		What:   "git was not pointed at this repository's commit checks in this clone, so they do not run.",
		Why:    "core.hooksPath chooses every hook git runs in the clone, so only your own answer at a terminal sets it.",
		Action: hooksArmAction,
	},
	ConventionsRetireGapID: {
		What:   "An agent tool's own conventions file that only repeats AGENTS.md was left in place.",
		Why:    "Removing a file from your project needs your own answer; until it goes, that tool reads it in place of AGENTS.md.",
		Action: "Run abcd ahoy install at a terminal, without --yes, and answer the question about the file, or remove it yourself.",
	},
}

// readmeAwaitsConfigHelp explains the README question a run left unasked with
// no .abcd/config.json to keep the answer in. Neither route the ordinary
// action names works there: the question is not asked without the config, and
// --readme-parts is refused, so the starter files come first
// (iss-2610120505551170).
var readmeAwaitsConfigHelp = SummaryItem{
	What:   optionalSkippedHelp[ReadmeOfferGapID].What,
	Why:    optionalSkippedHelp[ReadmeOfferGapID].Why,
	Action: "The answer is kept in .abcd/config.json, which does not exist yet: run abcd ahoy install again and answer y to creating abcd's starter files, then answer the README question at a terminal, or pass --readme-parts " + ReadmePartsChoices + " to abcd ahoy install; none answers no and is not asked again.",
}

// sessionsAwaitsConfigHelp is readmeAwaitsConfigHelp for the live brief
// session question, kept in the same file.
var sessionsAwaitsConfigHelp = SummaryItem{
	What:   optionalSkippedHelp[SessionsOfferGapID].What,
	Why:    optionalSkippedHelp[SessionsOfferGapID].Why,
	Action: "The answer is kept in .abcd/config.json, which does not exist yet: run abcd ahoy install again and answer y to creating abcd's starter files, then answer the live brief session question at a terminal, or pass --live-sessions " + LiveSessionsChoices + " to abcd ahoy install; none answers no and is not asked again.",
}

// remainingHelp explains the required work a run left outstanding.
var remainingHelp = SummaryItem{
	What:   "Some required set-up steps are still not done.",
	Why:    "abcd does not work fully in this repository until they are.",
	Action: "Run abcd ahoy install again and answer each question it asks, or pass a value's answer as its flag (--visibility, --docs-target, --oracle-backend, --scan-deep); abcd ahoy doctor lists the steps one by one.",
}

// unverifiedCopyHelp explains an owned PATH copy whose build provenance did not
// verify, with the hand check for that file.
func unverifiedCopyHelp(check, why string) SummaryItem {
	if check == "" {
		check = ghAttestationVerifyCommand("<the abcd on your PATH>", "")
	}
	if why != "" {
		// The hand check is bound to the copy's own older tag, which a
		// genuine older build passes, so it is qualified: a pass is not the
		// copy being adopted.
		return SummaryItem{
			What:   "The abcd on your PATH is " + why + ", so it was not adopted; it was left as it is.",
			Why:    "With no verified cache to compare it with, the copy names its own release, and a release older than the newest this machine has known is refused so an old build cannot stand in for a newer one.",
			Action: "Reinstall the newest release with the install one-liner in the README, or run abcd update. You can check the copy by hand with `" + check + "`, but a pass proves only that it is a genuine build of that older release; it does not lift the newest-release floor, and the copy is still refused.",
			Refs:   []string{UnverifiedCopyGapID},
		}
	}
	return SummaryItem{
		What:   "The abcd on your PATH could not be verified as a release build of abcd, so it was not adopted; it was left as it is.",
		Why:    "Its recorded checksum shows only that it is the file that was installed; the build record the release workflow signed is what shows who built it.",
		Action: "Check it by hand with `" + check + "`, or run abcd ahoy install again once GitHub's attestations API is reachable; if it fails, reinstall with the install one-liner in the README.",
		Refs:   []string{UnverifiedCopyGapID},
	}
}

// statusHeadline is the one sentence that opens the summary for each status.
var statusHeadline = map[string]string{
	"already_up_to_date": "abcd was already set up in this repository, so nothing needed changing.",
	"clean":              "abcd is set up in this repository.",
	"partial":            "abcd is only partly set up in this repository; the items below say what is missing and how to finish.",
	"aborted":            "Nothing was set up: abcd was not added to this folder.",
	"refused":            "Nothing was set up: abcd stopped before changing anything, and the notes say why.",
}

// explain composes Headline and Summary from the exact record the rest of the
// result carries. It adds nothing the record does not say; it says it plainly.
//
// It is also where the result is sealed for rendering: every outcome, the early
// returns included, passes through here once, so the record's list fields are
// seeded non-nil here and an empty one renders [] rather than null
// (iss-2609120447487070).
func (r *InstallResult) explain() {
	r.Headline = statusHeadline[r.Status]
	r.Summary = []SummaryItem{}
	for _, list := range []*[]string{&r.Warnings, &r.Writes, &r.Remaining, &r.DeclinedCategories} {
		if *list == nil {
			*list = []string{}
		}
	}

	refs := map[writeKind][]string{}
	var unexplained []string
	for i, w := range r.Writes {
		var k writeKind
		if i < len(r.writeKinds) {
			k = r.writeKinds[i]
		}
		if _, known := writeKindHelp[k]; !known || !slices.Contains(allWriteKinds, k) {
			if !slices.Contains(unexplained, w) {
				unexplained = append(unexplained, w)
			}
			continue
		}
		if !slices.Contains(refs[k], w) {
			refs[k] = append(refs[k], w)
		}
	}
	for _, k := range allWriteKinds {
		if len(refs[k]) == 0 {
			continue
		}
		it := writeKindHelp[k]
		it.Refs = refs[k]
		r.Summary = append(r.Summary, it)
	}
	if len(unexplained) > 0 {
		it := unexplainedWriteHelp
		it.Refs = unexplained
		r.Summary = append(r.Summary, it)
	}
	for _, c := range r.DeclinedCategories {
		it, ok := declinedCategoryHelp[GapCategory(c)]
		if !ok {
			continue
		}
		it.Refs = []string{c}
		r.Summary = append(r.Summary, it)
	}
	var rest []string
	for _, id := range r.Remaining {
		if id == UnverifiedCopyGapID {
			r.Summary = append(r.Summary, unverifiedCopyHelp(r.unverifiedCheck, r.unverifiedWhy))
			continue
		}
		rest = append(rest, id)
	}
	if len(rest) > 0 {
		it := remainingHelp
		it.Refs = rest
		r.Summary = append(r.Summary, it)
	}
	for _, id := range r.OptionalSkipped {
		it, ok := optionalSkippedHelp[id]
		if !ok {
			continue
		}
		if id == ReadmeOfferGapID && r.readmeAwaitsConfig {
			it = readmeAwaitsConfigHelp
		}
		if id == SessionsOfferGapID && r.sessionsAwaitsConfig {
			it = sessionsAwaitsConfigHelp
		}
		it.Refs = []string{id}
		r.Summary = append(r.Summary, it)
	}
}
