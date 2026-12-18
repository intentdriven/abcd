#!/usr/bin/env bash
# Deterministic gate for abcd's AI-attribution convention (AGENTS.md § Attribution,
# .github/CONTRIBUTING.md): an AI-assisted commit message and an AI-assisted pull-request
# body each carry the kernel-format trailer
#
#   Assisted-by: Claude:<model-version>
#
# and never `Co-Authored-By:` for an AI, and never a tool's own "Generated with
# <tool>" footer.
#
# The trailer has exactly THREE accepted forms, each a closed shape:
#
#   Assisted-by: <Vendor>:<model-version>   a model assisted (TRAILER_RE)
#   Assisted-by: None                       no tool touched the text (NONE_RE)
#   Assisted-by: abcd:<version>             abcd composed the text from record
#                                           facts; no model wrote it (ABCD_RE)
#
# It also refuses a LIVE AGENT-SESSION URL, and that half is not a regex in this
# file — it is delegated to `abcd lint outbound`, the front door onto
# scanner.CheckOutbound. See outbound_checker() below for why it cannot be a regex
# here, and why delegating is not the usual shell-calls-Go mistake.
#
# Stopgap: the convention has lived as prose in AGENTS.md and .github/CONTRIBUTING.md
# since the beginning and drifted anyway — itd-91 records a reconciliation sweep
# across 78 pull requests after PR bodies picked up a tool's default footer. Prose
# is not the missing piece; a check that fails closed is. itd-91 owns the general
# version (a per-repo declared preference every surface reads); this enforces
# abcd's own answer until that lands.
#
# Usage:
#   check-attribution.sh commits <base-ref> <head-ref>   # every commit in the range
#   check-attribution.sh body <file>                     # a pull-request body on stdin-file
#   check-attribution.sh identity <author|committer> <name> <email>
#                                                        # one identity, before any commit
#
# identity mode is the IDENTITY half alone, for a caller that must judge the
# identity a checkout WILL commit under before any commit exists: the cloud
# brief's first step (scripts/cloud/begin.sh, spc-2610120941441282) stops when
# it is not a person's. Same check_ident, same list, in the role named. Like
# the commits arm it prints the identity it refuses; a caller that must not
# repeat it discards the output and reads the exit code.
#
# In commits mode the two halves have different reach, deliberately. The IDENTITY
# half reads every commit in the range, merges included: a merge commit carries an
# author and a committer like any other, and the contributor graph counts them. The
# MESSAGE half skips merges, because `Merge pull request #N from …` is composed by
# the forge and carries no trailer of its own.
#
# One machine is admitted in commits mode, and only there: the dependency bot
# .abcd/config/dependency-bot.conf names, as author and committer of a commit
# inside the bound that file states AS THE RANGE'S BASE HOLDS IT, with no
# trailer required (dcn-2612162243070521; see parse_dependency_bots below).
#
# Exit 0 clean, 1 a violation, 2 a usage/environment fault.
set -euo pipefail

# The sanctioned trailer. Kernel format: a `Key: value` line, value naming the
# assisting model as <Vendor>:<model-version>. Anchored to line start so a mention
# inside prose is not a pass.
#
# The optional bracketed suffix admits a context-window variant such as
# claude-opus-5[1m]. That is an exact model identifier, not a typo — this repo's
# own history carries 33 commits using it and 5 using claude-opus-4-8[1m] — and
# the first cut of this gate rejected every one of them, so an agent reporting its
# precise model followed the prose and failed the check (iss-214). A bare vendor
# with no version stays refused: the convention asks for the version.
#
# The vendor half is deliberately NOT pinned to one name. The convention is
# <Vendor>:<model-version>, with Claude an example rather than the literal
# (iss-215). Its one Go copy is internal/core/assistedby, tied to this line by
# TestModelValueGrammarMatchesTheGate.
TRAILER_RE='^Assisted-by: [A-Za-z][A-Za-z0-9._-]*:[A-Za-z0-9._-]+(\[[A-Za-z0-9._-]+\])?$'

# The human-only declaration. The convention is DISCLOSURE, and a change no AI
# touched has nothing to disclose — but silence cannot say that: an absent
# trailer and a forgotten trailer are the same bytes, which is why the gate
# refuses a bare omission. `Assisted-by: None` is the positive form, so a
# human-only artefact states its provenance as explicitly as an assisted one
# and stays auditable. It is one of only TWO accepted non-vendor values, both
# closed shapes (the other is the abcd label, ABCD_RE below) — a free-text escape
# ("n/a", "human") would reopen the omission it closes.
#
# It is not a bypass to reach for when a trailer is merely inconvenient:
# claiming None for assisted work is a false disclosure, the exact failure this
# gate exists to prevent, and the reviewer reading the diff is the check on it.
NONE_RE='^Assisted-by: [Nn]one$'

# The third form: text abcd composed from record facts (ruling PC1, the technical
# facilitator, 2026-10-02). The implement loop's pick commit and sync merge are
# computed by the abcd binary from the run's state and records: no model wrote
# them, so a vendor trailer would be false, and a person ran the command that made
# them, but `None` says no tool touched the text, which is false too. The label
# names abcd and the version of the binary that composed it, `dev` for a build
# with no release version (internal/core/assistedby, the label's one Go home,
# which the implement loop writes through and the site's authorship tally reads
# through, and whose grammar TestComposedLabelGrammarMatchesTheGate ties to this
# line and to ABCD_ANY_RE).
#
# It is ONE fixed form, not a free-text escape: the vendor is the literal `abcd`,
# and the version is `dev` or a release version of the shape the release
# workflow admits a tag in, bounded: numbers of at most three digits, and a
# pre-release and a build part of at most two SemVer identifiers of at most
# twelve characters each, so a version is never a sentence. ABCD_ANY_RE finds every trailer that names abcd as its vendor, in
# any case, and the gate refuses one that is not ABCD_RE (an empty or free-text
# version, `ABCD:`), although TRAILER_RE's generic <Vendor>:<model-version> shape
# would otherwise take most of them: a malformed abcd label is an artefact
# claiming abcd's provenance in a shape abcd never writes.
#
# Like None, it is not a bypass: claiming it for text a model or a person wrote is
# a false disclosure, and the reviewer reading the diff is the check on it.
ABCD_RE='^Assisted-by: abcd:(dev|v[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}(-[0-9A-Za-z-]{1,12}(\.[0-9A-Za-z-]{1,12})?)?(\+[0-9A-Za-z-]{1,12}(\.[0-9A-Za-z-]{1,12})?)?)$'
ABCD_ANY_RE='^Assisted-by: [Aa][Bb][Cc][Dd]:'

# Footers a tool emits by default. These name a tool outside the two credit
# surfaces AGENTS.md sanctions (the README badge and ACKNOWLEDGEMENTS.md), which
# is why they are refused here rather than merely discouraged. Matched on the
# SHAPE — "generated with/by" followed by a markdown link, or the robot-emoji
# form — so a different tool's footer is caught as readily as the one that
# prompted this (iss-215).
#
# ANCHORED TO LINE START, and that is load-bearing: a real footer occupies its own
# line, while prose ABOUT the rule quotes it mid-sentence. Unanchored, this rejected
# the very commit that introduced it, and would reject the CHANGELOG entry, the
# issue records and the docs that describe what is banned. A gate that cannot be
# written about is a gate people route around.
#
# The optional [_*]{1,3} admits the MARKDOWN-EMPHASIS run the footer is actually
# appended inside — italic (1), bold (2) or bold-italic (3). The first cut matched
# leading whitespace only, so the precise form that motivated this gate went
# straight through the body check; it was found live on two pull requests whose
# failing leg happened to be something else (iss-262).
#
# The emoji group is repeated on BOTH sides of the emphasis run because a footer
# may put the robot inside the italics or before them, and neither order is more
# natural than the other. At most one of the two can match a given line; a single
# group in one position is exactly the gap that let `🤖 _Generated with [` through.
#
# The marker must be ATTACHED to the word, with no space between, because that is
# how markdown itself reads it: `*text*` is emphasis, `* text` is a list item. A
# bullet describing the banned footer is documentation — the same writable-about
# case the anchor already protects for `- Generated with …` — so requiring
# attachment is what keeps the widening from swallowing list items.
#
# The class admits mixed runs (`_*`, `*_`, `__*`) that nobody writes. That is
# over-REJECTION of text no one produces, which costs nothing; pinning the class
# to well-formed markdown would buy nothing back.
GENERATED_RE='^[[:space:]]*(🤖[[:space:]]*)?([_*]{1,3})?(🤖[[:space:]]*)?[Gg]enerated (with|by) \['

# AI co-authorship, matched on the TRAILER KEY rather than on a vendor name: the
# objection AGENTS.md states — an authorship the tool does not hold, and an
# inflated contributor graph — is not specific to one provider, and a ban naming
# only Claude let `Co-authored-by: ChatGPT` through (iss-215).
#
# This refuses EVERY co-authorship trailer, including a genuinely human one. That
# over-reach is deliberate and worth stating: abcd has no DCO and requires no
# Signed-off-by (contributions are inbound = outbound MIT, adr-43), so there is no
# co-authorship trailer to preserve, and refusing every one is the fail-safe
# direction. If a real human co-author arrives, this is the line to revisit.
COAUTHOR_RE='^[[:space:]]*[Cc]o-[Aa]uthored-[Bb]y:'

# The git IDENTITY itself, not only the message: the machine identities refused
# as the author or committer of record. The patterns, and the reasoning behind
# each — the AI-vendor names and domains, the structural `[bot]` signals, and the
# noreply mailbox refused in the AUTHOR role only — live in ONE list,
# internal/core/identity/tool-identities.txt, which `abcd ahoy`'s identity gate
# reads too (identity.IsToolIdentity), so a machine identity is flagged before
# the first commit as well as refused here. This file defines no pattern of its
# own; a copy here would be a second list that drifts (TestToolIdentityListIsTheGatesOwn).
#
# Resolved against this script's own location, not the working directory: the
# cases harness runs the gate from inside a scratch repository.
IDENTITY_LIST="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/internal/core/identity/tool-identities.txt"

# identity_pattern prints one named pattern, and fails closed at exit 2 when the
# list or the key is missing: an empty pattern would match every identity, and
# a gate that cannot read its list has not cleared anything.
identity_pattern() {
	local pat
	if [ ! -r "$IDENTITY_LIST" ]; then
		echo "check-attribution: cannot read the identity list $IDENTITY_LIST" >&2
		exit 2
	fi
	pat="$(sed -n "s/^$1=//p" "$IDENTITY_LIST" | head -n1)"
	if [ -z "$pat" ]; then
		echo "check-attribution: the identity list has no $1 pattern" >&2
		exit 2
	fi
	printf '%s' "$pat"
}
AI_IDENT_NAME_RE="$(identity_pattern ai_name)"
AI_IDENT_MAIL_RE="$(identity_pattern ai_mail)"
MACHINE_NAME_RE="$(identity_pattern machine_name)"
MACHINE_MAIL_RE="$(identity_pattern machine_mail)"
MACHINE_NAME_WORD_RE="$(identity_pattern machine_name_word)"
MACHINE_LOCAL_WORD_RE="$(identity_pattern machine_local_word)"
AUTHOR_ONLY_MAIL_RE="$(identity_pattern author_only_mail)"

fail=0
note() { echo "  $1" >&2; }

# --- The one admitted machine: a dependency bot inside its bound ---------------
#
# The person ruled that the dependency bot authors its own bumps
# (dcn-2612162243070521, adr-2612162248157957 superseding adr-2609292116133348,
# which had a workflow re-author each bump as the owner). So this gate admits
# that bot as author and committer, and waives the trailer, on a commit inside
# the bound .abcd/config/dependency-bot.conf states, and on no other commit. No
# other machine identity is admitted, and with the declaration absent no bot is.
#
# THE BOUND IS READ FROM THE RANGE'S BASE, never from the tree under test. The
# gate runs from the head's checkout, so a declaration read from there is one
# the range being judged can write: a bot-identity commit adding a row that
# names README.md (or the declaration itself) passed, and the next could change
# anything a new row named. Read at the base, the bound is the one the default
# branch already holds, a row admits nothing until the change adding it has
# landed through a person's review, and a bot commit that touches the
# declaration is refused outright. A declaration absent at the base admits no
# bot. The retired re-author route read its bound from the pull request's base
# for the same reason.
#
# AGAINST THAT BOUND, EACH COMMIT IS JUDGED ON ITSELF: its author and committer,
# its one parent, and the paths its diff against that parent touches and how. The
# re-author workflow also judged the pull request's branch (the bot's prefix,
# one commit on it, this repository's own), but this gate runs on merge results
# too: a queue entry's base..head and a push's before..sha carry no branch at
# all, and a squash merge of the bot's pull request is a new commit on main. So
# the branch half is not judged here; each bot commit is judged on its own
# parent instead, which holds what it may change to the same files whatever
# branch carried it. The row's prefix stays in the declaration for the reader.
#
# THE RESIDUALS, stated. Identity fields are text the committer writes, so a
# commit can claim the bot's identity; what it can then change is the files the
# base's declaration names and nothing else, and the pull request carrying it
# is a person's to review. And the bound judges which files a bump changes,
# never what it writes in them: a manifest's content is the reviewer's to read.
#
# The declaration's path in the tree; the commits arm reads it at the base.
DEPENDENCY_BOT_DECL=.abcd/config/dependency-bot.conf
# DEP_DECL_SRC names where the declaration was read, for the parser's messages.
DEP_DECL_SRC="$DEPENDENCY_BOT_DECL"
# DEP_DECL holds the declaration as parsed, one line each: "bot <login> <email>"
# and "row <login> <path>...", each path its row's directory joined to a
# declared name, assigned once from the parser's output.
DEP_DECL=""

# parse_dependency_bots prints the declaration it reads on stdin as parsed,
# failing closed at exit 2 on a malformed line: a bound the gate cannot read has
# admitted nothing.
parse_dependency_bots() {
	local line key val lineno=0 login prefix dir rest name
	while IFS= read -r line || [ -n "$line" ]; do
		lineno=$((lineno + 1))
		line="${line%%#*}"
		line="$(printf '%s' "$line" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')"
		[ -n "$line" ] || continue
		case "$line" in
		*=*) ;;
		*)
			echo "check-attribution: $DEP_DECL_SRC line $lineno is not key=value" >&2
			exit 2
			;;
		esac
		key="${line%%=*}"
		val="${line#*=}"
		# Split with read into named fields, never with an unquoted expansion:
		# the shell guard cannot bound the words one splits into, and it then
		# blocks the whole script (TestScriptReadingWarnRateOnRepoScripts).
		login=""
		prefix=""
		dir=""
		rest=""
		read -r login prefix dir rest <<<"$val"
		case "$key" in
		bot)
			# A bot line is <login> <email>: here prefix holds the email.
			if [ -z "$prefix" ] || [ -n "$dir" ]; then
				echo "check-attribution: $DEP_DECL_SRC line $lineno: a bot line is <login> <email>" >&2
				exit 2
			fi
			printf 'bot %s %s\n' "$login" "$prefix"
			;;
		ecosystem)
			if [ -z "$rest" ]; then
				echo "check-attribution: $DEP_DECL_SRC line $lineno: an ecosystem row is <bot> <branch prefix> <directory> <file>..." >&2
				exit 2
			fi
			case "$dir" in
			/*) ;;
			*)
				echo "check-attribution: $DEP_DECL_SRC line $lineno: '$dir' is not a directory such as / or /docs" >&2
				exit 2
				;;
			esac
			case "/$dir/" in
			*/../* | */./*)
				echo "check-attribution: $DEP_DECL_SRC line $lineno: the directory '$dir' is not a plain path" >&2
				exit 2
				;;
			esac
			: "$prefix" # the branch half: stated, not judged (see above)
			# The directory as the bot's configuration writes it, joined to
			# each name: `/` is the root, `/docs/` and `/docs` are docs/.
			dir="$(printf '%s' "$dir" | sed -e 's#^/*##' -e 's#/*$##')"
			printf 'row %s' "$login"
			while read -r name; do
				[ -n "$name" ] || continue
				printf ' %s' "${dir:+$dir/}$name"
			done <<<"$(printf '%s\n' "$rest" | tr -s ' \t' '\n\n')"
			printf '\n'
			;;
		*)
			echo "check-attribution: $DEP_DECL_SRC line $lineno: unknown key '$key'" >&2
			exit 2
			;;
		esac
	done
}

# is_dependency_bot <name> <email> succeeds when the identity is exactly one the
# declaration names, both fields whole.
is_dependency_bot() {
	grep -Fxq -- "bot $1 $2" <<<"$DEP_DECL"
}

# in_dependency_bound <sha> <author-name> <parents> succeeds when the commit is
# inside the bound for its (already declared) author: one parent, and a diff
# against it that only changes the content of regular files one row of that bot
# names, every path in the same row, and never the declaration itself. On
# failure it names the clause the commit broke; the identity refusal that
# follows names the commit.
outside_bound() {
	echo "check-attribution: a commit by the declared dependency bot is outside its bound: $1" >&2
}
in_dependency_bound() {
	local sha="$1" login="$2" parents="$3" diff raw meta path oldmode newmode status row rlogin rlines covered changed
	case "$parents" in
	"" | *" "*)
		outside_bound "a bump has exactly one parent"
		return 1
		;;
	esac
	if ! diff="$(git diff --raw --no-renames --no-abbrev "$parents" "$sha")"; then
		outside_bound "its diff could not be read"
		return 1
	fi
	# The declaration is never a bump's to change, whatever a row names: the
	# bound is read from the range's base, and a bot commit that edits it is
	# refused before any row is tried.
	while IFS= read -r raw; do
		[ -n "$raw" ] || continue
		if [ "${raw#*	}" = "$DEPENDENCY_BOT_DECL" ]; then
			outside_bound "$DEPENDENCY_BOT_DECL is the dependency-bot declaration; a bump never changes its own bound"
			return 1
		fi
	done <<<"$diff"
	# Each row of this bot is tried whole: the commit is inside the bound when
	# one row names every path it changes.
	while IFS= read -r row; do
		case "$row" in
		"row "*) row="${row#row }" ;;
		*) continue ;;
		esac
		rlogin="${row%% *}"
		[ "$rlogin" = "$login" ] || continue
		# The row's declared paths, one per line: a declared name holds no
		# whitespace (the parser splits on it), so each line is one whole path.
		rlines="$(printf '%s\n' "${row#* }" | tr ' ' '\n')"
		covered=1
		changed=0
		while IFS= read -r raw; do
			[ -n "$raw" ] || continue
			# :<old mode> <new mode> <old sha> <new sha> <status>\t<path>
			meta="${raw%%	*}"
			path="${raw#*	}"
			oldmode=""
			newmode=""
			status=""
			read -r oldmode newmode _ _ status <<<"$meta"
			oldmode="${oldmode#:}"
			# Modified only: an added manifest carves a new module or project
			# out of the tree the checks run over, so it is never a bump.
			if [ "$status" != M ]; then
				outside_bound "$path is $status in its diff; a bump only modifies"
				return 1
			fi
			# A regular file before and after, with its mode kept: a bump
			# changes a manifest's content, never its mode, so a flip to
			# executable or a symlink retargeted is outside.
			if [ "$oldmode" != 100644 ] || [ "$newmode" != 100644 ]; then
				outside_bound "$path has mode $oldmode to $newmode in its diff; a bump only changes the content of a regular file (100644)"
				return 1
			fi
			# Compared whole against each declared path, never as a substring:
			# a file named "go.mod go.sum" is neither of them. A path git had to
			# quote never equals a declared one, so it falls outside.
			grep -Fxq -- "$path" <<<"$rlines" || covered=0
			changed=$((changed + 1))
		done <<<"$diff"
		if [ "$changed" -eq 0 ]; then
			outside_bound "it changes no file"
			return 1
		fi
		[ "$covered" -eq 1 ] && return 0
	done <<<"$DEP_DECL"
	outside_bound "it changes a file no single row of the dependency-bot declaration names for $login"
	return 1
}

# --- The session-URL half, delegated ------------------------------------------
#
# The outbound policy AGENTS.md states has two halves: a tool's attribution footer
# (GENERATED_RE above) and a LIVE AGENT-SESSION URL. Until this delegation landed
# the second half was gated nowhere at all — not here, not in a hook, not in Go —
# and one reached three commit messages and two pull-request bodies of a managed
# public repo before anyone noticed (iss-2609061438431625). A merged commit message
# comes out only by rewriting a protected branch, so "catch it in review" is not a
# control.
#
# WHY IT IS NOT A REGEX IN THIS FILE, which is where every other rule here lives
# and would have been the smaller diff. The detector is not a pattern; it is a
# pattern PLUS an opacity classifier (scanner.hasOpaqueSessionID), and that
# classifier is a CONJUNCTION: a UUID, or a token carrying both a digit and an
# upper-case letter, or a long lower-case hex run. POSIX ERE cannot express it. The
# pattern without the classifier flags every page written about session handling —
# including this repository's own research notes, which is where that case was
# actually found. So the choice was never "shell or Go". It was "the real policy in
# Go, or a policy in shell that is weaker than the one it claims to enforce", and a
# gate that is quietly weaker than its own documentation is the failure mode this
# whole file exists to correct.
#
# One definition of the class survives the delegation, which is the property that
# matters: `abcd lint outbound` reads scanner.HarnessLeakPatterns, the same set
# `abcd lint`'s privacy rule and the record/docs `harness_leak` rule read.

# resolve_outbound_mode / run_outbound_checker say HOW the artefact is judged.
#
# Two functions and a mode string rather than an argv array, because stock macOS
# still ships bash 3.2, where `mapfile` does not exist and `${#arr[@]}` on an empty
# array is an unbound-variable error under `set -u`. Every other construct in this
# file is 3.2-safe and this stays so.
#
# ABCD_OUTBOUND_BIN is an OPTIMISATION with a narrow contract: a binary built from
# THIS checkout, in THIS run, by the caller that is about to invoke this script in
# a loop (the cases harness, and the CI workflow). It exists because the commits
# arm and the 86-case corpus each pay a process spawn per artefact, and `go run`
# costs ~0.3s of that even fully warm.
#
# It is deliberately NOT a way to point at an installed `abcd`. A binary on PATH or
# in a plugin root is whatever version was last released, and in THIS repository
# that is the thing being developed — a verb, flag or refusal added since the last
# cut is simply unknown to it, and the failure is a plausible wrong answer rather
# than an error (AGENTS.md § Build, test, and checks). Both accepted values are
# built from the tree under test, so neither can be stale.
OUTBOUND_MODE=""

resolve_outbound_mode() {
	[ -z "$OUTBOUND_MODE" ] || return 0
	if [ -n "${ABCD_OUTBOUND_BIN:-}" ]; then
		OUTBOUND_MODE=bin
		return 0
	fi
	if [ -x scripts/abcd.sh ] && [ -d cmd/abcd ] && command -v go >/dev/null 2>&1; then
		OUTBOUND_MODE=checkout
		return 0
	fi
	OUTBOUND_MODE=none
	return 1
}

# STDIN IS CLOSED on every invocation, which is load-bearing rather than tidy. The
# commits arm calls this from inside a `while IFS= read -r sha` loop fed by a
# here-string, and a child process that reads even one byte of that stream eats the
# loop's remaining input — the loop then ends early and the commits it never reached
# are reported as checked. The verb reads a FILE here and would not touch stdin, but
# the cost of not depending on that is one redirection.
run_outbound_checker() {
	case "$OUTBOUND_MODE" in
	bin) "$ABCD_OUTBOUND_BIN" lint outbound "$@" </dev/null ;;
	# scripts/abcd.sh, not `go run`: go run turns the verb's exit 2 (could not
	# judge) into 1, which would read below as a policy break.
	checkout) scripts/abcd.sh lint outbound "$@" </dev/null ;;
	*) return 2 ;;
	esac
}

# check_outbound refuses an artefact carrying a live session URL (or, redundantly
# with GENERATED_RE, a tool attribution footer — one definition, judged twice, is
# the position AGENTS.md takes).
#
# FAIL CLOSED ON AN UNAVAILABLE CHECKER, at exit 2 rather than by setting fail=1.
# A check that cannot run is an environment fault, and the one answer it must never
# give is silence: a green tick that means "the session-URL half was skipped" is
# indistinguishable from one that means "there was no session URL", and this gate
# is a required check whose green tick people rely on.
check_outbound() {
	local label="$1" text="$2" artefact rc=0 out=""
	if ! resolve_outbound_mode; then
		echo "check-attribution: cannot run the outbound (session-URL) check: no abcd to run it with" >&2
		note "This gate delegates the session-URL half to \`abcd lint outbound\`. Run it from a"
		note "source checkout of abcd with Go available, or set ABCD_OUTBOUND_BIN to a binary"
		note "built from THIS checkout (go build -o \"\$tmp/abcd\" ./cmd/abcd)."
		exit 2
	fi
	artefact="$(mktemp)"
	# printf, never echo: the artefact is attacker-controlled text, and echo
	# interprets backslash escapes in some shells.
	printf '%s' "$text" >"$artefact"
	out="$(run_outbound_checker --label "$label" "$artefact" 2>&1)" || rc=$?
	rm -f "$artefact"
	# 0 clean, 1 the artefact is refused, 2 the check could not run. Anything
	# non-zero is a failure of this gate: a check that could not run has not
	# cleared anything.
	if [ "$rc" -ne 0 ]; then
		if [ "$rc" -eq 1 ]; then
			echo "check-attribution: $label breaks the outbound policy (live session URL, tool attribution footer or a quoted person)" >&2
		else
			echo "check-attribution: the outbound check could not judge $label (exit $rc)" >&2
		fi
		# The verb's own report, indented. It names the line and the kind and
		# deliberately does NOT echo the matched span — a CI log on a public
		# repository is public text, so reprinting a live session URL here would
		# publish the very handle the gate exists to catch.
		printf '%s\n' "$out" | sed 's/^/  /' >&2
		fail=1
	fi
}

usage() {
	echo "usage: check-attribution.sh commits <base-ref> <head-ref> | body <file> | identity <author|committer> <name> <email>" >&2
	exit 2
}

# strip_fenced_blocks removes markdown fenced code blocks from stdin.
#
# A fenced block is QUOTED MATERIAL, not the document's own voice, and every rule
# below is about what the document itself says. So the rule reads in both
# directions: a banned form inside a fence is an example rather than a violation,
# and the required trailer inside a fence is an example too — it cannot serve as
# the disclosure. Stripping before any check gets both at once.
#
# This exists because mid-sentence prose was the only way to document the banned
# shape, and a fenced example — the natural way to show a literal — was refused
# exactly as a real footer would be. The change that tightened the rule tripped
# over this in its own pull-request body (iss-268). The line anchor already grants
# this to `- Generated with …` bullets; a fence is the same concession, made
# deliberately.
#
# APPLIED TO THE PULL-REQUEST BODY ONLY. The whole justification is a RENDERING
# argument — a fence reads as an example because GitHub draws it as a code block.
# A commit message is never rendered as markdown: `git log` and the forge's commit
# view show it verbatim, so a fenced footer there is displayed exactly as a real
# one and lands in permanent history. There is no reading under which it is
# quotation, so the commits arm keeps the unstripped text and the mid-sentence
# convention (which every commit message in this repo's history already uses —
# not one contains a fence marker at all).
#
# Permitting a fenced footer in a body costs little against the actual threat.
# This gate defends against a footer a TOOL APPENDS BY DEFAULT, and no tool we
# have met wraps its own footer in a code fence — a judgement about observed
# tools, not a law about all of them, and the line to revisit if one appears. It
# was never a defence against a determined author, who would simply delete the
# footer rather than fence it.
#
# WHAT THIS ACTUALLY DEFENDS, stated as narrowly as it can be defended. This gate
# exists because pull-request bodies picked up a tool's default footer across 78
# pull requests (itd-91) — an ACCIDENT at scale, not an adversary. A tool appends
# its footer LAST, and that is the property under test: a footer appended after
# the content is caught whatever precedes it, because no fence opened earlier can
# still be open at the end without the unterminated rule refusing the whole
# strip. That is fuzz-verified and pinned by the corpus.
#
# What it does NOT defend is a body CONSTRUCTED AROUND the footer. That was
# already true and said plainly below — a plainly fenced footer passes by design.
# The container cases are instances of the same thing rather than a new class: the
# matcher is line-based and has no model of markdown's block containers, so a
# fence opened inside a LIST ITEM is read as a document-level fence, and the span
# it closes over is removed from the text the rules see while the forge renders
# part of that span as an ordinary paragraph. That is ACCEPTED, not outstanding:
# iss-270 records the decision and why the alternatives were worse. An HTML block
# would do the same, so a document containing one strips nothing at all — that
# guard costs almost nothing here and is safe by construction, since striking less
# can only over-reject.
#
# The earlier draft of this comment claimed the stripped region is a SUBSET of
# what markdown renders as code. That claim is false, and it mattered: it is the
# sentence that made the list-container hole look impossible, and it pointed the
# residual in the wrong direction. It is replaced rather than softened.
#
# The matcher still pairs fences the way CommonMark does WITHIN a document-level
# context, because the alternative — a presence test on the first three characters
# — was blind to marker type, run length and info string, and each blindness was a
# working bypass with no container trickery at all:
#
#   ~~~ / ``` / ~~~ / footer / ```   — CommonMark closes a tilde block only with
#                                  tildes, so the footer is a paragraph.
#   ```` / ``` / ```` / footer / ```  — a closer must be at least as long as its opener.
#   ```make preflight``` is the gate.
#   footer
#   ```make build``` builds it. — no exotic markdown at all: a backtick fence's info
#                                  string may not contain a backtick, so these are
#                                  inline code spans in ONE paragraph.
#
# So an opener records its character and run length; a line closes it only with the
# SAME character, AT LEAST as many of them, and nothing but whitespace after the
# run; a backtick opener whose info string carries a backtick is not an opener.
#
# UNTERMINATED BLOCKS FAIL CLOSED. Markdown renders an unclosed fence as code to
# the end of the document, so honouring one would let a single stray line suppress
# every check beneath it. Ending the scan still inside a block strips nothing.
# Tracking the opener rather than counting markers also makes NESTED documentation
# work: a ```` block quoting a ``` example is one block, where a parity count saw
# three markers and failed closed on the very shape needed to document this rule.
#
# A fence may be indented up to three spaces (markdown's own rule); at four it is
# an indented code block, and a tab-led line is not a fence either. Both stay
# unstripped, which is the conservative direction at DOCUMENT level. Inside a list
# item it is not conservative at all and runs BOTH ways: a first-level `- ` item's
# content sits at column 2, so a fence there is under the limit and IS stripped
# (the hole above); nested deeper it is over the limit and is NOT stripped (the
# usability complaint). iss-270 records both directions and the decision to accept
# them. Do NOT "fix" this by relaxing the indent limit: that widens the
# under-rejection hole while appearing to fix the complaint. Forcing openers to
# column 0 was tested and leaks too — under-recognising an opener is not
# conservative, because markdown then closes its block at a line this matcher
# treats as the opener, shifting the whole span.
strip_fenced_blocks() {
	awk '
		# fenceparse fills f[] with the marker character, its run length and the
		# text after the run, or returns 0 when the line cannot open or close a
		# fence at all.
		function fenceparse(l, f,   t, indent, c, n) {
			t = l
			sub(/^ +/, "", t)
			indent = length(l) - length(t)
			if (indent > 3) return 0
			c = substr(t, 1, 1)
			# Load-bearing for TERMINATION, not only for correctness: on an
			# empty line c is "", and substr() past the end also returns "", so
			# the run counter below would never stop. Removing this line hangs
			# the gate rather than failing a case, which is a mode no corpus can
			# express — found the hard way.
			if (c != "`" && c != "~") return 0
			n = 0
			while (substr(t, n + 1, 1) == c) n++
			if (n < 3) return 0
			f["char"] = c
			f["len"] = n
			f["rest"] = substr(t, n + 1)
			return 1
		}
		function blank(s) { gsub(/[ \t\r]/, "", s); return s == "" }
		{
			line[NR] = $0
			# An HTML block changes what the lines after it mean, and this
			# matcher has no model of one. Rather than guess, refuse to strip
			# anything from a document containing one. Striking LESS can only
			# over-reject, never hide a footer, so this guard is safe by
			# construction.
			t = $0
			sub(/^ +/, "", t)
			if (length($0) - length(t) <= 3 && substr(t, 1, 1) == "<") html = 1
		}
		END {
			if (html) {
				for (i = 1; i <= NR; i++) print line[i]
				exit
			}
			inside = 0
			for (i = 1; i <= NR; i++) {
				if (!inside) {
					if (!fenceparse(line[i], f)) continue
					# A backtick opener may not carry a backtick in its info
					# string; such a line is an inline code span, not a fence.
					if (f["char"] == "`" && index(f["rest"], "`") > 0) continue
					inside = 1
					openchar = f["char"]
					openlen = f["len"]
					drop[i] = 1
					continue
				}
				drop[i] = 1
				if (fenceparse(line[i], f) && f["char"] == openchar &&
					f["len"] >= openlen && blank(f["rest"])) inside = 0
			}
			# Unterminated: strip nothing.
			if (inside) {
				for (i = 1; i <= NR; i++) print line[i]
				exit
			}
			for (i = 1; i <= NR; i++) if (!drop[i]) print line[i]
		}
	'
}

# check_ident refuses a MACHINE git identity in one role (author or committer) of
# one commit; a human is the author of record, and machine assistance is disclosed
# by the trailer, never by the identity fields the contributor graph reads.
#
# Ownership: this identity half is itd-131's (the managed-repo identity gate,
# which flags the same list before the first commit); the message half below —
# trailer, footer, co-author — is itd-91's. Neither claims the other's pass.
#
# Returns non-zero when it refuses, so the caller can leave the message alone: a
# machine-authored commit has no trailer, and reporting that too would hand back
# the wrong remedy. "Add an Assisted-by: line" is not the fix for a dependency
# bump; landing it as a human is.
check_ident() {
	local label="$1" role="$2" name="$3" mail="$4" kind=""
	if grep -Eiq "$AI_IDENT_NAME_RE" <<<"$name" ||
		grep -Eiq "$AI_IDENT_MAIL_RE" <<<"$mail"; then
		kind="an AI"
	elif grep -Eiq "$MACHINE_NAME_RE" <<<"$name" ||
		grep -Eiq "$MACHINE_MAIL_RE" <<<"$mail" ||
		grep -Eiq "$MACHINE_NAME_WORD_RE" <<<"$name" ||
		grep -Eiq "$MACHINE_LOCAL_WORD_RE" <<<"$mail"; then
		kind="a machine"
	elif [ "$role" = author ] && grep -Eiq "$AUTHOR_ONLY_MAIL_RE" <<<"$mail"; then
		kind="a machine"
	else
		return 0
	fi
	echo "check-attribution: $label has $kind $role identity: $name <$mail>" >&2
	note "The human is the author of record (AGENTS.md); the contributor graph is built"
	note "from these identity fields, so a machine here asserts an authorship the tool"
	note "does not hold. Fix the commit identity (git commit --amend --reset-author with"
	note "user.name/user.email set to the human) and disclose any assistance in the"
	note "trailer: Assisted-by: <Vendor>:<model-version>"
	note "The one admitted machine is the dependency bot declared in"
	note ".abcd/config/dependency-bot.conf, on a commit inside the bound it states;"
	note "any other bot's change is landed by a human, not merged as authored."
	fail=1
	return 1
}

# check_text applies both halves to one artefact: the banned footer must be
# absent, and the trailer must be present. The caller decides whether fenced
# quotation was removed first: the body arm strips, the commits arm does not (see
# strip_fenced_blocks).
#
# A third argument, waive-trailer, drops only the missing-trailer refusal: the
# commits arm passes it for the declared dependency bot inside its bound, whose
# message the bot writes and which has nothing to disclose. The footer, the
# co-authorship ban and the abcd-label shape still apply to that message.
check_text() {
	local label="$1" text="$2" waive="${3:-}"
	# Normalise CRLF to LF first. A pull-request body authored or edited in the
	# GitHub web UI arrives with \r\n line endings, and the $-anchored trailer and
	# None presence checks below would otherwise read a valid final line as
	# "Assisted-by: ...\r" — the \r sits between the value and the $ anchor — and
	# false-red the required gate on a PR that carries the trailer correctly. The
	# ban regexes are unanchored at line end and so are unaffected; the commits arm
	# is already LF (git normalises %B), so this is a no-op there.
	text="$(printf '%s' "$text" | tr -d '\r')"
	if grep -Eq "$GENERATED_RE" <<<"$text"; then
		echo "check-attribution: $label carries a tool's default 'generated with' footer" >&2
		note "A 'Generated with <tool>' footer names a tool outside the two credit surfaces"
		note "AGENTS.md sanctions (the README badge and ACKNOWLEDGEMENTS.md). Replace it with"
		note "the trailer: Assisted-by: <Vendor>:<model-version>"
		fail=1
		return
	fi
	if grep -Eq "$COAUTHOR_RE" <<<"$text"; then
		echo "check-attribution: $label carries a 'Co-authored-by:' trailer" >&2
		note "abcd never uses Co-Authored-By: for AI — it asserts an authorship the tool does"
		note "not hold and inflates the contributor graph. Disclosure goes in the kernel"
		note "trailer instead: Assisted-by: <Vendor>:<model-version>"
		note "(This refuses human co-authorship too. abcd has no DCO and requires no"
		note "Signed-off-by: inbound = outbound MIT (adr-43), so there is no such trailer to"
		note "keep; if a human co-author case arrives, COAUTHOR_RE in this script is the line to revisit.)"
		fail=1
		return
	fi
	# A trailer naming abcd must be the one form abcd writes. Read into a
	# variable rather than piped into `grep -q`: an early exit there would
	# SIGPIPE the first grep, and under pipefail the refusal would read as a pass.
	local bad_abcd
	bad_abcd="$(grep -E "$ABCD_ANY_RE" <<<"$text" | grep -Ev "$ABCD_RE" || true)"
	if [ -n "$bad_abcd" ]; then
		echo "check-attribution: $label has a malformed abcd label" >&2
		note "The abcd label has one form: Assisted-by: abcd:<version>, where <version>"
		note "is dev or a release version (v1.2.3). abcd writes it on the commits it"
		note "composes from record facts; it is not a free-text slot, and a person or"
		note "a model never claims it for text they wrote."
		fail=1
		return
	fi
	[ "$waive" != waive-trailer ] || return 0
	if ! grep -Eq "$TRAILER_RE" <<<"$text" && ! grep -Eq "$NONE_RE" <<<"$text" &&
		! grep -Eq "$ABCD_RE" <<<"$text"; then
		echo "check-attribution: $label has no 'Assisted-by:' trailer" >&2
		note "Add a final line in one of the three accepted forms:"
		note "  Assisted-by: <Vendor>:<model-version>   a model assisted, for example"
		note "      Assisted-by: Claude:claude-opus-5  or  Assisted-by: Claude:claude-opus-5[1m]"
		note "  Assisted-by: None                       no AI assisted this artefact"
		note "  Assisted-by: abcd:<version>             abcd composed it from record facts"
		note "      (written by abcd itself on the commits it composes; never typed by hand)"
		fail=1
	fi
}

case "${1:-}" in
commits)
	[ $# -eq 3 ] || usage
	base="$2"
	head="$3"
	# A range has a base, or there is nothing to judge it against: neither the
	# commits nor the bound.
	if ! base_sha="$(git rev-parse --verify -q "$base^{commit}")"; then
		echo "check-attribution: the range's base '$base' is not a commit here; there is no range to judge" >&2
		exit 2
	fi
	# The dependency-bot bound as the BASE holds it, never the tree under test
	# (see parse_dependency_bots above). Absent at the base, no bot is admitted;
	# anything there but a regular file, or a malformed one, ends the gate at
	# exit 2 (set -e carries the parser's status out of the assignment).
	DEP_DECL_SRC="$DEPENDENCY_BOT_DECL at ${base_sha:0:12}"
	decl_entry="$(git ls-tree --full-tree "$base_sha" -- "$DEPENDENCY_BOT_DECL")"
	case "$decl_entry" in
	"") ;;
	"100644 blob "*)
		decl_text="$(git cat-file blob "$base_sha:$DEPENDENCY_BOT_DECL")"
		DEP_DECL="$(parse_dependency_bots <<<"$decl_text")"
		;;
	*)
		echo "check-attribution: $DEP_DECL_SRC is not a regular file" >&2
		exit 2
		;;
	esac
	# Every commit, MERGES INCLUDED. The identity half is what needs them: a merge
	# commit carries an author and a committer like any other, and the contributor
	# graph counts them, so `--no-merges` here was a blind spot rather than an
	# exemption — 23f0a891 stands in main authored and committed as
	# `Claude <noreply@anthropic.com>`, arriving as a merge from an autonomous round
	# running with the tool's own git identity (iss-2609082001204831). The message
	# half still skips them, below.
	range="$(git rev-list "$base".."$head")"
	if [ -z "$range" ]; then
		echo "check-attribution: no commits in $base..$head — nothing to check"
		exit 0
	fi
	while IFS= read -r sha; do
		[ -n "$sha" ] || continue
		label="commit ${sha:0:12} ($(git show -s --format='%s' "$sha" | cut -c1-50))"
		{
			IFS= read -r author_name
			IFS= read -r author_email
			IFS= read -r committer_name
			IFS= read -r committer_email
			# A root commit's %P is empty, and the here-string drops the
			# trailing newline, so this read meets end of input: `|| true`
			# keeps `set -e` from ending the gate silently on a parentless
			# commit (a reservation's create is one).
			IFS= read -r parents || true
		} <<<"$(git show -s --format='%an%n%ae%n%cn%n%ce%n%P' "$sha")"
		# The outbound check runs on EVERY commit in the range, before both
		# `continue`s below, and that reach is deliberate on both counts.
		#
		# Before the identity `continue`: a machine-authored commit is still a
		# commit whose message may carry a live session URL, and the reason that
		# continue exists — "add a trailer" is the wrong remedy for a bot — says
		# nothing about a leak.
		#
		# Before the merge `continue`: a merge commit's message is exempt from the
		# TRAILER rule because the forge composes it, and that exemption does not
		# transfer. A squash merge's body is the branch's commit messages and a merge
		# commit's body can carry the pull-request description, so a forge-composed
		# message is one of the places a leaked session URL actually lands — and
		# there is no reading under which "the forge wrote it" makes a live handle
		# acceptable.
		check_outbound "commit ${sha:0:12}" "$(git show -s --format='%B' "$sha")"
		ident_ok=1
		dep_bot=0
		# The declared dependency bot, inside its bound, is admitted as the
		# author, and as the committer when it is that too; any other committer
		# is judged as usual. Outside the bound the bot is refused like any
		# machine, with the clause it broke named first.
		if is_dependency_bot "$author_name" "$author_email"; then
			if in_dependency_bound "$sha" "$author_name" "$parents"; then
				dep_bot=1
			fi
		fi
		if [ "$dep_bot" -eq 0 ]; then
			check_ident "$label" author "$author_name" "$author_email" || ident_ok=0
		fi
		if [ "$dep_bot" -eq 0 ] || [ "$committer_name" != "$author_name" ] || [ "$committer_email" != "$author_email" ]; then
			check_ident "$label" committer "$committer_name" "$committer_email" || ident_ok=0
		fi
		[ "$ident_ok" -eq 1 ] || continue
		# A merge commit's MESSAGE is exempt: `Merge pull request #N from …` is
		# composed by the forge, not authored here, and carries no trailer of its
		# own. Its identity was read above, which is the half that was missing.
		case "$parents" in
		*" "*) continue ;;
		esac
		if [ "$dep_bot" -eq 1 ]; then
			check_text "$label" "$(git show -s --format='%B' "$sha")" waive-trailer
		else
			check_text "$label" "$(git show -s --format='%B' "$sha")"
		fi
	done <<<"$range"
	;;
body)
	[ $# -eq 2 ] || usage
	[ -f "$2" ] || {
		echo "check-attribution: no such file: $2" >&2
		exit 2
	}
	# The body is markdown a forge renders, so a fenced block reads as an example.
	check_text "the pull-request body" "$(strip_fenced_blocks <"$2")"
	# The outbound check reads the UNSTRIPPED body, and that difference from the
	# line above is the point rather than an oversight.
	#
	# The fence concession exists so the repository can DOCUMENT the footer shape it
	# bans: a fenced `Generated with [...]` is an example, and a gate that cannot be
	# written about is a gate people route around. That argument has no counterpart
	# for a session URL. A fenced session URL is not an illustration of one — it IS
	# one: the forge renders it, stores it in the pull request's edit history, and it
	# stays live. Nor is the escape needed in order to write about the rule, because
	# the opacity classifier already passes every documentation slug
	# (".../session-management-guide") — that is what the classifier is for. Granting
	# the fence here would add a one-line bypass to the only half of this gate whose
	# subject is a live credential.
	check_outbound "the pull-request body" "$(cat "$2")"
	;;
identity)
	[ $# -eq 4 ] || usage
	# Each role is spelled out rather than passed on as "$2": the shell guard
	# reads a variable argument after a function's name as a word that could
	# run anything, and this arm takes only the two roles anyway.
	case "$2" in
	author) check_ident "the author identity" author "$3" "$4" || true ;;
	committer) check_ident "the committer identity" committer "$3" "$4" || true ;;
	*) usage ;;
	esac
	;;
*)
	usage
	;;
esac

if [ "$fail" -ne 0 ]; then
	echo "check-attribution: FAILED — see AGENTS.md § Attribution and acknowledgements" >&2
	exit 1
fi
echo "check-attribution: clean"
