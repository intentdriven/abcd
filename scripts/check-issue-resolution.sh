#!/usr/bin/env bash
# Deterministic gate for abcd's issue-resolution convention (AGENTS.md, the
# issue ledger under .abcd/work/issues/).
#
# `abcd capture resolve` exists and works. Nothing anywhere could fail when it
# was not run, so an issue that had in fact been fixed stayed in open/ until a
# human remembered, and a forgotten one left no marker to find it by: 328
# issues in resolved/ against 78 carrying resolved_by when this was measured.
# The resolution convention has no denominator of its own, because a
# fixed-but-unresolved issue is indistinguishable from an open one. Prose is not
# the missing piece; a check that fails closed is (iss-2608241347321757).
#
# The mechanic that forced the forgetting is resolved_by.commit. Every other
# field in a resolution is knowable while the record is being edited; the fixing
# commit's sha is not, because the record and the fix are the same change. That
# defers stamping past merge, and a deferred step is the one that gets dropped.
# So the gate's job is to make the resolution land INSIDE the change that fixes
# the issue, where no later step exists to forget.
#
# The checks:
#
#   RS001  A `Resolves: iss-N` trailer in the range must be accompanied by that
#          issue ENTERING resolved/ or wontfix/ in the same range — whether it
#          moved out of open/ or was captured and resolved in the same change. A
#          commit that says it resolves an issue and lands the record in no
#          terminal folder is the exact drift this gate exists to stop.
#          The refusal names the shape it can prove (iss-2609012023256534): a
#          record already terminal at the base — the stale-branch shape, where a
#          rebase is the remedy and "resolve it" is not — is told apart from a
#          record left open, one the head tree lacks, and an id with no record;
#          and a record a competitor made terminal while a merge-queue entry
#          waited is told apart from one terminal before the branch was cut
#          (iss-2609091433422134).
#          Where the record became terminal at the base after the declaring
#          commit's own fork point, RS001 and RS005 name both ways out: the
#          rebase, and a revert that keeps the branch's commits
#          (iss-2612232158296143).
#
#   RS002  A resolved_by.commit sha ADDED in the range must name a commit that
#          exists and is reachable from the head being pushed. The --commit flag
#          checks the same against the HEAD it writes on, but a stamp written
#          by hand reads exactly like a good one.
#
#   RS004  A commit message, or a pull-request title/body, that NAMES an iss-N
#          must declare its relation to it: `Resolves: iss-N` (this change fixes
#          it — RS001 then requires the record to move in the same change) or
#          `Refs: iss-N` (touched, not fixed — informational, demanding nothing
#          of the ledger). A bare mention is refused before the merge.
#          This is iss-2609100507421759's half that a gate can hold. Four fixed
#          issues sat open in a managed repository's ledger because the only
#          evidence of their fix was commit prose the ledger never reads; a
#          mention that must declare itself turns that prose into a signal both
#          this gate and `abcd capture mentions` can read. `Refs:` is
#          deliberately NOT a resolution: it is the escape that keeps the rule
#          honest, so a commit that merely touches an issue's ground is not
#          pushed into claiming a fix it did not make.
#
#          Its message half also runs alone, `message <file>` (`-` for the
#          standard input), which the committed commit-msg hook calls so a
#          bare mention is refused at the commit rather than by the preflight
#          that runs this gate over the range tens of minutes later
#          (iss-2610241424265464); and the shell guard holds a pull
#          request's title and body to it before gh posts them
#          (internal/core/issuemention, tied to this file by a test).
#
#          SCOPE. RS004 judges COMMIT MESSAGES and PULL-REQUEST TITLES/BODIES,
#          and nothing else. An id written in the BODY OF A RECORD is a
#          different surface with its own rule — `prose_citation_resolves`, in
#          internal/core/lint — because a record citing another record is making
#          a reference, not claiming to have changed anything. The gate is also
#          only the forward-looking half: it runs before a merge and cannot
#          reach the history a repository already has, which is what the
#          read-only `abcd capture mentions` listing reads.
#
#   RS005  A `Delivers: itd-N` trailer in the range must be accompanied by that
#          intent ENTERING .abcd/development/intents/shipped/ in the same range
#          (itd-2609111003026787) — the intent-store twin of RS001. `abcd spec
#          close` ships an intent as its close-hook, on the close after which no
#          open spec names it, and nothing runs that close for anyone: 61 planned
#          intents sat with their specs open when this was measured, and an
#          intent whose work is on main with its spec open ships with no
#          changelog line while the cut exits 0 (iss-2609091642508005). Nothing
#          here infers that work is live; the author declares it and the rule
#          holds the declaration, so a change naming no delivery is refused
#          nothing and the standing backlog is out of reach by design. The
#          trailer means "this change FINISHES the intent", not "contributes to
#          it". The refusal names the cause it can prove, in RS001's shape: an
#          id with no record, a branch that predates the record, an intent
#          already shipped, a draft or superseded record, a planned intent with
#          no spec to close, and — the ordinary case — every spec still open
#          that names it, each with its `abcd spec close`. A `Delivers:` line
#          that names an id the rule cannot read (a spec id, the wrong case) is
#          refused too, since an author who wrote it believes it armed; a line
#          naming no id-shaped token is prose, and passes.
#
#   RS006  A record entering resolved/ or wontfix/ in the range whose resolution
#          names a Go test (TestX) must name one some _test.go file defines at
#          the head (iss-2609020716579024). Records already terminal are not
#          re-read: a test renamed after the fact does not falsify a note.
#
#   RS007  A record that stands in resolved/ or wontfix/ at a merge base of
#          the base and the head must not stand in open/ at the head
#          (iss-2612240200150552). A branch that holds the base's closing, takes
#          back a closing of its own and merges again meets no conflict: only its
#          side changed the record, so the record stays open and no declaration
#          in the range is left unmet. The ways past are a commit of the range
#          that moves the record back to open/ and is a `git revert` of a
#          closing already on the base, or names it on a `Refs:` line; a revert
#          that only takes back a closing made in the same range is neither.
#          Closed is read at the merge bases, never at the base's tip: a branch
#          cut before a closing holds the record open and never touched it.
#          A record the base's tip holds open is passed, since the merge gives
#          open either way.
#
#   RS003  Every resolved_by.commit already in the ledger must still be
#          reachable. This is the drift detector, and it is not hypothetical:
#          the repository allows merge, squash AND rebase, the method is a
#          per-pull-request choice, and under squash or rebase a cited branch
#          sha is rewritten out of existence. All 76 stamps were reachable when
#          this landed; RS003 is what notices the day one is not.
#
# Usage:
#   check-issue-resolution.sh commits <base-ref> <head-ref>   # RS001 + RS002 + RS004 + RS005 + RS006 + RS007
#   check-issue-resolution.sh ledger [<ref>]                  # RS003 (default HEAD)
#   check-issue-resolution.sh pr <title-file> <body-file>     # RS004 on the PR form
#
# Exit 0 clean, 1 a violation, 2 a usage/environment fault.
set -euo pipefail

# Every scan below is over BYTES, not characters, so the whole script runs in the
# C locale. Under a UTF-8 locale a line carrying an invalid byte — a Latin-1
# accent from an editor that never converted, in a commit message or a pull-request
# body — is dropped ENTIRELY by grep (verified on BSD grep) and rejected outright
# by tr, so the mention on that line passes unseen and the gate reports a clean
# pass on the artefact it could not read. Nothing here is language-aware: the ids
# are ASCII and the declaration keywords are ASCII, so there is nothing a locale
# could usefully decide. Set once, at the top, so a scan added later inherits it.
export LC_ALL=C

# Resolve every path from the repository root, like the sibling gate
# check-reviews.sh. ISSUES_DIR and the git pathspecs below are relative, and a
# git pathspec is matched against the current directory — so run from a
# subdirectory the diff and ls-tree match nothing and the gate reports a clean
# pass having scanned zero records. cd first, so cwd cannot disarm it.
#
# Every git probe below is fail-closed: `cd "$(...)"` collapses to a successful
# `cd ""` when the substitution fails under errexit, and a swallowed git error
# reads exactly like an empty ledger — a gate that cannot tell them apart is a
# false green (git refuses a repo entirely on e.g. dubious ownership, so the
# fault is reachable from make preflight, not just a broken cwd).
rc=0
toplevel="$(git rev-parse --show-toplevel 2>&1)" || rc=$?
if [ "$rc" -ne 0 ]; then
	echo "check-issue-resolution: not a readable git repository (git rev-parse --show-toplevel exit $rc) — refusing rather than reporting a vacuous pass:" >&2
	echo "$toplevel" >&2
	exit 2
fi
cd "$toplevel"

# Every git call below lists or addresses paths, and git C-quotes a path holding
# a non-ASCII byte by default ("…/iss-998-\303\251.md", quotes included). A
# locator reading that unquoted takes the opening quote as the status folder,
# a `git show ref:path` on it finds nothing, and the gate degrades silently for
# exactly the records whose slug carries an accent (iss-2609012047552618). One
# wrapper turns quoting off for the whole script rather than per call, so a
# call added later cannot reintroduce it.
git() {
	command git -c core.quotePath=false "$@"
}

ISSUES_DIR=".abcd/work/issues"
# STATUS_DIRS is the ledger's status-directory list. The shell cannot import Go,
# so this is the second and LAST spelling of internal/core/issueschema's
# StatusDirs, pinned to it by TestIssueResolutionGateScopesToStatusDirs.
#
# The scan is scoped to these three rather than to the ledger root because the
# root holds sibling record families — readings/<run-id>/,
# dispositions/<item-id>/, admissions/<run-id>/ and surprises/ — whose files are
# not issue records, and the list of them grows. RS001 already
# matched only the terminal folders; RS002 and RS003 did not, and would read a
# `commit:`-shaped line out of one of those records as a resolution stamp.
STATUS_DIRS=(open resolved wontfix)
STATUS_PATHSPECS=()
for status_dir in "${STATUS_DIRS[@]}"; do
	STATUS_PATHSPECS+=("$ISSUES_DIR/$status_dir")
done
# The `Resolves:` trailer RS001 judges. Its id half is a comma-separated LIST, in
# step with DECLARE_RE below: one line may resolve several records, and every id
# on it is a declared resolution RS001 holds to the same move requirement. The ids
# are taken back out of the line with a second scan rather than from a capture
# group, because ERE has no repeated-group capture.
TRAILER_RE='^Resolves:[[:space:]]+iss-[0-9]+([[:space:]]*,[[:space:]]*iss-[0-9]+)*[[:space:]]*$'

# RS004's two spellings, and the mention scanner they are checked against.
#
# DECLARE_RE is the whole declaration vocabulary: `Resolves:` and `Refs:`,
# nothing but the declaration on the line. The ids are a COMMA-SEPARATED LIST,
# because `Refs: iss-1, iss-2` is the conventional trailer shape and refusing it
# made an author write the trailer twice or — the failure the rule exists to
# close — drop the second id. The VOCABULARY stays closed at two spellings; only
# the id list widens. `Ref:`, `References:`, `See:` and `Related:` are near-misses, and
# admitting them would reopen the omission the rule closes — the same argument
# that closes the non-vendor values of `Assisted-by:` at two fixed forms, `None`
# and `abcd:<version>`, in check-attribution.sh. A near-miss therefore reads as what it is: an
# undeclared mention, refused with the spelling named in the remedy. So does a
# line in the right spelling that lists an issue beside an id of another family
# (`Refs: itd-146, iss-999`): the list widens over issue ids only, and the
# refusal names that near-miss (mixed_family_keyword) rather than leave its
# author looking for the declaration line the commit appears to carry.
#
# It shares TRAILER_RE's id shape rather than restating it, so the two rules
# cannot drift apart on what an id looks like: the `Resolves:` half of
# DECLARE_RE must match everything TRAILER_RE matches, or a commit RS001 judges
# would be a bare mention to RS004.
DECLARE_RE='^(Resolves|Refs):[[:space:]]+iss-[0-9]+([[:space:]]*,[[:space:]]*iss-[0-9]+)*[[:space:]]*$'

# MENTION_RE finds an id ANYWHERE in an artefact — subject line, prose body,
# trailer — because a mention is a mention wherever a reader meets it.
#
# The leading guard is a hand-rolled word boundary. POSIX ERE has none, `\b` is a
# GNU extension BSD grep does not share, and this gate runs on macOS as well as
# on CI: without the guard, `xiss-999` inside a longer token reads as a mention
# and the gate refuses a commit that names no record at all. The guard character
# is captured and stripped by the second grep rather than matched with a
# look-behind, which ERE also lacks.
MENTION_RE='(^|[^A-Za-z0-9])iss-[0-9]+'

# RS005's two stores. The shell cannot import Go, so these are the second
# spelling of intent.IntentsRelDir, intent.Buckets and spec.SpecsRelDir, pinned
# to them by TestIssueResolutionGateReadsTheIntentAndSpecStores. The intent
# lookups are scoped to the buckets for the reason STATUS_DIRS is: the store's
# root holds a README and other non-record files.
INTENTS_DIR=".abcd/development/intents"
INTENT_BUCKETS=(drafts planned shipped disciplines superseded)
SPECS_DIR=".abcd/development/specs"
INTENT_PATHSPECS=()
for bucket in "${INTENT_BUCKETS[@]}"; do
	INTENT_PATHSPECS+=("$INTENTS_DIR/$bucket")
done

# The `Delivers:` trailer RS005 judges: the intent id, as a comma-separated list
# in step with TRAILER_RE. `itd-[0-9]+` covers the sequential ids and the minted
# timestamp ids alike. It takes the INTENT id, never the spec id: the intent is
# the thing delivered, and a trailer that could name either store would be
# ambiguous about which one to look in.
DELIVERS_RE='^Delivers:[[:space:]]+itd-[0-9]+([[:space:]]*,[[:space:]]*itd-[0-9]+)*[[:space:]]*$'
# A line that reads as an attempt at the trailer: the word, whatever its case,
# then a colon (DELIVERS_LOOSE_RE), AND a record-id-shaped token anywhere in the
# value after that colon (DELIVERS_ID_SHAPED_RE). A line both match and
# DELIVERS_RE does not is refused rather than passed over: the author believes
# the declaration armed, and a gate that silently skipped it would be the
# omission the rule exists to close. The id-shaped token is what separates an
# attempt from prose: a wrapped body line can begin `deliver: that …`, and a
# change that declares no delivery is refused nothing (the intent's criterion
# 3), so a line naming no id is never a declaration. (Bracket classes, because
# bash 3.2 has neither ${var,,} nor nocasematch-safe portability here.)
DELIVERS_LOOSE_RE='^[Dd][Ee][Ll][Ii][Vv][Ee][Rr][Ss]?[[:space:]]*:'
DELIVERS_ID_SHAPED_RE='[A-Za-z]+-[0-9]+'

violations=0

# fail reports one violation. Every refusal passes through here, and several
# carry text the branch under judgement controls — a base-side commit subject in
# the stale-branch diagnosis, an unreadable delivery line quoted back — so control
# bytes are deleted before the message reaches a terminal or a CI log: an escape
# sequence in a commit subject is not the gate's to replay (iss-2609012047566360).
# Deleted rather than escaped, because the byte carries no meaning a reader needs;
# the refusal's own text is printable ASCII and loses nothing.
fail() {
	printf 'check-issue-resolution: %s\n' "$(printf '%s' "$1" | tr -d '[:cntrl:]')" >&2
	violations=$((violations + 1))
}

usage() {
	echo "usage: check-issue-resolution.sh commits <base-ref> <head-ref> | ledger [<ref>] | pr <title-file> <body-file> | message <file>|-" >&2
	exit 2
}

# merge_bases prints every merge base of two commits, one a line, and nothing
# where they have none. Two sides that each merged a third branch have more than
# one, and `git merge-base` without --all names only one of them, so a record is
# held closed where ANY of them holds it so. Exit 1 is git's "none"; anything
# higher is a fault, never read as none.
merge_bases() {
	local out rc=0
	out="$(git merge-base --all "$1" "$2")" || rc=$?
	case "$rc" in
	0) printf '%s\n' "$out" ;;
	1) ;;
	*)
		echo "check-issue-resolution: git merge-base failed for $1 and $2 (exit $rc) — refusing rather than reporting a vacuous pass" >&2
		exit 2
		;;
	esac
}

# plain_path returns 0 where a path is spelt as a record's is: every character
# one of A-Za-z0-9._/- and no part starting with '-'. A refusal names a record by
# its id where its file name is unusual, and says UNUSUAL_NAME.
plain_path() {
	case "$1" in
	*[!A-Za-z0-9._/-]* | -* | */-*) return 1 ;;
	esac
}
UNUSUAL_NAME="The record's file name holds characters no record name has, and a person has to look at the file."

# record_files is the one reading of which paths are records. It reads
# repository paths on stdin and prints "<id> <folder>" for each that is a record
# file of kind $1 (iss, itd or spc): a file sitting DIRECTLY in a folder of its
# store ($ISSUES_DIR, $INTENTS_DIR or $SPECS_DIR) and named <id>.md or
# <id>-<slug>.md. With a second argument `path` it prints "<id> <path>" instead,
# the form record_path, intent_path and open_specs_for look an id up by, so a
# lookup and a derivation cannot disagree on what a record is. The caller scopes
# the folders; the id is printed as the filename spells it, and an itd id is
# canonicalised by the caller through canon_itd. Anything else in a status
# folder names no record — a nested file (resolved/x/iss-1.md), a non-.md file
# (resolved/iss-4242.txt), a README — so it neither enters a folder nor,
# reverted, leaves one. Read from the basename alone, such a file satisfied a
# trailer by being added, and withdrew it by being reverted (iss-2609240646533487).
record_files() {
	local kind="$1" form="${2:-}" root
	case "$kind" in
	iss) root="$ISSUES_DIR" ;;
	itd) root="$INTENTS_DIR" ;;
	spc) root="$SPECS_DIR" ;;
	*)
		echo "check-issue-resolution: record_files: unknown record kind '$kind'" >&2
		exit 2
		;;
	esac
	awk -v root="$root/" -v kind="$kind" -v form="$form" '
		BEGIN { shape = "^[^/]+/" kind "-[0-9]+(-[^/]*)?\\.md$" }
		index($0, root) == 1 {
			rest = substr($0, length(root) + 1)
			if (rest !~ shape) next
			slash = index(rest, "/")
			name = substr(rest, slash + 1)
			match(name, "^" kind "-[0-9]+")
			id = substr(name, RSTART, RLENGTH)
			if (form == "path") print id " " $0
			else print id " " substr(rest, 1, slash - 1)
		}'
}

# record_id prints the id of the record file at path $2 of kind $1, or nothing
# when the path is not a record file (record_files).
record_id() {
	printf '%s\n' "$2" | record_files "$1" | cut -d' ' -f1
}

# ids_entering_closed prints every iss-N whose record ENTERS resolved/ or wontfix/
# across the range — the destination half of a resolution. A record moved from
# open/ shows as a rename (or, without rename detection, as an add into the
# terminal folder); a record captured and resolved in the same change shows as a
# plain add into the terminal folder. Both are honest resolutions and both are
# caught here. A record that only LEAVES open/ (a bare delete) enters nothing and
# is deliberately absent, so RS001 refuses a trailer that merely deletes.
#
# ENTERING means from outside: a record a MERGE BASE already holds in the very
# terminal folder it lands in enters nothing, whatever the diff shows
# (iss-2609012047551175). Keyed on the destination alone, a move BETWEEN terminal
# folders counted — so a stale branch whose base had since moved the record
# resolved/ -> wontfix/, or reslugged it inside resolved/, read the two-dot
# diff's rename back into place as this branch's resolution, and a trailer
# satisfied by a move it did not make passed silently. In both shapes the record
# lands where it already sat at the fork, so neither enters.
#
# The fork, never the base's tip, is the reference: an honest re-disposition on
# the branch — wontfix/ -> resolved/ of a record the base still holds in
# wontfix/ — lands in a folder the record did not sit in at the fork, and is
# this branch's own move. Asked of the base's tip, the record was "already
# terminal" and the true trailer was refused with a diagnosis naming a
# resolution before this commit. The merge base's listing is the test rather
# than the rename's source, because a move rewritten past rename detection
# arrives as a plain add and has no source to read. A trailer that enters
# nothing falls through to RS001's diagnosis. With no merge base (unrelated
# histories) nothing sat anywhere at the fork, and every landing enters.
ids_entering_closed() {
	local base="$1" head="$2" mbs="$3" terminal_at_mb="" open_at_mb="" reopened="" mb listing
	# `|| exit 2`: this runs inside the caller's command substitution, where
	# errexit is cleared, so a failed listing must end the subshell itself for
	# pipefail to carry it out.
	for mb in $mbs; do
		listing="$(terminal_folders "$mb")" || exit 2
		terminal_at_mb="$terminal_at_mb$listing"$'\n'
		listing="$(terminal_ids "$mb" "$ISSUES_DIR/open" "" iss)" || exit 2
		open_at_mb="$open_at_mb$listing"$'\n'
	done
	# A record the base's tip holds open, as one of the merge bases does, counts as
	# reopened on the base, so another merge base holding it closed does not stop
	# the closing entering. A merge base from before the closing holds it open too:
	# the closing then counts with no commit here making it (a queue entry refuses).
	listing="$(terminal_ids "$base" "$ISSUES_DIR/open" "" iss)" || exit 2
	reopened="$(grep -Fx -f <(printf '%s\n' "$open_at_mb") <<<"$listing" || true)"
	git diff --name-status --find-renames "$base".."$head" -- "${STATUS_PATHSPECS[@]}" |
		while IFS=$'\t' read -r status path dest; do
			local landed="" id
			case "$status" in
			R*) landed="$dest" ;;
			A) landed="$path" ;;
			esac
			case "$landed" in
			"$ISSUES_DIR/resolved/"* | "$ISSUES_DIR/wontfix/"*)
				id="$(record_id iss "$landed")"
				[ -n "$id" ] || continue
				if ! grep -qx "$id" <<<"$reopened" &&
					grep -qx "$id $(status_of "$landed")" <<<"$terminal_at_mb"; then
					continue
				fi
				printf '%s\n' "$id"
				;;
			esac
		done
}

# terminal_folders prints "iss-N <folder>" for every record ref holds in
# resolved/ or wontfix/ — the folder is what ids_entering_closed compares a
# landing against. rc-checked as terminal_ids is, for the same reason.
terminal_folders() {
	local ref="$1" listing rc=0
	listing="$(git ls-tree -r --name-only "$ref" -- "$ISSUES_DIR/resolved" "$ISSUES_DIR/wontfix" 2>&1)" || rc=$?
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git ls-tree failed at $ref (exit $rc) — refusing rather than reporting a vacuous pass:" >&2
		echo "$listing" >&2
		exit 2
	fi
	printf '%s\n' "$listing" | record_files iss | sort -u
}

# terminal_ids prints, one per line, the id of every record of kind $4
# (record_files) ref holds under the folders $2 and $3 ($3 may be empty): the
# terminal folders, or open/ for RS007. The listing is rc-checked: a git failure must not
# read as "nothing was terminal", which would re-open the hole this closes.
terminal_ids() {
	local ref="$1" d1="$2" d2="$3" kind="$4" listing rc=0
	if [ -n "$d2" ]; then
		listing="$(git ls-tree -r --name-only "$ref" -- "$d1" "$d2" 2>&1)" || rc=$?
	else
		listing="$(git ls-tree -r --name-only "$ref" -- "$d1" 2>&1)" || rc=$?
	fi
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git ls-tree failed at $ref (exit $rc) — refusing rather than reporting a vacuous pass:" >&2
		echo "$listing" >&2
		exit 2
	fi
	printf '%s\n' "$listing" | record_files "$kind" | cut -d' ' -f1 | sort -u
}

# record_path prints the ledger path of iss-N's record at ref — its status
# folder is the diagnosis RS001 needs — or nothing when the ref holds none. The
# id is compared whole, so iss-99 never answers for iss-999, and only a record
# file (record_files) answers: a nested resolved/x/iss-N.md is not the record,
# so it never diagnoses one as terminal. The first match wins, as before, and
# the listing is read to the end so no early exit hands git a SIGPIPE.
record_path() {
	local ref="$1" id="$2"
	git ls-tree -r --name-only "$ref" -- "${STATUS_PATHSPECS[@]}" 2>/dev/null |
		record_files iss path | awk -v id="$id" '!found && $1 == id { sub(/^[^ ]+ /, ""); print; found = 1 }' || true
}

# status_of prints the status folder (open, resolved, wontfix) a ledger path sits in.
status_of() {
	local path="${1#"$ISSUES_DIR"/}"
	printf '%s\n' "${path%%/*}"
}

# frontmatter_stamps prints "<path><tab><sha>" for each record under the given
# paths at ref that carries a resolved_by.commit stamp, reading the frontmatter
# ONLY: a sha quoted in the prose body is narrative, not provenance, so a record's
# scan stops at its closing delimiter. RS002 and RS003 share this so the two rules
# cannot drift apart on where a stamp lives. One git grep reads every record, where
# a git show per record cost RS003 about a minute over a ledger of thousands. The
# flags pin what a person's grep.* configuration could otherwise change, --text
# keeps a record holding a NUL from reading as a binary match, and -z prints each
# path verbatim. It exits as git grep does: 1 when no line matched anywhere.
frontmatter_stamps() {
	local ref="$1"
	shift
	git --literal-pathspecs grep --no-color --no-column --text --full-name -n -z -E \
		-e '^---$' -e '^[[:space:]]+commit:' "$ref" -- "$@" 2>/dev/null |
		LC_ALL=C tr '\0' '\t' |
		LC_ALL=C awk -v prefix="$ref:" '
			{
				tab = index($0, "\t")
				path = substr($0, length(prefix) + 1, tab - length(prefix) - 1)
				rest = substr($0, tab + 1)
				# git prints the line number after the path as "N:" or, with -z on
				# a newer git, "N" and a NUL, which tr made a tab.
				if (!match(rest, /^[0-9]+[\t:]/)) next
				line = substr(rest, 1, RLENGTH - 1) + 0
				text = substr(rest, RLENGTH + 1)
				if (path != current) { current = path; finished = 0 }
				if (finished) next
				if (text == "---") { if (line > 1) finished = 1; next }
				# Seven to 64 hex digits, spelt without an interval, which not
				# every awk reads.
				if (match(text, /[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]+/)) {
					print path "\t" substr(text, RSTART, RLENGTH > 64 ? 64 : RLENGTH)
					finished = 1
				}
			}'
}

# frontmatter_commit prints one record's resolved_by.commit sha at ref.
frontmatter_commit() {
	local ref="$1" path="$2"
	frontmatter_stamps "$ref" "$path" | cut -f2 || true
}

# landed_while_waiting prints the base-side commit ("<sha> <subject>") that put
# path where base holds it AFTER the branch carrying sha diverged from base, in
# the one shape the stale-branch probe cannot see: base an ANCESTOR of head. A
# merge-queue entry is that shape — its head is the would-be merge of the
# entry's base with the branch — so head..base is empty by construction, and a
# competitor that resolved (or shipped) the same record while the entry waited
# read as history from before the branch was cut (iss-2609091433422134). The
# walk that sees the landing starts at sha's own fork point. Prints nothing when
# base is not an ancestor of head, where the head..base probe already answers,
# or when the record already sat there at the fork point.
landed_while_waiting() {
	local sha="$1" base="$2" head="$3" path="$4" forks
	git merge-base --is-ancestor "$base" "$head" 2>/dev/null || return 0
	forks="$(merge_bases "$sha" "$base")" || exit 2
	[ -n "$forks" ] || return 0
	# Every fork point bounds the walk; a sha holds no space to split on.
	# shellcheck disable=SC2086
	git log -n1 --format='%h %s' "$base" --not $forks -- "$path" 2>/dev/null || true
}

# reachable reports whether sha names a real commit that ref can see. A sha that
# does not resolve at all and one that resolves but is unreachable are distinct
# faults, so they are reported separately rather than folded into "bad sha".
reachable() {
	local sha="$1" ref="$2"
	git cat-file -e "${sha}^{commit}" 2>/dev/null || return 2
	git merge-base --is-ancestor "$sha" "$ref" 2>/dev/null || return 1
	return 0
}

# declared_ids prints every iss-N an artefact DECLARES a relation to, one per
# line. The grep pair is the guard described at MENTION_RE: select the whole
# declaration lines first, then take the id out of them, so a `Resolves:` line
# mentioning a second id in a comment cannot declare it by accident.
declared_ids() {
	printf '%s\n' "$1" | grep -E "$DECLARE_RE" | grep -oE 'iss-[0-9]+' | sort -u || true
}

# mentioned_ids prints every iss-N an artefact NAMES, one per line, declarations
# included — the declaration lines are mentions too, and are cancelled by being
# matched in declared_ids rather than by being excluded here. Keeping the two
# scans independent is what makes `Refs: iss-1` + prose about iss-2 report iss-2
# alone.
mentioned_ids() {
	printf '%s\n' "$1" | grep -oE "$MENTION_RE" | grep -oE 'iss-[0-9]+' | sort -u || true
}

# check_mentions applies RS004 to one artefact: every id it NAMES must appear in
# a declaration. `declared` is passed in rather than derived, because a
# pull-request TITLE has no room for a trailer — its declaration lives in the
# body, and the two halves are judged against one declaration set.
check_mentions() {
	local label="$1" text="$2" declared="$3" id kw why
	for id in $(mentioned_ids "$text"); do
		grep -qx "$id" <<<"$declared" && continue
		why="."
		kw="$(mixed_family_keyword "$text" "$id")"
		if [ -n "$kw" ]; then
			why=": a $kw: line naming $id beside an id of another family is not a declaration; put the issue ids on a $kw: line of their own."
		fi
		fail "RS004 $label names $id without declaring its relation to it$why Add exactly one declaration line: 'Resolves: $id' if this change fixes it (RS001 then requires the record to enter $ISSUES_DIR/resolved/ or $ISSUES_DIR/wontfix/ in the same change), or 'Refs: $id' if it is touched but not fixed (informational; no ledger move required). Those two spellings are the whole vocabulary — 'Ref:', 'See:' and 'Related:' are not declarations."
	done
}

# mixed_family_keyword names the near-miss DECLARE_RE passes over in silence: a
# line in the vocabulary's own spelling, `Resolves:` or `Refs:`, that names the
# undeclared id beside an id of another record family (itd-, adr-, spc-, dcn-), such
# as `Refs: itd-146, iss-999`. It prints the keyword the line was written with,
# or nothing. The rule is unchanged — the id list widens over issue ids only, so
# such a line declares nothing (iss-2610090849280432) — but without this the
# refusal asks for a declaration line the commit appears to carry already, and
# never says why the line it carries did not count. The id is matched whole, so
# a line naming iss-9990 does not explain a refusal about iss-999.
mixed_family_keyword() {
	local text="$1" id="$2"
	printf '%s\n' "$text" |
		grep -E '^(Resolves|Refs):[[:space:]]' |
		grep -E "(^|[^A-Za-z0-9])$id([^0-9]|\$)" |
		grep -E '(^|[^A-Za-z0-9])(itd|adr|spc|dcn)-[0-9]+' |
		head -n 1 | sed -E 's/^(Resolves|Refs):.*/\1/' || true
}

# canon_itd prints an intent id in the one spelling the store's filenames use —
# leading zeros trimmed, textually — or nothing for an id with no number left
# (the allocator issues no zero id). recordid.CanonCitedID is the Go original;
# `itd-007` in a trailer or a back-link names the record filed as itd-7. A value
# that is not an intent id at all — `null`, a bare number — prints nothing and so
# matches nothing, which is SameID's fail-closed half.
canon_itd() {
	case "$1" in
	[Ii][Tt][Dd]-*) ;;
	*) return 0 ;;
	esac
	local n="${1#????}"
	case "$n" in
	"" | *[!0-9]*) return 0 ;;
	esac
	n="${n#"${n%%[!0]*}"}"
	[ -n "$n" ] && printf 'itd-%s\n' "$n"
	return 0
}

# ids_entering_shipped prints, canonically, every itd-N whose record ENTERS
# shipped/ across the range: a move out of planned/ (a rename, or an add without
# rename detection) or a record filed straight into shipped/. The mirror of
# ids_entering_closed, and as there a record that only leaves planned/ enters
# nothing — nor does one the base already holds in shipped/: a reslug inside
# shipped/ on the base's side reads, in the two-dot diff, as a rename back into
# shipped/, and must not satisfy a stale `Delivers:` (iss-2609012047551175's
# twin). The comparison is on the canonical id, so a zero-padded filename on
# either side is the same record.
ids_entering_shipped() {
	local base="$1" head="$2" shipped_at_base
	# `|| exit 2` for the reason ids_entering_closed gives.
	shipped_at_base="$(terminal_ids "$base" "$INTENTS_DIR/shipped" "" itd)" || exit 2
	shipped_at_base="$(printf '%s\n' "$shipped_at_base" | while IFS= read -r raw; do canon_itd "$raw"; done)"
	git diff --name-status --find-renames "$base".."$head" -- "${INTENT_PATHSPECS[@]}" |
		while IFS=$'\t' read -r status path dest; do
			local landed="" id
			case "$status" in
			R*) landed="$dest" ;;
			A) landed="$path" ;;
			esac
			case "$landed" in
			"$INTENTS_DIR/shipped/"*)
				id="$(canon_itd "$(record_id itd "$landed")")"
				[ -n "$id" ] || continue
				grep -qx "$id" <<<"$shipped_at_base" && continue
				printf '%s\n' "$id"
				;;
			esac
		done
}

# intent_path prints the store path of a canonical itd-N at ref, or nothing. The
# id is compared whole, zero padding admitted, so itd-7 never answers for itd-70,
# and only a record file (record_files) answers, as in record_path.
intent_path() {
	local ref="$1" id="$2"
	git ls-tree -r --name-only "$ref" -- "${INTENT_PATHSPECS[@]}" 2>/dev/null |
		record_files itd path | awk -v n="${id#itd-}" '
			!found { k = $1; sub(/^itd-0*/, "", k); if (k == n) { sub(/^[^ ]+ /, ""); print; found = 1 } }' || true
}

# bucket_of prints the lifecycle bucket an intent path sits in.
bucket_of() {
	local path="${1#"$INTENTS_DIR"/}"
	printf '%s\n' "${path%%/*}"
}

# frontmatter_field prints one scalar from a record's frontmatter at ref,
# unquoted, reading the frontmatter ONLY — as frontmatter_commit does, and for
# the same reason: a `intent:` line in a spec's prose is narrative.
frontmatter_field() {
	local ref="$1" path="$2" key="$3"
	git show "$ref:$path" 2>/dev/null |
		awk -v key="$key" 'NR==1{if($0!="---")exit;next} /^---$/{exit}
			index($0,key":")==1{v=substr($0,length(key)+2); gsub(/^[ \t"'"'"']+|[ \t"'"'"']+$/,"",v); print v; exit}' || true
}

# open_specs_for prints every spc-N in the spec store's open/ at ref whose own
# `intent:` back-link names the canonical itd-N. The back-link, not the intent's
# scalar spec_id, is the source of truth for which specs realise an intent
# (adr-2609151513118583): a remainder spec is named by nothing on the intent.
# Only a spec file (record_files) counts: a nested open/x/spc-N.md is not an
# open spec, so it never tells a delivery to close one. An open/ holding no
# spec at all is an answer (none), not an error — record_files prints nothing
# and exits 0 — while a git failure still fails the pipeline, because a
# swallowed git error reads exactly like an empty store.
open_specs_for() {
	local ref="$1" id="$2" spc f back
	git ls-tree -r --name-only "$ref" -- "$SPECS_DIR/open" 2>/dev/null | record_files spc path |
		while IFS=' ' read -r spc f; do
			back="$(frontmatter_field "$ref" "$f" intent)"
			[ "$(canon_itd "$back")" = "$id" ] || continue
			printf '%s\n' "$spc"
		done
}

# keeping_commits prints what a refusal of a record that became terminal at the
# base after the declaring commit's fork point says beside its rebase: the way
# that keeps the branch's commits. A branch built from merges cannot take the
# rebase, which rewrites every commit its reviews and receipts name
# (iss-2612232158296143). One helper, so the refusals cannot drift apart. Only
# the form that fits is printed, by whether the head holds the base's closing
# already: $held is the record's path at the merge base when it is terminal
# there, else empty. With the closing merged, `git revert` and then a merge of
# the base would reopen the record with no conflict. $path is the record's path
# at the base, $back the folder it goes back to. A revert withdraws a declaration
# only where the declaring commit's own diff moved the record (ids_withdrawn), so
# each form says so rather than promise a way that would be refused again.
keeping_commits() {
	local sha="$1" id="$2" base="$3" held="$4" path="$5" back="$6"
	local start=" To keep the commits instead: merging $base alone does not cure this"
	local end="At the end, check that $base's copy of the record stands at $path, with none in $back/."
	if ! plain_path "$path" || ! plain_path "$held"; then
		printf '%s' " $UNUSUAL_NAME"
		return 0
	fi
	if [ -n "$held" ]; then
		printf '%s' "$start, and $base's closing is merged here already. Make one commit that moves $held back to $back/ and holds the lines 'This reverts commit $sha.' and 'Refs: $id', then a second commit that takes $base's copy again. This withdraws the line only where ${sha:0:12} itself moved $id into ${held%/*}/; neither commit declares $id again. $end"
	else
		printf '%s' "$start. Run 'git revert $sha', keeping that commit's other changes and the line 'This reverts commit $sha.' in the message, and add the line 'Refs: $id' to that message, so that the record is back in $back/; then merge $base and keep its copy of the record. This withdraws the line only where ${sha:0:12} itself moved $id into a terminal folder; no commit of this way declares $id again. $end"
	fi
}

# check_delivery applies RS005 to one declared, canonical itd-N from commit sha.
# $shipped is the set of ids entering shipped/ in the range.
check_delivery() {
	local sha="$1" id="$2" base="$3" head="$4" shipped="$5" behind="$6" mbs="$7"
	grep -qx "$id" <<<"$shipped" && return 0
	local says="RS005 commit ${sha:0:12} declares 'Delivers: $id', but"
	local head_path base_path base_bucket=""
	head_path="$(intent_path "$head" "$id")"
	base_path="$(intent_path "$base" "$id")"
	[ -n "$base_path" ] && base_bucket="$(bucket_of "$base_path")"
	if [ -z "$head_path" ] && [ -n "$base_path" ]; then
		fail "$says $id has no record at $head, while $base holds it in $INTENTS_DIR/$base_bucket/ — this branch predates the record. Rebase onto $base, then close its spec in this change (abcd spec close <spc-N>) if it is still planned there, or drop the trailer if it has already shipped."
		return 0
	elif [ -z "$head_path" ]; then
		fail "$says $id has no record at $head or at $base. Check the id — the trailer names the intent this change delivers, never its spec — or drop the trailer."
		return 0
	fi
	if [ "$base_bucket" = shipped ]; then
		# The stale-branch split RS001 draws, for the same reason: whether there
		# is any way but dropping the trailer turns on WHEN the record reached
		# shipped/, asked of the declaring commit's own fork point. The placer is
		# the commit that added or renamed the path into place —
		# iss-2609012047566360, as RS001. A merge-queue collision is asked about
		# first: there the merge base IS base, so only the walk from sha's own
		# fork point can see a competitor that shipped the intent while the entry
		# waited.
		local landed forks fork mb path held="" at_fork="" keeping
		forks="$(merge_bases "$sha" "$base")" || exit 2
		for fork in $forks; do
			path="$(intent_path "$fork" "$id")"
			if [ -n "$path" ] && [ "$(bucket_of "$path")" = shipped ]; then
				at_fork=1
			fi
		done
		for mb in $mbs; do
			path="$(intent_path "$mb" "$id")"
			if [ -n "$path" ] && [ "$(bucket_of "$path")" = shipped ]; then
				held="$path"
			fi
		done
		if [ -n "$at_fork" ]; then
			fail "$says $id already sat in $INTENTS_DIR/shipped/ before this branch diverged from $base: the trailer names an intent delivered before this commit. Drop the trailer."
			return 0
		fi
		keeping="$(keeping_commits "$sha" "$id" "$base" "$held" "$base_path" "$INTENTS_DIR/planned")"
		landed="$(landed_while_waiting "$sha" "$base" "$head" "$base_path")"
		if [ -n "$landed" ]; then
			fail "$says $id already sits in $INTENTS_DIR/shipped/ at $base, placed there by $landed after this branch diverged from $base: another change delivered it while this change waited (a merge-queue collision), so it enters nothing in $base..$head. Rebase onto $base, reconcile this change with that one, and drop the trailer — the intent ships once, and $base already holds it shipped.$keeping"
		elif [ -z "$held" ]; then
			local placer placed_by="after this branch diverged"
			placer="$(git log -n1 --diff-filter=AR --format='%h %s' "$head".."$base" -- "$base_path" || true)"
			[ -n "$placer" ] && placed_by="by $placer"
			fail "$says $id already sits in $INTENTS_DIR/shipped/ at $base (placed there on $base's side $placed_by), and $head is $behind commit(s) behind $base: the delivery reached $base outside $base..$head, so this trailer describes work $base already holds. Rebase onto $base; if this commit survives the rebase, drop the trailer.$keeping"
		else
			fail "$says $id already sits in $INTENTS_DIR/shipped/ at $base: the closing came from $base's side and this branch has merged it since, so it enters nothing in $base..$head. Rebase onto $base; if this commit survives the rebase, drop the trailer.$keeping"
		fi
		return 0
	fi
	local bucket not_entering="$id does not enter $INTENTS_DIR/shipped/ in $base..$head"
	bucket="$(bucket_of "$head_path")"
	case "$bucket" in
	planned)
		local open_specs
		open_specs="$(open_specs_for "$head" "$id" | sort -u)"
		if [ -n "$open_specs" ]; then
			local list cmds n
			list="$(printf '%s\n' "$open_specs" | paste -sd, - | sed 's/,/, /g')"
			cmds="$(printf '%s\n' "$open_specs" | sed 's/^/abcd spec close /' | paste -sd';' - | sed 's/;/; /g')"
			n="$(printf '%s\n' "$open_specs" | grep -c .)"
			fail "$says $not_entering, and it sits in $INTENTS_DIR/planned/ with $n spec(s) still open that name it ($list). Close them in this change ($cmds) — the intent ships on the close after which no open spec names it, and the trailer means this change finishes it — or drop the trailer."
		else
			local spec_id
			spec_id="$(frontmatter_field "$head" "$head_path" spec_id)"
			case "$spec_id" in
			"" | null | "~")
				fail "$says $not_entering, and it sits in $INTENTS_DIR/planned/ with no spec to close (spec_id: null, and no open spec names it), so no close can ship it. Give it a spec first, or drop the trailer."
				;;
			*)
				# The field is printed, and its spec called closed, only where it
				# reads as a spec id.
				case "${spec_id#spc-}" in
				"$spec_id" | "" | *[!0-9]*)
					fail "$says $not_entering, and it sits in $INTENTS_DIR/planned/ with a spec_id that is no spec id, and no open spec names it. Repair the field so that it names the spec, or drop the trailer."
					return 0
					;;
				esac
				fail "$says $not_entering, and it sits in $INTENTS_DIR/planned/ although no open spec names it (its spec $spec_id is closed) — the shape the release cut refuses as a stale intent. Move it to $INTENTS_DIR/shipped/ in this change, with its impact declared, or drop the trailer."
				;;
			esac
		fi
		;;
	drafts)
		fail "$says $not_entering, and it sits in $INTENTS_DIR/drafts/: it has not been planned, so it has no spec to close. Plan it (abcd intent plan $id) and close its spec in this change, or drop the trailer."
		;;
	superseded)
		fail "$says $not_entering, and it sits in $INTENTS_DIR/superseded/: a superseded intent is replaced, not delivered. Name the intent that replaced it, or drop the trailer."
		;;
	disciplines)
		fail "$says $not_entering, and it sits in $INTENTS_DIR/disciplines/: a discipline is a standing rule with no spec and no shipped state. Drop the trailer."
		;;
	*)
		fail "$says $not_entering. Close its spec in this change (abcd spec close <spc-N>) or drop the trailer."
		;;
	esac
}

# reverts_named prints the full sha of every commit that commit r's message says,
# in git revert's own words, it reverts: the one reading of those lines. Each is
# a strict ancestor of r, which is true of every revert git writes (it names a
# commit that existed) and makes a cycle of hand-written "reverts" lines
# impossible, so withdrawn_by's recursion always ends. An abbreviated sha is
# resolved; one naming nothing is dropped.
reverts_named() {
	local r="$1" x full
	for x in $(git show -s --format='%B' "$r" | grep -E '^This reverts commit [0-9a-f]{7,64}' | grep -oE '[0-9a-f]{7,64}' || true); do
		full="$(git rev-parse -q --verify "${x}^{commit}" 2>/dev/null || true)"
		[ -n "$full" ] && [ "$full" != "$r" ] || continue
		git merge-base --is-ancestor "$full" "$r" 2>/dev/null || continue
		printf '%s\n' "$full"
	done
}

# revert_pairs prints "<reverting-sha> <reverted-sha>" for every non-merge commit
# in base..head that reverts ANOTHER commit of the same range
# (iss-2609240646533487). A pushed branch has no other way to take a declaration
# back: the trailer stays in the range after the revert takes the record back out
# of the terminal folder, and without this the only exit was a new branch and a
# new pull request. A commit outside the range withdraws nothing.
revert_pairs() {
	local base="$1" head="$2" range="$3" r full
	git log --no-merges --format=%H -E --grep='This reverts commit [0-9a-f]{7,64}' "$base".."$head" |
		while IFS= read -r r; do
			[ -n "$r" ] || continue
			for full in $(reverts_named "$r"); do
				grep -qx "$full" <<<"$range" || continue
				printf '%s %s\n' "$r" "$full"
			done
		done
}

# withdrawn_by prints every commit that reverts sha in the range and is not
# itself reverted there (a revert of a revert reinstates), and returns 0, or
# returns 1 when nothing does. Naming a commit is only the claim; which of its
# declarations the revert withdraws is decided by what the revert DID
# (ids_withdrawn).
withdrawn_by() {
	local sha="$1" pairs="$2" r found=1
	for r in $(printf '%s\n' "$pairs" | awk -v s="$sha" '$2 == s { print $1 }'); do
		if ! withdrawn_by "$r" "$pairs" >/dev/null; then
			printf '%s\n' "$r"
			found=0
		fi
	done
	return "$found"
}

# terminal_moves prints "<D|A> <folder> <id>" for every record commit c's OWN diff
# deletes from, or adds to, a terminal folder: an iss-N under resolved/ or
# wontfix/, or a canonical itd-N under shipped/. Renames are off, so a move reads
# as a delete plus an add, paired by id below. The one-commit form diffs c
# against its single parent (a root commit against the empty tree); a merge
# commit yields no lines. Given two revisions it diffs those instead: RS007 reads
# what a merge on the base brought to its first parent.
terminal_moves() {
	local c="$1" out rc=0
	out="$(git diff-tree --root --no-commit-id --name-status -r --no-renames "$@" -- \
		"$ISSUES_DIR/resolved" "$ISSUES_DIR/wontfix" "$INTENTS_DIR/shipped" 2>&1)" || rc=$?
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git diff-tree failed for ${c:0:12} (exit $rc) — refusing rather than reporting a vacuous pass:" >&2
		echo "$out" >&2
		exit 2
	fi
	printf '%s\n' "$out" | while IFS=$'\t' read -r status path; do
		local id="" folder=""
		case "$status" in
		D | A) ;;
		*) continue ;;
		esac
		case "$path" in
		"$ISSUES_DIR/resolved/"*) folder=resolved ;;
		"$ISSUES_DIR/wontfix/"*) folder=wontfix ;;
		"$INTENTS_DIR/shipped/"*) folder=shipped ;;
		esac
		case "$folder" in
		resolved | wontfix) id="$(record_id iss "$path")" ;;
		shipped) id="$(canon_itd "$(record_id itd "$path")")" ;;
		esac
		# An if, not `[ ] && printf`: a false test as the last command the
		# loop runs would become the loop's status, and a non-record file in a
		# terminal folder (a .gitkeep) listed last would end the gate at exit 2.
		if [ -n "$id" ]; then
			printf '%s %s %s\n' "$status" "$folder" "$id"
		fi
	done
}

# ids_taken_out prints "<folder> <id>" for each record commit r's OWN diff takes
# back out of its terminal folder: it leaves resolved/, wontfix/ or shipped/ and
# enters no terminal folder. This is the deed a withdrawal is judged on. The
# "This reverts commit" line is text anyone can type, and honoured on the text
# alone a commit that reverts nothing — one README line under a hand-written
# revert line — withdrew a `Resolves:` whose record never moved, so a fix
# without its resolution passed RS001. A `git revert` of a real resolution or
# delivery moves the record back out; a hand-written line over a commit that
# moves nothing takes nothing out, and the declaration stands to be judged. A
# move between terminal folders, or a reslug inside one, leaves the record
# terminal and takes nothing out.
ids_taken_out() {
	local moves
	moves="$(terminal_moves "$1")" || exit 2
	printf '%s\n' "$moves" |
		awk 'NF == 3 && $1 == "D" { d[$2 " " $3] = 1 } NF == 3 && $1 == "A" { a[$3] = 1 }
			END { for (k in d) { split(k, p, " "); if (!(p[2] in a)) print k } }' | sort -u
}

# ids_put_in prints "<folder> <id>" for each record commit c's OWN diff moves
# INTO a terminal folder it did not already sit in within that commit (a reslug
# inside the folder is not an entry).
ids_put_in() {
	local moves
	moves="$(terminal_moves "$@")" || exit 2
	printf '%s\n' "$moves" |
		awk 'NF == 3 && $1 == "A" { a[$2 " " $3] = 1 } NF == 3 && $1 == "D" { d[$2 " " $3] = 1 }
			END { for (k in a) if (!(k in d)) print k }' | sort -u
}

# ids_withdrawn prints the ids a live revert r withdraws from the commit sha it
# names: those r takes back out of a terminal folder that sha's OWN diff moved
# them into, folder by folder. Taking a record out is not enough on its own: a
# fix that declared `Resolves:` and moved nothing, a separate commit that moved
# the record into resolved/, and a revert of THAT move under a line naming the
# fix withdrew the fix's trailer, and the fix landed with its record open. Only
# a revert of the move the named commit itself made undoes that commit's
# declaration — which is what `git revert <sha>` of a real resolution does.
ids_withdrawn() {
	local r="$1" sha="$2" out put
	out="$(ids_taken_out "$r")" || exit 2
	[ -n "$out" ] || return 0
	put="$(ids_put_in "$sha")" || exit 2
	[ -n "$put" ] || return 0
	comm -12 <(printf '%s\n' "$out") <(printf '%s\n' "$put") | awk '{ print $2 }' | sort -u
}

# withdrawn_note reports, and returns 0 for, a declared id that a live revert of
# its commit takes back out of the terminal folder that commit moved it into; it
# returns 1 for any other.
withdrawn_note() {
	local rule="$1" sha="$2" decl="$3" id="$4" withdrawn="$5" w
	[ -n "$withdrawn" ] || return 1
	w="$(awk -v id="$id" '$1 == id && !seen { print $2; seen = 1 }' <<<"$withdrawn")"
	[ -n "$w" ] || return 1
	echo "check-issue-resolution: $rule commit ${sha:0:12}'s '$decl' is withdrawn: ${w:0:12} reverts it and takes $id back out of the terminal folder that commit moved it into"
	return 0
}

# moves_back_to_open returns 0 when commit $1's OWN diff takes iss-$2 out of
# resolved/ or wontfix/ and puts it in open/.
moves_back_to_open() {
	local c="$1" id="$2" taken added
	taken="$(ids_taken_out "$c")" || exit 2
	grep -qE "^(resolved|wontfix) $id\$" <<<"$taken" || return 1
	added="$(git diff-tree --root --no-commit-id --name-only -r --no-renames --diff-filter=A "$c" -- "$ISSUES_DIR/open")" || exit 2
	added="$(printf '%s\n' "$added" | record_files iss)" || exit 2
	grep -qx "$id open" <<<"$added"
}

# reopened_on_purpose returns 0 when a commit of base..head moves iss-$1 back to
# open/ and says so: it is a `git revert` of a closing already on the base, or it
# names the id on a `Refs:` line. A revert of a closing made in the range is
# neither: taking back what this range closed, a merge of the range that brought
# a closing in included, says nothing about the closing the merge base holds.
# Only a commit that holds the id or a revert line is read.
reopened_on_purpose() {
	local id="$1" base="$2" head="$3" commits c x msg refs put own of_base
	commits="$(git log --no-merges --format=%H -F --grep="$id" --grep='This reverts commit ' "$base".."$head")" || exit 2
	for c in $commits; do
		moves_back_to_open "$c" "$id" || continue
		own=""
		of_base=""
		for x in $(reverts_named "$c"); do
			# A merge has no diff of its own: `git revert -m 1` of it takes back
			# what it brought to its first parent.
			if git rev-parse -q --verify "$x^2" >/dev/null 2>&1; then
				put="$(ids_put_in "$x^1" "$x")" || exit 2
			else
				put="$(ids_put_in "$x")" || exit 2
			fi
			grep -qE "^(resolved|wontfix) $id\$" <<<"$put" || continue
			if git merge-base --is-ancestor "$x" "$base" 2>/dev/null; then
				of_base=1
			else
				own=1
			fi
		done
		[ -z "$own" ] || continue
		[ -z "$of_base" ] || return 0
		msg="$(git show -s --format='%B' "$c")" || exit 2
		refs="$(declared_ids "$(printf '%s\n' "$msg" | grep -E '^Refs:' || true)")"
		if grep -qx "$id" <<<"$refs"; then
			return 0
		fi
	done
	return 1
}

# check_reopened applies RS007: no record closed at a merge base stands in
# open/ at the head unless the range reopens it on purpose, or the base's tip
# holds it open too: the merge then gives open either way, so this change is not
# what reopens it. It compares listings, one of each tree, so its cost does not
# grow with a git call per record; the history is read only for a record they
# leave in question. No merge base (unrelated histories) leaves nothing closed to
# compare with.
check_reopened() {
	local base="$1" head="$2" mbs="$3"
	[ -n "$mbs" ] || return 0
	local closed="" listing open_now open_at_base both id folder mb the="the merge base"
	case "$mbs" in
	*$'\n'*) the="a merge base" ;;
	esac
	# "iss-N <folder> <merge base>", the first merge base holding a record first.
	for mb in $mbs; do
		listing="$(terminal_folders "$mb")" || exit 2
		closed="$closed$(awk -v mb="$mb" 'NF == 2 { print $1, $2, mb }' <<<"$listing")"$'\n'
	done
	open_now="$(terminal_ids "$head" "$ISSUES_DIR/open" "" iss)" || exit 2
	open_at_base="$(terminal_ids "$base" "$ISSUES_DIR/open" "" iss)" || exit 2
	both="$(awk 'FILENAME == ARGV[1] { open[$1] = 1; next }
		FILENAME == ARGV[2] { delete open[$1]; next }
		$1 in open && !seen[$1]++' \
		<(printf '%s\n' "$open_now") <(printf '%s\n' "$open_at_base") <(printf '%s\n' "$closed"))" || exit 2
	local n=0
	while read -r id folder mb; do
		[ -n "$id" ] || continue
		n=$((n + 1))
		if reopened_on_purpose "$id" "$base" "$head"; then
			continue
		fi
		# The way back takes the base's copy, or the merge base's where the base
		# holds no record at all.
		local from="$base" path status="" closer mb_path head_path
		path="$(record_path "$base" "$id")"
		[ -n "$path" ] && status="$(status_of "$path")"
		mb_path="$(git ls-tree -r --name-only "$mb" -- "$ISSUES_DIR/$folder" | record_files iss path |
			awk -v id="$id" '!found && $1 == id { sub(/^[^ ]+ /, ""); print; found = 1 }')" || exit 2
		if [ "$status" != resolved ] && [ "$status" != wontfix ]; then
			from="${mb:0:12}"
			path="$mb_path"
		fi
		# The commit that put the record where the merge base holds it, walked
		# from the merge base: the closing on the base's side, never a later edit.
		closer="$(git log -n1 --diff-filter=AR --format='%h %s' "$mb" -- "$mb_path")" || exit 2
		head_path="$(record_path "$head" "$id")"
		local found="RS007 $id stands in $ISSUES_DIR/open/ at $head, while $ISSUES_DIR/$folder/ holds it at ${mb:0:12}, $the of $base and $head: ${closer:-an earlier commit} closed it on $base's side, and this change reopens it without saying so"
		if ! plain_path "$path" || ! plain_path "$head_path"; then
			fail "$found. $UNUSUAL_NAME"
			continue
		fi
		fail "$found (a merge does this with no conflict when the branch holds that closing and takes back one of its own). Take the copy of $from: 'git checkout $from -- $path' and 'git rm $head_path', then commit. To reopen it on purpose, do that first, then either 'git revert' the commit on $base that closed it, or move it to $ISSUES_DIR/open/ in a commit that reverts no closing made in this range; either way, put the line 'Refs: $id' in that commit's message."
	done <<<"$both"
	echo "check-issue-resolution: RS007 checked $n record(s) closed at a merge base, open at $head and not at $base"
}

check_pr() {
	local title_file="$1" body_file="$2" title body declared
	local f
	for f in "$title_file" "$body_file"; do
		[ -f "$f" ] || {
			echo "check-issue-resolution: no such file: $f" >&2
			exit 2
		}
	done
	# A body typed or edited in the forge's web UI arrives CRLF-terminated, and
	# DECLARE_RE anchors at end of line: without this, `Refs: iss-N\r` is not a
	# declaration and the gate false-reds a pull request that declared correctly.
	# check-attribution.sh's check_text normalises for the same reason.
	title="$(tr -d '\r' <"$title_file")"
	body="$(tr -d '\r' <"$body_file")"
	# The declaration set is read from BOTH halves, though only a body can
	# realistically carry a trailer line: a title that is nothing but
	# `Refs: iss-N` is a degenerate but honest declaration, and refusing it would
	# be a rule about formatting rather than about disclosure.
	declared="$(declared_ids "$title
$body")"
	# Judged separately so the refusal says WHERE the undeclared id is — the title
	# and the body are edited in different boxes.
	check_mentions "the pull-request title" "$title" "$declared"
	check_mentions "the pull-request body" "$body" "$declared"
	# Deliberately NOT fence-stripped, unlike check-attribution.sh's body arm.
	# That concession exists so a repository can DOCUMENT a banned footer shape;
	# there is no counterpart here, because a record id inside a fence is not an
	# illustration of a mention — it IS one, and the remedy costs a single
	# `Refs:` line that is true anyway. Striping would also delete declarations,
	# since a fenced commit message carries its own trailers.
	echo "check-issue-resolution: RS004 checked the pull-request title and body"
}

# check_message applies RS004 to one commit message, the form the commit-msg
# hook runs before the commit exists. It reads the file only, never history, so
# it runs in any clone, a shallow one included. A file of `-` is the standard
# input, which the hook hands it so that it writes no file before a shell runs
# this one.
check_message() {
	local file="$1" msg
	if [ "$file" = - ]; then
		msg="$(tr -d '\r')"
	else
		[ -f "$file" ] || {
			echo "check-issue-resolution: no such file: $file" >&2
			exit 2
		}
		msg="$(tr -d '\r' <"$file")"
	fi
	check_mentions "the commit message" "$msg" "$(declared_ids "$msg")"
	echo "check-issue-resolution: RS004 checked the commit message"
}

check_commits() {
	local base="$1" head="$2"
	# The merge bases RS007 compares with, and the ones both the entering test and
	# the stale-branch diagnoses ask about. None (unrelated histories) leaves the
	# list empty, and every record then reads as placed after the fork, which is
	# where head..base puts all of base's history anyway.
	local mbs
	mbs="$(merge_bases "$base" "$head")" || exit 2
	local range
	range="$(git rev-list --no-merges "$base".."$head")"
	if [ -z "$range" ]; then
		echo "check-issue-resolution: no non-merge commits in $base..$head — no commit message to check"
		# RS007 reads the trees: a merge's own resolution can reopen a record.
		check_reopened "$base" "$head" "$mbs"
		return 0
	fi

	# A declared resolution must land the record in a terminal folder: the id must
	# ENTER resolved/ or wontfix/ in this range. That is the honest test of the
	# trailer — the changelog derives from records reaching a terminal folder — and
	# it holds both for a record moved out of open/ AND for one captured and
	# resolved in the same change (a two-dot diff shows the latter only as an add
	# into resolved/, never as a departure from open/). A bare `git rm` of the open
	# record enters nothing, so it does NOT satisfy the trailer: the record would
	# otherwise vanish from the ledger, its changelog line lost, with no other gate
	# to catch it. (A record that enters resolved/ while a copy stays in open/ is a
	# duplicate id, which record-lint's issue_id_unique refuses.)
	local closed
	closed="$(ids_entering_closed "$base" "$head" "$mbs" | sort -u)"

	# RS001 — a declared resolution must move the record. Every shape below is a
	# refusal; they differ in the diagnosis, and the diagnosis is what a reader
	# acts on. On a branch 235 commits behind main this rule emitted 84
	# violations that each said "resolve it in this change" about a record the
	# base already held in resolved/ — the branch's own work, squash-merged, so
	# both trees held the moved record and the two-dot diff showed it entering
	# nothing. The one remedy was a rebase, which no line named
	# (iss-2609012023256534). The refusal stands in that shape: a rebase makes
	# the range honest, and the merged commits vanish from it. What changes is
	# that the message now says what the script can prove.
	local shipped
	shipped="$(ids_entering_shipped "$base" "$head" | sort -u)"

	# A declaration a later commit of the range reverts is withdrawn: its
	# `Resolves:` and `Delivers:` ids are not held to a move the revert undid —
	# but only the ids whose record the revert's own diff takes back out of a
	# terminal folder the reverted commit's own diff moved it into
	# (ids_withdrawn). RS004 still reads the message — a withdrawn commit named
	# what it named.
	local reverts
	reverts="$(revert_pairs "$base" "$head" "$range")"

	local declared="" delivered=""
	local behind
	behind="$(git rev-list --count "$head".."$base")"
	local scanned=0
	while IFS= read -r sha; do
		[ -n "$sha" ] || continue
		# RS004 — every id this message names must declare its relation. It reads
		# the same $range as RS001, so MERGE COMMITS ARE EXEMPT: `Merge pull
		# request #N from …` is composed by the forge, and a merge's body can carry
		# a branch's text that was already judged, commit by commit, on the branch.
		# A SQUASH merge is not a merge commit — its message is the branch's
		# messages concatenated, so it arrives here carrying the branch's own
		# declarations and passes for the same reason the branch did.
		local msg
		msg="$(git show -s --format='%B' "$sha")"
		check_mentions "commit ${sha:0:12}" "$msg" "$(declared_ids "$msg")"
		scanned=$((scanned + 1))
		# withdrawn holds "<id> <withdrawer>" for each record a live revert of
		# this commit takes back out of a terminal folder this commit put it in;
		# an id absent from it is judged as usual.
		local withdrawn="" withdrawers w
		if [ -n "$reverts" ] && withdrawers="$(withdrawn_by "$sha" "$reverts")"; then
			for w in $withdrawers; do
				local taken
				taken="$(ids_withdrawn "$w" "$sha")" || exit 2
				[ -n "$taken" ] || continue
				withdrawn="$withdrawn$(printf '%s\n' "$taken" | sed "s/\$/ $w/")
"
			done
		fi
		while IFS= read -r line; do
			# RS005 — a declared delivery must ship the intent. Judged on the same
			# lines RS001 reads; a line is one trailer or the other, never both.
			if [[ "$line" =~ $DELIVERS_LOOSE_RE ]] && [[ "${line#*:}" =~ $DELIVERS_ID_SHAPED_RE ]]; then
				local raw canon_ok=1
				if [[ "$line" =~ $DELIVERS_RE ]]; then
					for raw in $(printf '%s\n' "$line" | grep -oE 'itd-[0-9]+'); do
						[ -n "$(canon_itd "$raw")" ] || canon_ok=0
					done
				else
					canon_ok=0
				fi
				if [ "$canon_ok" -eq 0 ]; then
					fail "RS005 commit ${sha:0:12} carries a delivery line RS005 cannot read (one of its 'Delivers:' lines). The trailer is spelled exactly 'Delivers: itd-N' (a comma-separated list of intent ids is allowed) and names the intent this change finishes — never its spec, which is closed with abcd spec close."
					continue
				fi
				for raw in $(printf '%s\n' "$line" | grep -oE 'itd-[0-9]+'); do
					local cid
					cid="$(canon_itd "$raw")"
					withdrawn_note RS005 "$sha" "Delivers: $cid" "$cid" "$withdrawn" && continue
					delivered="$delivered $cid"
					check_delivery "$sha" "$cid" "$base" "$head" "$shipped" "$behind" "$mbs"
				done
				continue
			fi
			[[ "$line" =~ $TRAILER_RE ]] || continue
			# Every id on the line, not just the first: a `Resolves:` list declares
			# a resolution for each of them, and an id RS001 did not read would be
			# a declared resolution with no move requirement behind it — the exact
			# drift this rule exists to stop, reopened by a comma.
			local id
			for id in $(printf '%s\n' "$line" | grep -oE 'iss-[0-9]+'); do
				withdrawn_note RS001 "$sha" "Resolves: $id" "$id" "$withdrawn" && continue
				declared="$declared $id"
				grep -qx "$id" <<<"$closed" && continue
				local head_path base_path base_status
				head_path="$(record_path "$head" "$id")"
				base_path="$(record_path "$base" "$id")"
				base_status=""
				[ -n "$base_path" ] && base_status="$(status_of "$base_path")"
				# Absence from the head tree is the most specific fact and is
				# checked first: whatever the base holds, "resolve it in this
				# change" cannot be done for a record the tree lacks.
				if [ -z "$head_path" ] && [ -n "$base_path" ]; then
					fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id has no record at $head, while $base holds it in $ISSUES_DIR/$base_status/ — this branch predates the record. Rebase onto $base, then resolve it in this change (abcd capture resolve $id ...) if it is still open there, or drop the trailer if it is already terminal."
					continue
				elif [ -z "$head_path" ]; then
					fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id has no record at $head or at $base. Check the id, or capture the issue and resolve it in this change (abcd capture resolve $id ...)."
					continue
				fi
				case "$base_status" in
				resolved | wontfix)
					# Terminal at the base. Whether there is any way but dropping
					# the trailer turns on WHEN it got there, asked of the declaring
					# commit's OWN fork point from the base: terminal there, the
					# trailer names an issue resolved before this commit. Not
					# terminal there, the closing came from the base's side, and the
					# merge base says whether the branch has merged it since. The
					# merge base alone cannot say which it was: once the base moves
					# on after such a merge, it holds the closing too.
					#
					# Both are asked of TREES, not of which commits touched the path
					# since (iss-2609012047566360): when any touch qualified, a body
					# edit of a record already terminal — or a base-side move
					# between terminal folders — was reported as the placement, with
					# a rebase that cures nothing. The placer named is the base-side
					# commit that ADDED or renamed the path into place, never a
					# later edit of it. A merge-queue collision is asked about
					# first: there the merge base IS base, so only the walk from
					# sha's own fork point can see a competitor that resolved the
					# record while the entry waited.
					local landed forks fork mb path held="" at_fork="" keeping
					forks="$(merge_bases "$sha" "$base")" || exit 2
					for fork in $forks; do
						path="$(record_path "$fork" "$id")"
						case "$path" in
						"$ISSUES_DIR/resolved/"* | "$ISSUES_DIR/wontfix/"*) at_fork=1 ;;
						esac
					done
					for mb in $mbs; do
						path="$(record_path "$mb" "$id")"
						case "$path" in
						"$ISSUES_DIR/resolved/"* | "$ISSUES_DIR/wontfix/"*) held="$path" ;;
						esac
					done
					if [ -n "$at_fork" ]; then
						fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id already sat in $ISSUES_DIR/$base_status/ before this branch diverged from $base: the trailer names an issue that was resolved before this commit. Drop the trailer."
						continue
					fi
					keeping="$(keeping_commits "$sha" "$id" "$base" "$held" "$base_path" "$ISSUES_DIR/open")"
					landed="$(landed_while_waiting "$sha" "$base" "$head" "$base_path")"
					if [ -n "$landed" ]; then
						fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id already sits in $ISSUES_DIR/$base_status/ at $base, placed there by $landed after this branch diverged from $base: another change resolved it while this change waited (a merge-queue collision), so it enters nothing in $base..$head. Rebase onto $base, reconcile this change with that one, and drop the trailer — the record is terminal once, and $base already holds it so.$keeping"
					elif [ -z "$held" ]; then
						local placer placed_by="after this branch diverged"
						placer="$(git log -n1 --diff-filter=AR --format='%h %s' "$head".."$base" -- "$base_path" || true)"
						[ -n "$placer" ] && placed_by="by $placer"
						fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id already sits in $ISSUES_DIR/$base_status/ at $base (placed there on $base's side $placed_by), and $head is $behind commit(s) behind $base: the resolution reached $base outside $base..$head, so this trailer describes work $base already holds. Rebase onto $base; if this commit survives the rebase, drop the trailer.$keeping"
					else
						fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id already sits in $ISSUES_DIR/$base_status/ at $base: the closing came from $base's side and this branch has merged it since, so it enters nothing in $base..$head. Rebase onto $base; if this commit survives the rebase, drop the trailer.$keeping"
					fi
					;;
				*)
					fail "RS001 commit ${sha:0:12} declares 'Resolves: $id', but $id does not enter $ISSUES_DIR/resolved/ or $ISSUES_DIR/wontfix/ in $base..$head. Resolve it in this change (abcd capture resolve $id ...) or drop the trailer."
					;;
				esac
			done
		done <<<"$(git show -s --format='%B' "$sha")"
	done <<<"$range"

	# RS002 — a stamp added here must name a commit this head can see. Read the
	# frontmatter of each record the range touched and check only a resolved_by.commit
	# this range introduced or changed. Scanning the raw diff for `+  commit:` instead
	# would reachability-check a `commit:` example in a record's prose body — a false
	# violation — which is exactly the boundary RS003 already draws.
	# rc-checked like the ledger listing: the || true belongs to grep's no-match
	# exit alone, never to a git failure.
	local diffout changed
	local rc=0
	diffout="$(git diff --name-only "$base".."$head" -- "${STATUS_PATHSPECS[@]}" 2>&1)" || rc=$?
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git diff failed for $base..$head (exit $rc) — refusing rather than reporting a vacuous pass:" >&2
		echo "$diffout" >&2
		exit 2
	fi
	changed="$(printf '%s\n' "$diffout" | grep -E '\.md$' || true)"
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		local head_sha base_sha
		head_sha="$(frontmatter_commit "$head" "$f")"
		[ -n "$head_sha" ] || continue
		base_sha="$(frontmatter_commit "$base" "$f")"
		[ "$head_sha" = "$base_sha" ] && continue
		local rc=0
		reachable "$head_sha" "$head" || rc=$?
		case "$rc" in
		2) fail "RS002 resolved_by.commit '$head_sha' is added in this range but names no commit in this repository. A stamp written by hand skips --commit's own check, so a wrong sha reads like a right one." ;;
		1) fail "RS002 resolved_by.commit '$head_sha' is not reachable from $head. Cite a commit on this branch or already on main." ;;
		esac
	done <<<"$changed"

	# RS006 — a resolution that names a test names one that exists. The note is
	# what every later reader trusts about how a fix was proved, and one was
	# false: it named three tests for a guard none of them exercised
	# (iss-2609020716579024). This is the cheap rung: each TestX the resolution
	# field names must be defined by some _test.go file at head. Only records
	# entering a terminal folder in this range are read, because a test renamed
	# long after a record was closed does not make its note false when written.
	local rs006=0
	while IFS= read -r id; do
		[ -n "$id" ] || continue
		local rpath note name
		rpath="$(record_path "$head" "$id")"
		[ -n "$rpath" ] || continue
		# Read to the end, never `exit` at the closing delimiter: under pipefail
		# an early exit hands git show a SIGPIPE on any record past one pipe
		# buffer (64 KiB), and this unguarded assignment then ends the gate at
		# exit 141 with no FAILED line.
		note="$(git show "$head:$rpath" 2>/dev/null | awk 'NR>1 && /^---$/{done=1} !done && /^resolution:/{print}')"
		while IFS= read -r name; do
			[ -n "$name" ] || continue
			rs006=$((rs006 + 1))
			if ! git grep -qE "^func ${name}\(" "$head" -- '*_test.go' 2>/dev/null; then
				fail "RS006 $id's resolution names $name, which no _test.go file at $head defines. A resolution note is what later readers trust about how the fix was proved; name the test that exists, or say what proves the fix without naming one."
			fi
		# A name counts only where no identifier character precedes Test, so
		# a function such as GoTestTimeout names no test, while pkg.TestX
		# still does (iss-2610301246136766); the one character matched before
		# it is stripped.
		done <<<"$(printf '%s\n' "$note" | grep -oE '(^|[^A-Za-z0-9_])Test[A-Z][A-Za-z0-9_]*' | sed -E 's/^[^T]//' | sort -u || true)"
	done <<<"$closed"

	# RS007 — a record closed at the merge base does not come back open unsaid.
	check_reopened "$base" "$head" "$mbs"

	if [ -n "${declared// /}" ]; then
		echo "check-issue-resolution: RS001 checked$declared"
	fi
	echo "check-issue-resolution: RS006 checked $rs006 test name(s) in resolutions entering a terminal folder"
	if [ -n "${delivered// /}" ]; then
		echo "check-issue-resolution: RS005 checked$delivered"
	fi
	echo "check-issue-resolution: RS004 checked $scanned commit message(s) for undeclared record mentions"
}

check_ledger() {
	local ref="${1:-HEAD}"
	local checked=0
	# The listing probe is rc-checked so a git failure exits 2 as an environment
	# fault; only a git success with zero matches is the legitimate empty-ledger
	# pass, and it stays loud so it cannot be mistaken for a verdict.
	local listing files
	local rc=0
	listing="$(git ls-tree -r --name-only "$ref" -- "${STATUS_PATHSPECS[@]}" 2>&1)" || rc=$?
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git ls-tree failed at $ref (exit $rc) — refusing rather than reporting a vacuous pass:" >&2
		echo "$listing" >&2
		exit 2
	fi
	files="$(printf '%s\n' "$listing" | grep -E '\.md$' || true)"
	[ -n "$files" ] || {
		echo "check-issue-resolution: no ledger records at $ref — nothing to check"
		return 0
	}
	# Only the frontmatter's resolved_by block carries a stamp (frontmatter_stamps).
	# Exit 1 is git grep finding no line at all; anything above it is a git failure.
	local stamps
	rc=0
	stamps="$(frontmatter_stamps "$ref" "${STATUS_PATHSPECS[@]}")" || rc=$?
	if [ "$rc" -gt 1 ]; then
		echo "check-issue-resolution: git grep failed at $ref (exit $rc) — refusing rather than reporting a vacuous pass" >&2
		exit 2
	fi
	stamps="$(printf '%s\n' "$stamps" | LC_ALL=C awk -F'\t' '$1 ~ /\.md$/')"
	[ -n "$stamps" ] || {
		echo "check-issue-resolution: RS003 checked 0 stamped record(s) at $ref"
		return 0
	}
	# The whole ledger answers from two git processes: every stamp resolved by one
	# cat-file, and every commit ref can reach listed once, which is what a
	# merge-base --is-ancestor per stamp asked. The two faults stay apart, as
	# reachable() keeps them: 2 names no commit, 1 is unreachable.
	local resolved history faults
	rc=0
	resolved="$(printf '%s\n' "$stamps" | LC_ALL=C awk -F'\t' '{print $2 "^{commit}"}' | git cat-file --batch-check)" || rc=$?
	if [ "$rc" -eq 0 ]; then
		history="$(git rev-list "$ref")" || rc=$?
	fi
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git failed resolving the stamps at $ref (exit $rc) — refusing rather than reporting a vacuous pass" >&2
		exit 2
	fi
	faults="$(LC_ALL=C awk -F'\t' '
		FILENAME == ARGV[1] { held[$0] = 1; next }
		FILENAME == ARGV[2] { answer[FNR] = $0; next }
		{
			split(answer[FNR], word, " ")
			if (word[2] != "commit") print "2\t" $0
			else if (!(word[1] in held)) print "1\t" $0
		}' <(printf '%s\n' "$history") <(printf '%s\n' "$resolved") <(printf '%s\n' "$stamps"))"
	checked="$(printf '%s\n' "$stamps" | wc -l | tr -d ' ')"
	local kind f sha
	while IFS=$'\t' read -r kind f sha; do
		local named="$f" note=""
		if ! plain_path "$f"; then
			named="$(record_id iss "$f")"
			[ -n "$named" ] || named="a file under $ISSUES_DIR/"
			note=" $UNUSUAL_NAME"
		fi
		case "$kind" in
		2) fail "RS003 $named stamps resolved_by.commit '$sha', which names no commit in this repository.$note" ;;
		1) fail "RS003 $named stamps resolved_by.commit '$sha', which is no longer reachable from $ref — a squash or rebase merge rewrote it.$note" ;;
		esac
	done <<<"$faults"
	echo "check-issue-resolution: RS003 checked $checked stamped record(s) at $ref"
}

# A shallow checkout cannot run these checks honestly: reachable() cannot tell
# an absent commit from an unfetched one, so RS002/RS003 would refuse every
# stamp whose commit lies past the graft — 85 false violations on a clean tree,
# each carrying a diagnosis about a repository fault that did not happen. The
# spec that ruled git resolution out of --commit (spc-25) names shallow states
# in-envelope, so the environment fault must be reported as itself: exit 2, the
# code the contract reserves for it, never a violation.
# The probe itself is rc-checked: comparing a failed substitution against
# "true" would let the very fault this arm exists to report disarm it.
#
# The message form reads one file and no history, so it is exempt: the
# commit-msg hook runs it in whatever clone the commit is made in.
if [ "${1:-}" != message ]; then
	rc=0
	shallow="$(git rev-parse --is-shallow-repository 2>&1)" || rc=$?
	if [ "$rc" -ne 0 ]; then
		echo "check-issue-resolution: git rev-parse --is-shallow-repository failed (exit $rc) — refusing rather than reporting a vacuous pass:" >&2
		echo "$shallow" >&2
		exit 2
	fi
	case "$shallow" in
	true)
		echo "check-issue-resolution: shallow checkout — RS002/RS003 cannot tell an absent commit from an unfetched one; run 'git fetch --unshallow' first (CI checks out with fetch-depth: 0)." >&2
		exit 2
		;;
	false) ;;
	*)
		echo "check-issue-resolution: unexpected git rev-parse --is-shallow-repository output \"$shallow\" — refusing rather than guessing." >&2
		exit 2
		;;
	esac
fi

case "${1:-}" in
commits)
	[ $# -eq 3 ] || usage
	check_commits "$2" "$3"
	;;
ledger)
	[ $# -le 2 ] || usage
	check_ledger "${2:-HEAD}"
	;;
message)
	[ $# -eq 2 ] || usage
	check_message "$2"
	;;
pr)
	# RS004 over the artefact no commit message reaches: the title and body a
	# human types into the forge. Two FILES rather than two arguments, because
	# both are attacker-controlled text and a workflow that spliced them into an
	# argv would be the template-injection hole check-attribution.sh's body arm
	# avoids the same way.
	[ $# -eq 3 ] || usage
	check_pr "$2" "$3"
	;;
*)
	usage
	;;
esac

if [ "$violations" -gt 0 ]; then
	printf 'check-issue-resolution: FAILED — %d violation(s)\n' "$violations" >&2
	exit 1
fi
echo "check-issue-resolution: OK"
