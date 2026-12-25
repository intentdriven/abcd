#!/usr/bin/env bash
# Proves check-issue-resolution.sh can actually FAIL.
#
# A gate is an enforcement claim, and an enforcement claim is a fact about the
# code or it is nothing. The failure mode this guards against is the one
# iss-2608230847432286 records as its sharpest shape: a real gate, defended by a
# test that cannot fail, so the hole it leaves is invisible precisely because
# something green is watching it. Every rule here is asserted in BOTH directions
# — a violating fixture must be refused, and a clean one must pass — because a
# check that only ever sees clean input proves nothing about refusal.
#
# Fixtures are built in a scratch repository, never against this one: the rules
# are about ledger moves and commit reachability, and both are cheap to stage
# and impossible to stage honestly in a tree someone is working in.
#
# Usage: check-issue-resolution-cases.sh
# Exit 0 all cases behaved, 1 a case did not.
set -euo pipefail

# Hermetic git (iss-28, iss-313): every scratch-repo command below is `git -C
# "$d" …`, but an inherited absolute GIT_DIR overrides -C and redirects these
# fixture commits onto the ambient repository — which then reports all-green while
# its real history is rewritten. An inherited GIT_CONFIG_GLOBAL / core.hooksPath
# also fires the developer's global hooks inside the scratch repos and breaks the
# run for a reason that has nothing to do with the ledger. Neutralise the ambient
# git environment before the first git call, matching check-attribution-cases.sh
# and gitutil.IsolatedEnv. (commit.gpgsign is set per-repo below; this closes the
# rest.)
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY \
	GIT_ALTERNATE_OBJECT_DIRECTORIES GIT_CONFIG GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0

GATE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-issue-resolution.sh"
[ -x "$GATE" ] || {
	echo "cases: gate not executable: $GATE" >&2
	exit 2
}

failures=0
tmproot="$(mktemp -d)"
trap 'rm -rf "$tmproot"' EXIT

ISS_DIR=".abcd/work/issues"

# expect <want: pass|fail> <repo> <label> -- <gate args...>
#
# The repo is a parameter rather than something the caller cds into, because a
# caller wrapping this in a subshell would discard the failure counter and leave
# THIS script unable to fail — the very defect it exists to catch. The cd lives
# inside the command substitution, where it cannot outlive the capture and the
# exit status still reaches the parent shell.
expect() {
	local want="$1" repo="$2" label="$3"
	shift 4
	local out rc=0
	out="$(cd "$repo" && bash "$GATE" "$@" 2>&1)" || rc=$?
	case "$want" in
	pass)
		if [ "$rc" -ne 0 ]; then
			printf 'cases: FAIL %s — expected clean, got exit %d:\n%s\n' "$label" "$rc" "$out" >&2
			failures=$((failures + 1))
		else
			printf 'cases: ok   %s (clean, as expected)\n' "$label"
		fi
		;;
	fail)
		if [ "$rc" -eq 0 ]; then
			printf 'cases: FAIL %s — the gate PASSED a violating fixture. This rule cannot fail.\n%s\n' "$label" "$out" >&2
			failures=$((failures + 1))
		else
			printf 'cases: ok   %s (refused, as expected)\n' "$label"
		fi
		;;
	esac
}

# expect_refusal_naming <repo> <label> <pattern> -- <gate args...>
#
# The message half of a refusal. On a branch 235 commits behind main RS001's
# exit code was right and its text was wrong (iss-2609012023256534): 84
# violations, each telling the reader to resolve a record the base already held
# as terminal, and not one line naming the rebase that was the only remedy. A
# gate that refuses for the right reason and diagnoses the wrong one sends the
# reader to fix the wrong thing, so these cases assert the diagnosis as well as
# the refusal: exit 1, AND the output carries the pattern.
expect_refusal_naming() {
	local repo="$1" label="$2" pattern="$3"
	shift 4
	local out rc=0
	out="$(cd "$repo" && bash "$GATE" "$@" 2>&1)" || rc=$?
	if [ "$rc" -ne 1 ]; then
		printf 'cases: FAIL %s — expected a refusal (exit 1), got exit %d:\n%s\n' "$label" "$rc" "$out" >&2
		failures=$((failures + 1))
	elif ! grep -qE -- "$pattern" <<<"$out"; then
		printf 'cases: FAIL %s — refused, but the message does not carry the diagnosis (want /%s/):\n%s\n' "$label" "$pattern" "$out" >&2
		failures=$((failures + 1))
	else
		printf 'cases: ok   %s (refused, naming the diagnosis)\n' "$label"
	fi
}

# expect_refusal_not_naming <repo> <label> <pattern> -- <gate args...>
#
# The mirror: a refusal whose message must NOT carry the pattern. A remedy that
# is right for one shape and wrong for its neighbour is the drift this pins —
# a rebase cures a stale branch and cures nothing for a trailer that names an
# issue resolved before the branch ever diverged.
expect_refusal_not_naming() {
	local repo="$1" label="$2" pattern="$3"
	shift 4
	local out rc=0
	out="$(cd "$repo" && bash "$GATE" "$@" 2>&1)" || rc=$?
	if [ "$rc" -ne 1 ]; then
		printf 'cases: FAIL %s — expected a refusal (exit 1), got exit %d:\n%s\n' "$label" "$rc" "$out" >&2
		failures=$((failures + 1))
	elif grep -qE -- "$pattern" <<<"$out"; then
		printf 'cases: FAIL %s — refused, but the message names a remedy that does not apply (/%s/):\n%s\n' "$label" "$pattern" "$out" >&2
		failures=$((failures + 1))
	else
		printf 'cases: ok   %s (refused, without the misleading remedy)\n' "$label"
	fi
}

# newrepo makes a scratch repo with one baseline commit and an open issue.
#
# Seven git processes a repository, so it is built once and copied: every case
# still gets its own repository, the same objects, refs and config. The copy's
# index is refreshed, since a plumbing diff reads a new inode as an edit.
newrepo() {
	local d="$tmproot/$1" template="$tmproot/.newrepo-template"
	if [ ! -d "$template" ]; then
		build_newrepo "$template"
	fi
	cp -Rp "$template" "$d"
	git -C "$d" update-index -q --refresh
	echo "$d"
}

build_newrepo() {
	local d="$1"
	mkdir -p "$d/$ISS_DIR/open" "$d/$ISS_DIR/resolved" "$d/$ISS_DIR/wontfix"
	git -C "$d" init -q -b main
	git -C "$d" config user.name t
	git -C "$d" config user.email t@example.invalid
	git -C "$d" config commit.gpgsign false
	cat >"$d/$ISS_DIR/open/iss-999-a-fixture.md" <<'EOF'
---
schema_version: 1
id: "iss-999"
---
A fixture issue.
EOF
	# .gitkeep so the empty destination directories survive the baseline commit.
	touch "$d/$ISS_DIR/resolved/.gitkeep" "$d/$ISS_DIR/wontfix/.gitkeep"
	git -C "$d" add -A
	git -C "$d" commit -qm "baseline"
	# The change under test goes on a branch: with everything on main, main..HEAD
	# is empty and the gate correctly reports "nothing to check" — which a naive
	# fixture reads as a pass.
	git -C "$d" checkout -q -b work
}

resolve_record() {
	local d="$1" sha="${2:-}"
	git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-a-fixture.md"
	if [ -n "$sha" ]; then
		python3 - "$d/$ISS_DIR/resolved/iss-999-a-fixture.md" "$sha" <<'PY'
import sys
p, sha = sys.argv[1], sys.argv[2]
s = open(p).read()
s = s.replace('id: "iss-999"\n', 'id: "iss-999"\nresolved_by:\n  commit: "%s"\n' % sha)
open(p, "w").write(s)
PY
	fi
}

# --- RS001: a declared resolution must move the record -----------------------

d="$(newrepo rs001-bad)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
# The gate reads the CWD's repo, so run it there.
expect fail "$d" "RS001 trailer, record left in open/" -- commits main HEAD

d="$(newrepo rs001-good)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
expect pass "$d" "RS001 trailer with the ledger move" -- commits main HEAD

# A resolution with no trailer is legitimate — a stale issue resolved on its own
# merits has no fixing commit to name — so the gate must NOT demand the reverse.
d="$(newrepo rs001-noclaim)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve a stale issue"
expect pass "$d" "ledger move with no trailer is allowed" -- commits main HEAD

# A bare `git rm` of the open record with a Resolves: trailer is NOT a
# resolution: the record leaves open/ but ENTERS neither resolved/ nor wontfix/,
# so it vanishes from the ledger and its changelog line is lost. RS001 keys on
# the id ENTERING a terminal folder, so a delete-only "resolution" is refused.
d="$(newrepo rs001-delete-only)"
git -C "$d" rm -q "$ISS_DIR/open/iss-999-a-fixture.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
expect fail "$d" "RS001 trailer with a bare delete of the record" -- commits main HEAD

# A rewrite-move that stays inside open/ is not a resolution either, however
# git reports it: rewritten heavily enough it is a D plus an A, and the D half
# must not read as a terminal landing.
d="$(newrepo rs001-renamed-within-open)"
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/open/iss-999-a-fixture-renamed.md"
for i in 1 2 3 4 5 6 7 8 9 10; do
	echo "Rewritten line $i so git reports the move as a delete plus an add." >>"$d/$ISS_DIR/open/iss-999-a-fixture-renamed.md"
done
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
expect fail "$d" "RS001 trailer, record renamed within open/" -- commits main HEAD

# The mirror of the bare delete, and the load-bearing case: a record CAPTURED and
# resolved in the same change lands as a plain add into resolved/ — a two-dot
# base..head diff shows no departure from open/, because the record was never in
# open/ at the base. It MUST pass: this is how the bug-hunt loop resolves its own
# findings. RS001 keys on entering a terminal folder, not on leaving open/, so it
# holds. (A blanket intersection of leaves-open and enters-closed would fail this
# and break every such PR at the push gate.)
d="$(newrepo rs001-fresh-capture)"
cat >"$d/$ISS_DIR/resolved/iss-777-born-resolved.md" <<'EOF'
---
schema_version: 1
id: "iss-777"
---
A finding captured and resolved in one change.
EOF
git -C "$d" add -A
git -C "$d" commit -qm "fix: address a fresh finding

Resolves: iss-777"
expect pass "$d" "RS001 trailer with a same-change capture-and-resolve" -- commits main HEAD

# --- RS001 on a stale branch: the diagnosis, not just the refusal -------------
#
# The shape that produced 84 misdirected violations (iss-2609012023256534): the
# branch resolved its issue honestly, the work was squash- or rebase-merged so
# the BASE now holds the moved record too, and the branch was never rebased. The
# two-dot diff of the two trees shows the record entering nothing, because both
# trees already hold it in resolved/, so the trailer goes unsatisfied within the
# range. The refusal stands — a rebase makes the range honest, and the merged
# commits vanish from it — but the message must say what the script can prove:
# the record is already terminal at the base, which base-side commit put it
# there, how far behind the head is, and that a rebase is the remedy.
d="$(newrepo rs001-stale-branch)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
# The squash merge of that same work, landing on main after the branch diverged.
git -C "$d" checkout -q main
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something (squash of work)"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 on a stale branch names the base-side resolution and a rebase" \
	"already sits in $ISS_DIR/resolved/ at main .*squash of work.*1 commit\\(s\\) behind main.*[Rr]ebase onto main" -- commits main HEAD

# The neighbour a rebase does NOT cure: the record was terminal at the merge
# base, before the branch diverged, and a branch commit still claims to resolve
# it. The trailer is simply wrong, and the remedy is to drop it. The base holds
# an unrelated commit the head lacks, so a behind-count alone cannot tell the
# two apart — only the base-side history of the record can.
d="$(newrepo rs001-terminal-before-divergence)"
git -C "$d" checkout -q main
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve a stale issue"
git -C "$d" checkout -q -B work main
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something else

Resolves: iss-999"
git -C "$d" checkout -q main
echo "unrelated" >"$d/unrelated.txt"
git -C "$d" add -A
git -C "$d" commit -qm "chore: unrelated base-side commit"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 on a record terminal before divergence says to drop the trailer" \
	"already sat in $ISS_DIR/resolved/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 on a record terminal before divergence does not prescribe a rebase" \
	"[Rr]ebase" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 on a record terminal before divergence names no revert" \
	"revert" -- commits main HEAD

# --- RS001 in the merge queue: a competitor's landing, not pre-divergence -----
#
# iss-2609091433422134. The queue checks the would-be merge: its head is a merge
# of the entry's base with the branch, so the base is an ANCESTOR of the head.
# A competitor that resolved the same record while this entry waited left it
# terminal at the base, so it enters nothing across the range and the trailer is
# refused — the right verdict. The diagnosis used to probe head..base for the
# base-side commit that placed the record, and in the queue that walk is always
# empty, so every such refusal read as "already sat in resolved/ before this
# branch diverged": pre-divergence history that never happened, and an author
# told to drop a trailer that was correct when written. The refusal must name
# the competitor's landing, and a record genuinely terminal before the branch
# was cut must keep the message it has.
queue_merge() {
	local d="$1"
	git -C "$d" checkout -q -b queue main
	git -C "$d" merge -q --no-ff --no-edit work
}
d="$(newrepo rs001-queue-collision)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
git -C "$d" checkout -q main
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: a competing resolution that landed first"
queue_merge "$d"
expect_refusal_naming "$d" "RS001 in the queue names the competitor's landing" \
	"already sits in $ISS_DIR/resolved/ at main, placed there by .*competing resolution that landed first.*after this branch diverged.*while this change waited" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 in the queue does not call a competitor's landing pre-divergence history" \
	"before this branch diverged" -- commits main HEAD

d="$(newrepo rs001-queue-terminal-before-divergence)"
git -C "$d" checkout -q main
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve a stale issue"
git -C "$d" checkout -q -B work main
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something else

Resolves: iss-999"
git -C "$d" checkout -q main
echo "unrelated" >"$d/unrelated.txt"
git -C "$d" add -A
git -C "$d" commit -qm "chore: unrelated base-side commit"
queue_merge "$d"
expect_refusal_naming "$d" "RS001 in the queue on a record terminal before divergence says to drop the trailer" \
	"already sat in $ISS_DIR/resolved/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 in the queue on a record terminal before divergence names no revert" \
	"revert" -- commits main HEAD

# A trailer naming a record the head tree does not hold at all, while the base
# does: the branch predates the record (a cherry-pick from main onto a stale
# branch produces exactly this). The rebase brings the record; the message must
# say the record is missing HERE and present THERE, not "resolve it in this
# change", which cannot be done for a record the tree lacks.
d="$(newrepo rs001-record-absent-here)"
git -C "$d" checkout -q main
cat >"$d/$ISS_DIR/resolved/iss-555-born-on-main.md" <<'EOF'
---
schema_version: 1
id: "iss-555"
---
A record captured and resolved on main after the branch diverged.
EOF
git -C "$d" add -A
git -C "$d" commit -qm "fix: on main

Resolves: iss-555"
git -C "$d" checkout -q work
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: replayed onto the stale branch

Resolves: iss-555"
expect_refusal_naming "$d" "RS001 on a record absent from the head names the base's copy and a rebase" \
	"iss-555 has no record at HEAD, while main holds it in $ISS_DIR/resolved/.*[Rr]ebase onto main" -- commits main HEAD

# A trailer naming an id no ref holds: a typo, or an uncommitted capture. No
# rebase helps; the message must say the record exists nowhere.
d="$(newrepo rs001-record-absent-everywhere)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-404"
expect_refusal_naming "$d" "RS001 on an id with no record anywhere says so" \
	"iss-404 has no record at HEAD or at main" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 on an id with no record anywhere does not prescribe a rebase" \
	"[Rr]ebase" -- commits main HEAD

# The stale-branch diagnosis on a record whose slug carries a non-ASCII byte.
# `git ls-tree --name-only` C-quotes such a path ("…/iss-998-\303\251.md",
# quotes included), so a locator reading it unquoted takes the opening quote as
# the status folder and the diagnosis silently falls back to the generic text
# (iss-2609012047552618). Same topology as the stale-branch case above; the
# only difference is the slug.
d="$(newrepo rs001-stale-branch-nonascii)"
cat >"$d/$ISS_DIR/open/iss-998-é.md" <<'EOF'
---
schema_version: 1
id: "iss-998"
---
A fixture issue with an accented slug.
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: capture with an accented slug"
git -C "$d" checkout -q main
git -C "$d" merge -q --ff-only work
git -C "$d" checkout -q work
git -C "$d" mv "$ISS_DIR/open/iss-998-é.md" "$ISS_DIR/resolved/iss-998-é.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-998"
git -C "$d" checkout -q main
git -C "$d" mv "$ISS_DIR/open/iss-998-é.md" "$ISS_DIR/resolved/iss-998-é.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something (squash of work)"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 on a stale branch diagnoses a record with a non-ASCII slug" \
	"iss-998 already sits in $ISS_DIR/resolved/ at main .*squash of work.*[Rr]ebase onto main" -- commits main HEAD

# --- RS001: entering is from outside a terminal folder (iss-2609012047551175) --
#
# A stale trailer must not be satisfied by a move the branch did not make. In
# each case the record is terminal at the merge base, the branch carries a
# `Resolves:` for it anyway, and the BASE then moves the record between or
# within terminal folders — so the two-dot diff shows it arriving in a terminal
# folder, back where the branch still has it. Keyed on the destination alone,
# every one of these passed.
stale_trailer_on_terminal_record() {
	local d
	d="$(newrepo "$1")"
	git -C "$d" checkout -q main
	resolve_record "$d"
	git -C "$d" add -A
	git -C "$d" commit -qm "chore: resolve a stale issue"
	git -C "$d" checkout -q -B work main
	echo "touched" >>"$d/README.md"
	git -C "$d" add -A
	git -C "$d" commit -qm "fix: something else

Resolves: iss-999"
	git -C "$d" checkout -q main
	echo "$d"
}

d="$(stale_trailer_on_terminal_record rs001-base-moved-to-wontfix)"
git -C "$d" mv "$ISS_DIR/resolved/iss-999-a-fixture.md" "$ISS_DIR/wontfix/iss-999-a-fixture.md"
git -C "$d" commit -qm "chore: reclassify as wontfix"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 a base-side move resolved/ -> wontfix/ does not satisfy a stale trailer" \
	"iss-999 already sat in $ISS_DIR/wontfix/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD

d="$(stale_trailer_on_terminal_record rs001-base-reslugged)"
git -C "$d" mv "$ISS_DIR/resolved/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-reslugged.md"
git -C "$d" commit -qm "chore: reslug the record"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 a base-side reslug inside resolved/ does not satisfy a stale trailer" \
	"iss-999 already sat in $ISS_DIR/resolved/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD

# The same move rewritten past rename detection arrives as a plain add, with no
# rename source to read — which is why the test is the base's listing.
d="$(stale_trailer_on_terminal_record rs001-base-moved-rewritten)"
git -C "$d" mv "$ISS_DIR/resolved/iss-999-a-fixture.md" "$ISS_DIR/wontfix/iss-999-a-fixture.md"
for i in 1 2 3 4 5 6 7 8 9 10; do
	echo "Rewritten line $i so git reports the move as a delete plus an add." >>"$d/$ISS_DIR/wontfix/iss-999-a-fixture.md"
done
git -C "$d" add -A
git -C "$d" commit -qm "chore: reclassify and rewrite"
git -C "$d" checkout -q work
expect fail "$d" "RS001 a base-side move rewritten past rename detection does not satisfy a stale trailer" -- commits main HEAD

# The fork is the reference, not the base's tip: an honest re-disposition on the
# branch — wontfix/ -> resolved/ of a record the base still holds in wontfix/ —
# lands in a folder the record did not sit in at the merge base, so it enters,
# and its true trailer passes. Keyed on the base's listing, the record read as
# "already terminal" and the trailer was refused as naming an earlier resolution.
d="$(newrepo rs001-branch-redisposes-wontfix)"
git -C "$d" checkout -q main
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/wontfix/iss-999-a-fixture.md"
git -C "$d" commit -qm "chore: wontfix iss-999"
git -C "$d" checkout -q -B work main
git -C "$d" mv "$ISS_DIR/wontfix/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" commit -qm "fix: something after all

Resolves: iss-999"
expect pass "$d" "RS001 a branch's own wontfix/ -> resolved/ move enters resolved/" -- commits main HEAD

# --- RS001's stale-branch split asks the merge base (iss-2609012047566360) ----
#
# Terminal at the merge base, then merely EDITED on the base's side: the edit is
# not a placement, and a rebase cures nothing. The honest verdict is the one
# the untouched case already gets — drop the trailer.
d="$(stale_trailer_on_terminal_record rs001-base-body-edit)"
echo "A later note on the resolved record." >>"$d/$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" add -A
git -C "$d" commit -qm "docs: annotate the resolved record"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 a base-side body edit of a record terminal at the merge base says to drop the trailer" \
	"iss-999 already sat in $ISS_DIR/resolved/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 a base-side body edit of a record terminal at the merge base does not prescribe a rebase" \
	"[Rr]ebase" -- commits main HEAD

# Open at the merge base and placed on the base's side, then edited there: the
# placer named is the commit that MOVED it into resolved/, not the later edit.
d="$(newrepo rs001-placer-names-the-move)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
git -C "$d" checkout -q main
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" commit -qm "fix: something (squash of work)"
echo "A later note on the resolved record." >>"$d/$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" add -A
git -C "$d" commit -qm "docs: annotate the resolved record"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 names the base-side commit that placed the record, not a later edit" \
	"placed there on main's side by [0-9a-f]+ fix: something \\(squash of work\\).*[Rr]ebase onto main" -- commits main HEAD

# The placer's subject is text the base's history controls. A control sequence
# in it must not reach the terminal through the gate's output.
d="$(newrepo rs001-placer-control-bytes)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
git -C "$d" checkout -q main
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" commit -qm "$(printf 'fix: \033[31mred\033[0m squash')"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 still names a placer whose subject carried control bytes" \
	"placed there on main's side by [0-9a-f]+ fix: \\[31mred\\[0m squash" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 does not replay the placer subject's control bytes" \
	"$(printf '\033')" -- commits main HEAD

# --- Membership on a large set is deterministic (iss-2609281314564762) ------
#
# printf piped into grep -q under pipefail is a race: grep exits at its first
# match, printf's next write takes SIGPIPE, the pipeline returns 141 and the
# test reads as "no match". Past one pipe buffer (64 KiB) it stops being a race
# and becomes the rule, and the same membership idiom tested RS001's entering
# set, RS004's declared set and RS005's shipped set. Here a message declares
# 1,100 long ids (about 70 KiB) and names them all: every mention is declared,
# and the ones sorting first were read as undeclared.
d="$(newrepo large-declared-set)"
refs="$(awk 'BEGIN { for (i = 1000; i < 2100; i++) printf "Refs: iss-%s%s\n", i, "00000000000000000000000000000000000000000000000000000000" }')"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "chore: touch many records

$refs"
expect pass "$d" "RS004 a declaration set past one pipe buffer is read whole" -- commits main HEAD

# RS006 reads the resolution of every record entering a terminal folder. A reader
# that stops at the closing delimiter hands git show a SIGPIPE on a record past
# one pipe buffer, and under pipefail the unguarded read ended the gate at exit
# 141 with no FAILED line. A resolved record of about 200 KiB must pass cleanly.
d="$(newrepo rs006-large-record)"
resolve_record "$d"
awk 'BEGIN { for (i = 0; i < 2500; i++) printf "Body line %d of a long resolved record, past one pipe buffer.\n", i }' \
	>>"$d/$ISS_DIR/resolved/iss-999-a-fixture.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
expect pass "$d" "RS006 a resolved record past one pipe buffer is read whole" -- commits main HEAD

# --- RS002: a stamp added here must name a reachable commit ------------------

d="$(newrepo rs002-bad)"
resolve_record "$d" "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve with a sha that does not exist"
expect fail "$d" "RS002 stamp naming a nonexistent commit" -- commits main HEAD

d="$(newrepo rs002-good)"
base="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d" "$base"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve citing a real ancestor"
expect pass "$d" "RS002 stamp naming a reachable commit" -- commits main HEAD

# The unreachable-but-real case: a sha that exists in the repo on an unrelated
# branch the head cannot see. This is the squash/rebase shape, staged honestly.
d="$(newrepo rs002-unreachable)"
git -C "$d" checkout -q -b sidebranch main
echo side >"$d/side.txt"
git -C "$d" add -A
git -C "$d" commit -qm "side commit"
side="$(git -C "$d" rev-parse HEAD)"
git -C "$d" checkout -q work
resolve_record "$d" "$side"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve citing an unreachable commit"
expect fail "$d" "RS002 stamp naming a real but unreachable commit" -- commits main HEAD

# --- RS006: a resolution names only tests that exist -------------------------

# resolve_with_note moves the fixture into resolved/ with a resolution naming
# the tests given, and stages a test file defining the ones listed in $3.
resolve_with_note() {
	local d="$1" note="$2" defined="$3"
	resolve_record "$d"
	python3 - "$d/$ISS_DIR/resolved/iss-999-a-fixture.md" "$note" <<'PY'
import sys
p, note = sys.argv[1], sys.argv[2]
s = open(p).read()
s = s.replace('id: "iss-999"\n', 'id: "iss-999"\nresolution: "%s"\n' % note)
open(p, "w").write(s)
PY
	if [ -n "$defined" ]; then
		mkdir -p "$d/pkg"
		{
			echo "package pkg"
			for t in $defined; do printf '\nfunc %s(t *testing.T) {}\n' "$t"; done
		} >"$d/pkg/x_test.go"
	fi
	git -C "$d" add -A
	git -C "$d" commit -qm "chore: resolve"
}

d="$(newrepo rs006-bad)"
resolve_with_note "$d" "fixed; TestRealGuard and TestInventedGuard pin it" "TestRealGuard"
expect_refusal_naming "$d" "RS006 resolution naming a test no file defines" \
	"RS006 iss-999's resolution names TestInventedGuard" -- commits main HEAD

d="$(newrepo rs006-good)"
resolve_with_note "$d" "fixed; TestRealGuard pins it" "TestRealGuard"
expect pass "$d" "RS006 resolution naming a test that exists" -- commits main HEAD

d="$(newrepo rs006-none)"
resolve_with_note "$d" "fixed by rewording the message" ""
expect pass "$d" "RS006 resolution naming no test" -- commits main HEAD

# A function whose name holds Test past its first letter is not a test name:
# machineload.GoTestTimeout was read as TestTimeout (iss-2610301246136766). A
# test qualified by its package still counts.
d="$(newrepo rs006-inner)"
resolve_with_note "$d" "fixed in machineload.GoTestTimeout; pkg.TestRealGuard pins it" "TestRealGuard"
expect pass "$d" "RS006 resolution naming a function that holds Test" -- commits main HEAD

d="$(newrepo rs006-qualified)"
resolve_with_note "$d" "fixed; pkg.TestInventedGuard pins it" "TestRealGuard"
expect_refusal_naming "$d" "RS006 resolution naming a qualified test no file defines" \
	"RS006 iss-999's resolution names TestInventedGuard" -- commits main HEAD

# --- RS003: the ledger's existing stamps stay reachable ----------------------

d="$(newrepo rs003-good)"
base="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d" "$base"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve"
expect pass "$d" "RS003 all stamps reachable" -- ledger HEAD

d="$(newrepo rs003-bad)"
resolve_record "$d" "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve"
expect fail "$d" "RS003 stamp naming a nonexistent commit" -- ledger HEAD

# The ledger is read in one pass, so each shape a record's own read saw must
# still come out the same: the stamp that fails is the one named, an abbreviated
# stamp resolves, a commit that exists on no ancestor of the ref is a different
# fault from one that does not exist, and a sha in the prose body or past the
# frontmatter's closing delimiter is no stamp.
d="$(newrepo rs003-unreachable)"
git -C "$d" checkout -qb elsewhere
git -C "$d" commit -q --allow-empty -m "a commit only this branch holds"
stray="$(git -C "$d" rev-parse HEAD)"
git -C "$d" checkout -q main
resolve_record "$d" "$stray"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve"
expect_refusal_naming "$d" "RS003 a commit that exists but is unreachable" \
	"RS003 .*iss-999-a-fixture.md stamps resolved_by.commit '$stray', which is no longer reachable from HEAD" -- ledger HEAD

d="$(newrepo rs003-abbreviated)"
base="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d" "${base:0:7}"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve"
expect pass "$d" "RS003 an abbreviated stamp resolves" -- ledger HEAD

d="$(newrepo rs003-body-example)"
base="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d" "$base"
cat >>"$d/$ISS_DIR/resolved/iss-999-a-fixture.md" <<'EOF'

    resolved_by:
      commit: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve and document the stamp shape"
expect pass "$d" "RS003 ignores a commit: example in the prose body" -- ledger HEAD

d="$(newrepo rs003-unstamped-body-example)"
cat >"$d/$ISS_DIR/resolved/iss-996-unstamped.md" <<'EOF'
---
schema_version: 1
id: "iss-996"
---
A record with no stamp, whose body shows the shape of one:

  commit: deadbeef00
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: file a record with no stamp"
expect pass "$d" "RS003 a body line is no stamp on a record with none" -- ledger HEAD

d="$(newrepo rs003-names-the-record)"
base="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d" "$base"
cat >"$d/$ISS_DIR/resolved/iss-998-another.md" <<'EOF'
---
schema_version: 1
id: "iss-998"
resolved_by:
  commit: "feedfacefeedfacefeedfacefeedfacefeedface"
---
A second record, whose stamp names nothing.
EOF
cat >"$d/$ISS_DIR/open/iss-997-unstamped.md" <<'EOF'
---
schema_version: 1
id: "iss-997"
---
An open record with no stamp at all.
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve two, leave one open"
expect_refusal_naming "$d" "RS003 names the record whose stamp fails, among others" \
	"RS003 .*iss-998-another.md stamps resolved_by.commit 'feedfacefeedfacefeedfacefeedfacefeedface', which names no commit" -- ledger HEAD
expect_refusal_not_naming "$d" "RS003 does not name the records whose stamps hold" \
	"iss-999-a-fixture.md|iss-997-unstamped.md" -- ledger HEAD

# --- boundary/robustness regressions ----------------------------------------

# RS002 reads the frontmatter only: a `commit:` line in a record's PROSE BODY is
# narrative, not a stamp, and must not be reachability-checked. The frontmatter
# here carries a real reachable stamp; the body documents the stamp shape with a
# nonexistent sha. Before the boundary fix the raw-diff scan flagged the body sha.
d="$(newrepo rs002-body-example)"
base="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d" "$base"
cat >>"$d/$ISS_DIR/resolved/iss-999-a-fixture.md" <<'EOF'

Example of the stamp this rule checks:

    resolved_by:
      commit: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve and document the stamp shape"
expect pass "$d" "RS002 ignores a commit: example in the prose body" -- commits main HEAD

# A non-iss file entering resolved/ or wontfix/ (a README, a policy note) is not a
# record, and it must not abort the gate. The id extractors skip a non-iss
# basename; before the fix that skip exited non-zero and, when it was the last
# diff entry under errexit, killed the whole run silently with RS001/RS002 never
# reached. zzz- sorts last, so it is that final entry.
d="$(newrepo rs001-nonrecord-last)"
resolve_record "$d"
echo "policy notes" >"$d/$ISS_DIR/wontfix/zzz-policy.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
expect pass "$d" "a non-iss file last in the diff does not abort the gate" -- commits main HEAD

# The gate resolves its paths from the repository root, so it scans the same
# records from any working directory. Before the cd fix, a run from a subdirectory
# matched nothing and reported a clean pass over an unreachable-stamp ledger.
d="$(newrepo rs003-subdir)"
resolve_record "$d" "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve"
mkdir -p "$d/sub/deep"
expect fail "$d/sub/deep" "RS003 still scans when run from a subdirectory" -- ledger HEAD

# A git probe that fails must exit 2 as an environment fault, never read as an
# empty ledger. Before the rc-check fix, `cd "$(git rev-parse --show-toplevel)"`
# collapsed to a successful `cd ""` and the ls-tree || true turned the failure
# into "no ledger records — nothing to check", exit 0 — a vacuous pass from the
# one gate that notices rewritten resolution stamps. Two shapes: no repository
# at all, and a repository git refuses to read (dubious ownership, the form a
# container/devcontainer uid split produces on a real checkout).
d="$tmproot/not-a-repo"
mkdir -p "$d"
out="$(cd "$d" && bash "$GATE" ledger HEAD 2>&1)" && rc=0 || rc=$?
if [ "$rc" -ne 2 ]; then
	printf 'cases: FAIL a non-repository cwd must exit 2, got exit %d:\n%s\n' "$rc" "$out" >&2
	failures=$((failures + 1))
else
	printf 'cases: ok   a failing git probe is an environment fault, not an empty ledger\n'
fi

d="$(newrepo git-refused)"
resolve_record "$d" "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve"
out="$(cd "$d" && GIT_TEST_ASSUME_DIFFERENT_OWNER=1 bash "$GATE" ledger HEAD 2>&1)" && rc=0 || rc=$?
if [ "$rc" -ne 2 ]; then
	printf 'cases: FAIL a git-refused repository must exit 2, got exit %d:\n%s\n' "$rc" "$out" >&2
	failures=$((failures + 1))
else
	printf 'cases: ok   a git-refused repository (dubious ownership) is an environment fault\n'
fi

# The legitimate empty case survives the hardening: git succeeds, zero records —
# a loud "nothing to check" pass, not a fault.
d="$tmproot/empty-ledger"
mkdir -p "$d"
git -C "$d" init -q -b main
git -C "$d" config user.name t
git -C "$d" config user.email t@example.invalid
git -C "$d" config commit.gpgsign false
echo x >"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "baseline"
expect pass "$d" "an actually-empty ledger still passes loudly" -- ledger HEAD

# --- the sibling record families are outside the gate's scope ----------------
#
# The ledger root now holds readings/<run-id>/ and dispositions/<item-id>/, whose
# files are NOT issue records. RS002 and RS003 read the frontmatter of every .md
# under the pathspec and treat an indented `commit:` key as a resolution stamp, so
# an unscoped gate would reachability-check a value in one of these and refuse a
# clean tree. The gate scopes to the status directories; these two fixtures are
# what prove it, in the only direction that can regress — a record the gate must
# ignore.
#
# The frontmatter below deliberately carries that indented `commit:` shape. The
# record schemas do not mint one today, and that is exactly why the fixture spells
# it out: the gate reads BYTES under a pathspec, not schemas, so what protects
# these families is the scope and nothing else. A fixture that relied on today's
# field list would pass unscoped and prove nothing.

d="$(newrepo reading-record-ignored)"
mkdir -p "$d/$ISS_DIR/readings/rdg-1"
cat >"$d/$ISS_DIR/readings/rdg-1/rdi-2.md" <<'EOF'
---
schema_version: 1
id: "rdi-2"
run: "rdg-1"
manifest: "sha256:beef"
position: "detection"
regime: "registrative"
pattern: "a stated constraint"
tension: "the two sides disagree"
constraint_in_play: "the stated invariant"
why_a_tension: "one of them must give"
cited_by:
  commit: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
---
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: ingest a reading run"
expect pass "$d" "a reading record is outside the gate's scope" -- ledger HEAD
expect pass "$d" "a reading record is outside the commits scan too" -- commits main HEAD

d="$(newrepo disposition-ignored)"
mkdir -p "$d/$ISS_DIR/dispositions/rdi-2"
cat >"$d/$ISS_DIR/dispositions/rdi-2/dsp-3.md" <<'EOF'
---
schema_version: 1
id: "dsp-3"
item: "rdi-2"
state: "accepted"
disposition_grounds: "worth acting on"
cited_by:
  commit: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
---
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: answer a reading item"
expect pass "$d" "a disposition is outside the gate's scope" -- ledger HEAD
expect pass "$d" "a disposition is outside the commits scan too" -- commits main HEAD

d="$(newrepo admission-ignored)"
mkdir -p "$d/$ISS_DIR/admissions/rdg-1" "$d/$ISS_DIR/surprises"
cat >"$d/$ISS_DIR/admissions/rdg-1/adm-4.md" <<'EOF'
---
schema_version: 1
id: "adm-4"
run: "rdg-1"
proposal: "rdi-2"
grounds: "the configuration it admits is one the frame does not hold"
cited_by:
  commit: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
---
EOF
cat >"$d/$ISS_DIR/surprises/srp-5.md" <<'EOF'
---
schema_version: 1
id: "srp-5"
occasioned_by: "rdi-2"
cited_by:
  commit: "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
---
EOF
git -C "$d" add -A
git -C "$d" commit -qm "chore: admit a proposal and record a surprise"
expect pass "$d" "the step-2 records are outside the gate's scope" -- ledger HEAD
expect pass "$d" "the step-2 records are outside the commits scan too" -- commits main HEAD

# --- RS004: a named record id must declare its relation ----------------------
#
# The rule (iss-2609100507421759): a commit message or a pull-request title/body
# that NAMES an iss-N must say what the change is to it. `Resolves: iss-N` says
# it fixes it, and RS001 above then requires the record to move in the same
# change; `Refs: iss-N` says touched-but-not-fixed and requires nothing of the
# ledger. A bare mention — the shape that let four fixed issues sit open in a
# managed repository's ledger, with the only evidence buried in commit prose —
# is refused here, before the merge.

d="$(newrepo rs004-bare-mention)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: the parser hole behind iss-999"
expect_refusal_naming "$d" "RS004 bare mention in a commit subject" \
	"RS004.*iss-999" -- commits main HEAD

# The load-bearing case the rule turns on: `Refs:` is INFORMATIONAL. It declares
# the relation (so RS004 is satisfied) and must NOT drag RS001's move
# requirement along with it — a commit that merely touches an issue's ground
# leaves the record exactly where it was.
d="$(newrepo rs004-refs-no-move)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "refactor: tidy the parser around the iss-999 ground

Refs: iss-999"
expect pass "$d" "RS004 Refs: declares the relation and demands no ledger move" -- commits main HEAD

# The other declaration, already RS001's: it satisfies RS004 too, so the two
# rules cannot double-refuse one honest commit.
d="$(newrepo rs004-resolves-declares)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: close the iss-999 hole

Resolves: iss-999"
expect pass "$d" "RS004 Resolves: is itself a declaration" -- commits main HEAD

# ONE spelling, deliberately. `Ref:`, `References:`, `See:` are not the trailer;
# admitting near-misses reopens the omission the rule closes, so a near-miss
# reads as what it is — an undeclared mention.
d="$(newrepo rs004-near-miss-trailer)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "refactor: tidy the parser

Ref: iss-999"
expect_refusal_naming "$d" "RS004 a near-miss trailer is not a declaration" \
	"RS004.*iss-999" -- commits main HEAD

# A merge commit's message is composed by the forge (`Merge pull request #N from
# …`) and can carry the branch's own text; the commits scan skips merges for the
# same reason RS001 does, so a mention inherited from a merged branch — already
# judged on that branch — is not re-refused here.
d="$(newrepo rs004-merge-exempt)"
git -C "$d" checkout -q -b side
echo "side" >>"$d/SIDE.md"
git -C "$d" add -A
git -C "$d" commit -qm "chore: side work

Refs: iss-999"
git -C "$d" checkout -q work
echo "work" >>"$d/WORK.md"
git -C "$d" add -A
git -C "$d" commit -qm "chore: work"
git -C "$d" merge -q --no-ff side -m "Merge branch 'side' — carries the iss-999 note"
expect pass "$d" "RS004 skips a merge commit's forge-composed message" -- commits main HEAD

# A declaration may name more than one id on one line: `Refs: iss-1, iss-2` is
# the conventional trailer shape, and refusing it made the author write the
# trailer twice or — the failure the rule exists to close — drop the second id.
# The vocabulary stays closed at two spellings; only the id LIST widens.
d="$(newrepo rs004-refs-list)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "refactor: tidy the ground around iss-999 and iss-998

Refs: iss-999, iss-998"
expect pass "$d" "RS004 a comma-separated Refs: list declares every id on the line" -- commits main HEAD

# The list widens over ISSUE ids only: a `Refs:` line naming an issue beside an
# id of another family is not a declaration, and the vocabulary stays that way
# (iss-2610090849280432). What the refusal owes the author is the reason. The
# line reads like a declaration, so a refusal asking for "exactly one
# declaration line" sends the reader looking for a line the commit appears to
# carry already; it must say the line was passed over because of its company.
d="$(newrepo rs004-refs-mixed-family)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "docs: record the parser ground

Refs: itd-2610090831227812, iss-999, itd-146"
expect_refusal_naming "$d" "RS004 a Refs: line mixing an issue with an intent names why it is passed over" \
	"RS004.*a Refs: line naming iss-999 beside an id of another family is not a declaration; put the issue ids on a Refs: line of their own" -- commits main HEAD

# The same company on a `Resolves:` line names the keyword the author wrote.
d="$(newrepo rs004-resolves-mixed-family)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: the parser hole

Resolves: iss-999, adr-12"
expect_refusal_naming "$d" "RS004 a Resolves: line mixing an issue with an ADR names why it is passed over" \
	"RS004.*a Resolves: line naming iss-999 beside an id of another family is not a declaration; put the issue ids on a Resolves: line of their own" -- commits main HEAD

# A decision id is company too: a `Refs:` line naming issues beside a dcn- id
# is passed over like one beside an intent, and the refusal says so rather than
# asking for a declaration the line appears to make.
d="$(newrepo rs004-refs-mixed-decision)"
printf '%s\n' "chore: restore records" "" "Refs: iss-999, dcn-2612100711599321" >"$d/msg.txt"
expect_refusal_naming "$d" "RS004 a Refs: line mixing an issue with a decision names why it is passed over" \
	"RS004.*a Refs: line naming iss-999 beside an id of another family is not a declaration" -- message msg.txt

# The diagnosis is the mixed line's alone: a near-miss spelling has no company
# to blame, and a refusal blaming one would send its reader to the wrong fix.
d="$(newrepo rs004-near-miss-not-mixed)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "refactor: tidy the parser

Ref: iss-999, itd-146"
expect_refusal_not_naming "$d" "RS004 a near-miss spelling is not blamed on its company" \
	"beside an id of another family" -- commits main HEAD

# The list form must not become an escape from RS001: every id a `Resolves:`
# line names is a declared resolution, so every one of them must move. RS001
# reads the whole line for that reason, not just its first id — a rule that read
# one id would let a comma carry the others past the move requirement.
d="$(newrepo rs004-resolves-list)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: close the iss-999 hole

Resolves: iss-999, iss-998"
expect_refusal_naming "$d" "RS001 reads every id in a Resolves: list" \
	"RS001.*declares 'Resolves: iss-998'" -- commits main HEAD

# --- RS004 on the pull-request form ------------------------------------------
#
# The same rule over the artefact a commit message cannot reach: the title and
# body a human types into the forge. The declaration lives in the BODY (a title
# has no room for a trailer), so the two are judged against one declaration set.
#
# A PR body is also the one artefact a later run may no longer see. A SQUASH
# merge taken outside the merge queue composes its commit from the pull-request
# TITLE plus the branch's commit bodies and drops the PR body entirely — so a
# mention that lives only in the title, declared only in the body, passes here
# and then fails RS004 on the post-merge commit, which carries the title's
# mention and none of the body's declaration. This repository's queue merges
# rather than squashes, so it bites only on a squash taken outside it; the
# remedy is to put the declaration where the mention is.

d="$(newrepo rs004-pr-title-bare)"
printf '%s' "fix: the parser hole behind iss-999" >"$d/title.txt"
printf '%s\n' "Tidies the parser." >"$d/body.md"
expect_refusal_naming "$d" "RS004 bare mention in a pull-request title" \
	"RS004.*title.*iss-999|RS004.*iss-999" -- pr title.txt body.md

d="$(newrepo rs004-pr-body-bare)"
printf '%s' "fix: the parser hole" >"$d/title.txt"
printf '%s\n' "Tidies the parser; the ground is the one iss-999 describes." >"$d/body.md"
expect_refusal_naming "$d" "RS004 bare mention in a pull-request body" \
	"RS004.*iss-999" -- pr title.txt body.md

d="$(newrepo rs004-pr-declared)"
printf '%s' "fix: the parser hole behind iss-999" >"$d/title.txt"
printf '%s\n' "Tidies the parser.

Refs: iss-999" >"$d/body.md"
expect pass "$d" "RS004 a title mention declared in the body" -- pr title.txt body.md

# A non-UTF-8 byte anywhere on a line must not hide the mention on it. Under a
# UTF-8 locale grep drops a line holding an invalid byte ENTIRELY (verified on
# BSD grep) and tr refuses it outright, so a title or body carrying one — a
# Latin-1 accent from an editor that never converted — got a silent pass from
# the whole rule. The gate pins LC_ALL=C for exactly that, so this case runs it
# under a UTF-8 locale on purpose. It is staged on the pull-request form rather
# than on a commit message because git transcodes a message it judges
# non-conforming, which would settle the fixture per platform instead of per
# rule.
d="$(newrepo rs004-latin1-byte)"
printf 'fix: the caf\xe9 parser hole behind iss-999' >"$d/title.txt"
printf '%s\n' "Tidies the parser." >"$d/body.md"
# The locale is named as a literal, set for the one call: a line that sets
# it from a variable is one abcd's shell guard refuses, since it cannot tell
# the value is UTF-8.
utf8_locale="$(locale -a 2>/dev/null | grep -iE '^(en_US|C)\.(utf-?8)$' | head -1 || true)"
case "$utf8_locale" in
en_US.*)
	LC_ALL=en_US.UTF-8 expect_refusal_naming "$d" "RS004 a mention on a line carrying a non-UTF-8 byte" \
		"RS004.*iss-999" -- pr title.txt body.md
	;;
C.*)
	LC_ALL=C.UTF-8 expect_refusal_naming "$d" "RS004 a mention on a line carrying a non-UTF-8 byte" \
		"RS004.*iss-999" -- pr title.txt body.md
	;;
*)
	expect_refusal_naming "$d" "RS004 a mention on a line carrying a non-UTF-8 byte" \
		"RS004.*iss-999" -- pr title.txt body.md
	;;
esac

d="$(newrepo rs004-pr-clean)"
printf '%s' "chore: tidy the parser" >"$d/title.txt"
printf '%s\n' "No record is named here." >"$d/body.md"
expect pass "$d" "RS004 a pull-request form naming no record" -- pr title.txt body.md

# RS004 over one commit message, the form the committed commit-msg hook runs so
# a bare mention is refused at the commit rather than at the preflight that
# lint-issues runs it in (iss-2610241424265464). It is the message half alone:
# no range and no ledger, so it needs nothing but the file.
d="$(newrepo rs004-message-bare)"
printf '%s\n' "fix: the parser hole behind iss-999" "" "Assisted-by: None" >"$d/msg.txt"
expect_refusal_naming "$d" "RS004 bare mention in a commit message" \
	"RS004.*iss-999.*Refs: iss-999" -- message msg.txt

d="$(newrepo rs004-message-declared)"
printf '%s\n' "fix: the parser hole behind iss-999" "" "Refs: iss-999" >"$d/msg.txt"
expect pass "$d" "RS004 a commit message declaring its mention" -- message msg.txt

d="$(newrepo rs004-message-list)"
printf '%s\n' "fix: iss-998 and iss-999" "" "Resolves: iss-998, iss-999" >"$d/msg.txt"
expect pass "$d" "RS004 a commit message declaring a list" -- message msg.txt

d="$(newrepo rs004-message-mixed)"
printf '%s\n' "fix: iss-999 behind itd-146" "" "Refs: itd-146, iss-999" >"$d/msg.txt"
expect_refusal_naming "$d" "RS004 a mixed-family line in a commit message" \
	"RS004.*iss-999.*a Refs: line naming iss-999 beside an id of another family" -- message msg.txt

d="$(newrepo rs004-message-crlf)"
printf 'fix: iss-999\r\n\r\nRefs: iss-999\r\n' >"$d/msg.txt"
expect pass "$d" "RS004 a CRLF commit message declaring its mention" -- message msg.txt

d="$(newrepo rs004-message-missing)"
out="$(cd "$d" && bash "$GATE" message no-such.txt 2>&1)" && rc=0 || rc=$?
if [ "$rc" -ne 2 ]; then
	printf 'cases: FAIL RS004 a missing message file — expected exit 2, got %d:\n%s\n' "$rc" "$out" >&2
	failures=$((failures + 1))
else
	printf 'cases: ok   RS004 a missing message file (exit 2, as expected)\n'
fi

# `-` reads the message on the standard input, the form the hook runs so that
# it writes no file before a shell runs the gate: refused and passed alike.
d="$(newrepo rs004-message-stdin)"
for c in "1|fix: the parser hole behind iss-999" "0|fix: the parser hole behind iss-999\n\nRefs: iss-999"; do
	want="${c%%|*}"
	out="$(cd "$d" && printf '%b\n' "${c#*|}" | bash "$GATE" message - 2>&1)" && rc=0 || rc=$?
	if [ "$rc" -ne "$want" ]; then
		printf 'cases: FAIL RS004 a commit message on standard input — expected exit %d, got %d:\n%s\n' "$want" "$rc" "$out" >&2
		failures=$((failures + 1))
	else
		printf 'cases: ok   RS004 a commit message on standard input (exit %d, as expected)\n' "$want"
	fi
done

# The message form never asks git about history, so a shallow clone, where the
# range forms refuse to run, judges a message all the same: the hook runs in
# whatever clone the commit is made in.
d="$(newrepo rs004-message-shallow-src)"
git -C "$d" commit -q --allow-empty -m "one"
git -C "$d" commit -q --allow-empty -m "two"
s="$tmproot/rs004-message-shallow"
git clone -q --depth 1 "file://$d" "$s"
printf '%s\n' "fix: the parser hole behind iss-999" >"$s/msg.txt"
expect_refusal_naming "$s" "RS004 a commit message in a shallow clone" \
	"RS004.*iss-999" -- message msg.txt

# --- RS005: a declared delivery must ship the intent --------------------------
#
# The intent-store twin of RS001 (itd-2609111003026787). A change that delivers
# an intent says so with `Delivers: itd-N`, and the named intent must ENTER
# .abcd/development/intents/shipped/ in the same range — which `abcd spec close`
# does as its close-hook, on the close after which no open spec names it. No
# trailer, no assertion: a planned intent nobody claims to have built is the
# ordinary state of the backlog, and the standing population of planned intents
# with open specs is deliberately out of this rule's reach.

INT_DIR=".abcd/development/intents"
SPC_DIR=".abcd/development/specs"

# newrepo_intents is newrepo plus a small intent store on main: itd-7 planned
# with spc-7 open, itd-8 planned with no spec (spec_id: null), itd-6 shipped
# with spc-6 closed, itd-9 a draft, itd-5 superseded.
newrepo_intents() {
	local d
	d="$(newrepo "$1")"
	git -C "$d" checkout -q main
	mkdir -p "$d/$INT_DIR/drafts" "$d/$INT_DIR/planned" "$d/$INT_DIR/shipped" \
		"$d/$INT_DIR/disciplines" "$d/$INT_DIR/superseded" "$d/$SPC_DIR/open" "$d/$SPC_DIR/closed"
	intent_fixture "$d" planned 7 spc-7
	intent_fixture "$d" planned 8 null
	intent_fixture "$d" shipped 6 spc-6
	intent_fixture "$d" drafts 9 null
	intent_fixture "$d" superseded 5 null
	spec_fixture "$d" open 7 itd-7
	spec_fixture "$d" closed 6 itd-6
	touch "$d/$INT_DIR/disciplines/.gitkeep"
	git -C "$d" add -A
	git -C "$d" commit -qm "baseline intents"
	git -C "$d" checkout -q -B work main
	echo "$d"
}

intent_fixture() {
	local d="$1" bucket="$2" n="$3" spec="$4"
	printf -- '---\nid: itd-%s\nslug: fixture-%s\nspec_id: %s\n---\n\n# Fixture intent %s\n' \
		"$n" "$n" "$spec" "$n" >"$d/$INT_DIR/$bucket/itd-$n-fixture-$n.md"
}

spec_fixture() {
	local d="$1" status="$2" n="$3" intent="$4"
	printf -- '---\nid: spc-%s\nslug: fixture-%s\nintent: %s\n---\n\n# Fixture spec %s\n' \
		"$n" "$n" "$intent" "$n" >"$d/$SPC_DIR/$status/spc-$n-fixture-$n.md"
}

# ship_intent stages what `abcd spec close spc-N` does to the tree: the spec
# moves open/ -> closed/, and the intent planned/ -> shipped/.
ship_intent() {
	local d="$1" n="$2" spec="${3:-$2}"
	git -C "$d" mv "$SPC_DIR/open/spc-$spec-fixture-$spec.md" "$SPC_DIR/closed/spc-$spec-fixture-$spec.md"
	git -C "$d" mv "$INT_DIR/planned/itd-$n-fixture-$n.md" "$INT_DIR/shipped/itd-$n-fixture-$n.md"
}

# Criterion 1: a declared delivery whose intent stays planned is refused, and the
# refusal names the command that closes its spec.
d="$(newrepo_intents rs005-left-planned)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect_refusal_naming "$d" "RS005 trailer, intent left in planned/ with its spec open" \
	"RS005 commit [0-9a-f]{12} declares 'Delivers: itd-7', but itd-7 does not enter $INT_DIR/shipped/ in main\\.\\.HEAD.*abcd spec close spc-7" -- commits main HEAD

d="$(newrepo_intents rs005-good)"
echo "touched" >>"$d/README.md"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect pass "$d" "RS005 trailer with the spec closed and the intent shipped" -- commits main HEAD

# The close may land in a later commit of the same change than the trailer: the
# rule reads the range, as RS001 does.
d="$(newrepo_intents rs005-close-in-later-commit)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "chore: close spc-7"
expect pass "$d" "RS005 trailer with the close in a later commit of the range" -- commits main HEAD

# Criterion 2: several declared, every unshipped one is named in the one run —
# whether they share a comma-separated line or stand on lines of their own.
d="$(newrepo_intents rs005-several)"
intent_fixture "$d" planned 4 spc-4
spec_fixture "$d" open 4 itd-4
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build three things

Delivers: itd-7, itd-8
Delivers: itd-4"
expect_refusal_naming "$d" "RS005 names the first of several unshipped intents" \
	"declares 'Delivers: itd-7'" -- commits main HEAD
expect_refusal_naming "$d" "RS005 names the second of several unshipped intents" \
	"declares 'Delivers: itd-8'" -- commits main HEAD
expect_refusal_naming "$d" "RS005 names an unshipped intent on its own trailer line" \
	"declares 'Delivers: itd-4'" -- commits main HEAD
expect_refusal_naming "$d" "RS005 counts every unshipped intent as its own violation" \
	"FAILED — 3 violation\\(s\\)" -- commits main HEAD

# Criterion 3 and 6: no trailer, no refusal — even with planned intents whose
# specs are open all around, and even when the change touches one of them.
d="$(newrepo_intents rs005-no-claim)"
echo "touched" >>"$d/README.md"
echo "An edit to the planned record." >>"$d/$INT_DIR/planned/itd-7-fixture-7.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: part of the thing"
expect pass "$d" "RS005 no trailer, planned intents with open specs are not refused" -- commits main HEAD

# Criterion 4: a bad id says which.
d="$(newrepo_intents rs005-absent-everywhere)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-404"
expect_refusal_naming "$d" "RS005 on an id with no record anywhere says so" \
	"itd-404 has no record at HEAD or at main" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 on an id with no record anywhere does not prescribe a rebase" \
	"[Rr]ebase" -- commits main HEAD

d="$(newrepo_intents rs005-already-shipped)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing again

Delivers: itd-6"
expect_refusal_naming "$d" "RS005 on an intent already shipped before the branch says to drop the trailer" \
	"itd-6 already sat in $INT_DIR/shipped/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 on an intent already shipped before the branch does not prescribe a rebase" \
	"[Rr]ebase" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 on an intent already shipped before the branch names no revert" \
	"revert" -- commits main HEAD

# The stale-branch shape: the branch shipped the intent honestly, the work was
# squash-merged so main holds the shipped record too, and the branch was never
# rebased. Both trees hold it in shipped/, so it enters nothing in the range.
d="$(newrepo_intents rs005-stale-branch)"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
git -C "$d" checkout -q main
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing (squash of work)"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS005 on a stale branch names the base-side ship and a rebase" \
	"itd-7 already sits in $INT_DIR/shipped/ at main .*squash of work.*[Rr]ebase onto main" -- commits main HEAD

# RS005's twin of the queue collision: a competitor shipped the intent while
# this entry waited, so the base is an ancestor of the head and holds it shipped.
d="$(newrepo_intents rs005-queue-collision)"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
git -C "$d" checkout -q main
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: a competing delivery that landed first"
queue_merge "$d"
expect_refusal_naming "$d" "RS005 in the queue names the competitor's landing" \
	"itd-7 already sits in $INT_DIR/shipped/ at main, placed there by .*competing delivery that landed first.*after this branch diverged.*while this change waited" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 in the queue does not call a competitor's landing pre-divergence history" \
	"before this branch diverged" -- commits main HEAD

d="$(newrepo_intents rs005-absent-here)"
git -C "$d" checkout -q main
intent_fixture "$d" planned 3 spc-3
spec_fixture "$d" open 3 itd-3
git -C "$d" add -A
git -C "$d" commit -qm "docs: plan itd-3 on main"
git -C "$d" checkout -q work
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-3"
expect_refusal_naming "$d" "RS005 on an intent absent from the head names the base's copy and a rebase" \
	"itd-3 has no record at HEAD, while main holds it in $INT_DIR/planned/.*[Rr]ebase onto main" -- commits main HEAD

# The spec table's last row: an intent planned with no spec has none to close,
# and a refusal naming `abcd spec close` would name a command with no argument.
d="$(newrepo_intents rs005-no-spec)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-8"
expect_refusal_naming "$d" "RS005 on a planned intent with no spec says it has none to close" \
	"itd-8 .*no spec to close" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 on a planned intent with no spec names no spec close" \
	"abcd spec close" -- commits main HEAD

# A draft and a superseded record are not delivered by closing anything.
d="$(newrepo_intents rs005-draft)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-9"
expect_refusal_naming "$d" "RS005 on a draft says it is unplanned" \
	"itd-9 .*$INT_DIR/drafts/.*not been planned" -- commits main HEAD

d="$(newrepo_intents rs005-superseded)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-5"
expect_refusal_naming "$d" "RS005 on a superseded intent says so" \
	"itd-5 .*$INT_DIR/superseded/" -- commits main HEAD

# 1:n specs (adr-2609151513118583): an intent ships on the close after which no
# open spec names it. Closing one spec while a remainder stays open leaves the
# intent planned, so the refusal names the spec still open — found by the spec's
# own `intent:` back-link, not by the intent's scalar spec_id.
d="$(newrepo_intents rs005-remainder-open)"
spec_fixture "$d" open 70 itd-7
git -C "$d" add -A
git -C "$d" commit -qm "docs: a remainder spec for itd-7"
git -C "$d" mv "$SPC_DIR/open/spc-7-fixture-7.md" "$SPC_DIR/closed/spc-7-fixture-7.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: part of the thing

Delivers: itd-7"
expect_refusal_naming "$d" "RS005 names the remainder spec still open" \
	"itd-7 .*abcd spec close spc-70" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 does not name a spec already closed" \
	"spec close spc-7[^0-9]" -- commits main HEAD

# Ids are compared canonically (recordid.SameID): a zero-padded trailer or
# back-link names the same record as the unpadded filename.
d="$(newrepo_intents rs005-padded)"
echo "touched" >>"$d/README.md"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-007"
expect pass "$d" "RS005 a zero-padded trailer names the same intent" -- commits main HEAD

d="$(newrepo_intents rs005-padded-backlink)"
spec_fixture "$d" open 71 itd-007
git -C "$d" add -A
git -C "$d" commit -qm "docs: a remainder spec with a padded back-link"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect_refusal_naming "$d" "RS005 finds an open spec through a zero-padded back-link" \
	"abcd spec close spc-71" -- commits main HEAD

# The fail-closed half of the canonical comparison (recordid.SameID): a
# back-link that is not an intent id at all — a bare number, or `null` — names
# no intent, so it is never offered as the spec to close.
d="$(newrepo_intents rs005-bare-backlink)"
spec_fixture "$d" open 72 7
spec_fixture "$d" open 73 null
git -C "$d" add -A
git -C "$d" commit -qm "docs: specs whose back-links name no intent"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect_refusal_not_naming "$d" "RS005 does not follow a back-link that is not an intent id" \
	"spc-7[23]" -- commits main HEAD

# A `Delivers:` line the rule cannot read is refused rather than passed over: the
# spec id, or the trailer in the wrong case, would otherwise be a declaration the
# author believes armed and the gate never sees. What makes a line such an
# attempt is an id-shaped token in its value; a line without one is prose.
for spelling in "Delivers: spc-7" "delivers: itd-7" "Delivers: itd-7 and itd-8"; do
	d="$(newrepo_intents "rs005-malformed-$(printf '%s' "$spelling" | tr -c 'a-z0-9' '-')")"
	echo "touched" >>"$d/README.md"
	ship_intent "$d" 7
	git -C "$d" add -A
	git -C "$d" commit -qm "feat: build the thing

$spelling"
	expect_refusal_naming "$d" "RS005 refuses the unreadable trailer '$spelling'" \
		"RS005 commit [0-9a-f]{12} carries a delivery line RS005 cannot read.*Delivers: itd-N" -- commits main HEAD
done

# Criterion 3: a change that declares no delivery is refused nothing — and a body
# line that merely begins with the word is not a declaration. The second message
# is main's own 182474f5, whose wrapped prose puts `deliver:` at a line start;
# RS005 refused it until a near-miss had to carry an id-shaped token.
prose_bodies=(
	"feat: build the thing

Delivers: the thing"
	"fix: name the update verb from version --check and the schema-too-new refusals

itd-130 shipped \`abcd update\` and promised two things its surfaces did not
deliver: that \`version --check\` would follow \"update available\" with the
next line to type, and that the eight schema-too-new refusals would name a
verb instead of the verbless \"upgrade abcd\"."
)
for i in "${!prose_bodies[@]}"; do
	d="$(newrepo_intents "rs005-prose-$i")"
	echo "touched" >>"$d/README.md"
	git -C "$d" add -A
	git -C "$d" commit -qm "${prose_bodies[$i]}"
	expect pass "$d" "RS005 passes a prose line that starts with the word (body $i)" -- commits main HEAD
done

# An empty spec store's open/: the lookup for open specs naming the intent finds
# no file at all, and must answer "none" rather than end the run. Closing spc-7
# leaves open/ with nothing in it, and the declared itd-8 is planned with no spec.
d="$(newrepo_intents rs005-open-empty)"
echo "touched" >>"$d/README.md"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-8"
expect_refusal_naming "$d" "RS005 with an empty open/ still diagnoses the planned intent" \
	"itd-8 .*no spec to close" -- commits main HEAD

# RS001's entering-from-outside fix on the intent store: a reslug inside
# shipped/ on the base's side does not satisfy a stale `Delivers:`
# (iss-2609012047551175's twin).
d="$(newrepo_intents rs005-base-reslugged)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing again

Delivers: itd-6"
git -C "$d" checkout -q main
git -C "$d" mv "$INT_DIR/shipped/itd-6-fixture-6.md" "$INT_DIR/shipped/itd-6-reslugged.md"
git -C "$d" commit -qm "docs: reslug itd-6"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS005 a base-side reslug inside shipped/ does not satisfy a stale trailer" \
	"itd-6 already sat in $INT_DIR/shipped/ before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD

# RS001's merge-base split on the intent store: a base-side edit of an intent
# already shipped at the merge base is not a placement (iss-2609012047566360's
# twin).
d="$(newrepo_intents rs005-base-body-edit)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing again

Delivers: itd-6"
git -C "$d" checkout -q main
echo "A later note on the shipped intent." >>"$d/$INT_DIR/shipped/itd-6-fixture-6.md"
git -C "$d" add -A
git -C "$d" commit -qm "docs: annotate itd-6"
git -C "$d" checkout -q work
expect_refusal_not_naming "$d" "RS005 a base-side edit of an intent shipped at the merge base does not prescribe a rebase" \
	"[Rr]ebase" -- commits main HEAD

# --- A revert in the range withdraws a declaration (iss-2609240646533487) -----
#
# Once a commit carrying `Delivers:` is on a pushed branch, a revert is the one
# honest way to take the delivery back — and the trailer stays in the range. The
# revert names the reverted commit in git's own words, and that withdraws it.
d="$(newrepo_intents rs005-reverted-delivery)"
echo "touched" >>"$d/README.md"
ship_intent "$d" 7
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
git -C "$d" revert --no-edit HEAD >/dev/null
expect pass "$d" "RS005 a delivery reverted in the same range is withdrawn" -- commits main HEAD

# A revert of the revert reinstates the declaration, and the rule holds it again.
d="$(newrepo_intents rs005-revert-reverted)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
git -C "$d" revert --no-edit HEAD >/dev/null
git -C "$d" revert --no-edit HEAD >/dev/null
expect_refusal_naming "$d" "RS005 a revert of the revert reinstates the declaration" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD

# A "reverts" line naming a commit OUTSIDE the range withdraws nothing: the
# range's own declaration stands.
d="$(newrepo_intents rs005-revert-outside-range)"
echo "touched" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
echo "more" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "Revert something on main

This reverts commit $(git -C "$d" rev-parse main)."
expect_refusal_naming "$d" "RS005 a revert naming a commit outside the range withdraws nothing" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD

# The same withdrawal for RS001: a resolution reverted on the branch puts the
# record back in open/, and its `Resolves:` goes with it.
d="$(newrepo rs001-reverted-resolution)"
resolve_record "$d"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
git -C "$d" revert --no-edit HEAD >/dev/null
expect pass "$d" "RS001 a resolution reverted in the same range is withdrawn" -- commits main HEAD

# A wontfix/ disposition reverted by git takes the record back out too.
d="$(newrepo rs001-reverted-wontfix)"
git -C "$d" mv "$ISS_DIR/open/iss-999-a-fixture.md" "$ISS_DIR/wontfix/iss-999-a-fixture.md"
git -C "$d" commit -qm "chore: wontfix the fixture

Resolves: iss-999"
git -C "$d" revert --no-edit HEAD >/dev/null
expect pass "$d" "RS001 a wontfix disposition reverted in the same range is withdrawn" -- commits main HEAD

# A withdrawal is judged on the deed, never on the line. The revert line is text
# anyone can type: a fix with no ledger move, then one README line under a
# hand-written "This reverts commit" naming it, withdrew the `Resolves:` — a fix
# without its resolution passing RS001 on one added message line. The revert
# takes no record out of a terminal folder, so the declaration stands.
d="$(newrepo rs001-handwritten-revert)"
echo "the fix" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
echo "an unrelated line" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "Revert \"fix: something\"

This reverts commit $(git -C "$d" rev-parse HEAD)."
expect_refusal_naming "$d" "RS001 a hand-written revert line over a commit that reverts nothing withdraws nothing" \
	"declares 'Resolves: iss-999', but iss-999 does not enter" -- commits main HEAD

# The deed must be the declared record's: a hand-written revert that takes a
# DIFFERENT record out of resolved/ withdraws nothing for iss-999.
d="$(newrepo rs001-handwritten-revert-other-record)"
git -C "$d" checkout -q main
printf -- '---\nschema_version: 1\nid: "iss-998"\n---\nAnother fixture issue.\n' >"$d/$ISS_DIR/resolved/iss-998-other.md"
git -C "$d" add -A
git -C "$d" commit -qm "chore: resolve another record"
git -C "$d" checkout -q -B work main
echo "the fix" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
git -C "$d" rm -q "$ISS_DIR/resolved/iss-998-other.md"
git -C "$d" commit -qm "Revert \"fix: something\"

This reverts commit $(git -C "$d" rev-parse HEAD)."
expect_refusal_naming "$d" "RS001 a hand-written revert taking another record out withdraws nothing for the declared one" \
	"declares 'Resolves: iss-999', but iss-999 does not enter" -- commits main HEAD

# The RS005 twin of the hand-written line: a delivery that shipped nothing is not
# withdrawn by a commit that takes nothing out of shipped/.
d="$(newrepo_intents rs005-handwritten-revert)"
echo "the thing" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
echo "an unrelated line" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "Revert \"feat: build the thing\"

This reverts commit $(git -C "$d" rev-parse HEAD)."
expect_refusal_naming "$d" "RS005 a hand-written revert line over a commit that reverts nothing withdraws nothing" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD

# The deed must also be the REVERTED commit's. A fix declares `Resolves:` and
# moves nothing; a separate commit moves the record into resolved/; a third
# undoes that move under a line naming the fix. The revert's diff does take
# iss-999 out of resolved/, but the commit it names never put it there, so the
# fix's declaration is not withdrawn: the record is open at head and RS001
# refuses the trailer.
d="$(newrepo rs001-revert-names-another-commit)"
echo "the fix" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
a="$(git -C "$d" rev-parse HEAD)"
resolve_record "$d"
git -C "$d" commit -qm "chore: move the record"
git -C "$d" mv "$ISS_DIR/resolved/iss-999-a-fixture.md" "$ISS_DIR/open/iss-999-a-fixture.md"
git -C "$d" commit -qm "Revert \"fix: something\"

This reverts commit $a."
expect_refusal_naming "$d" "RS001 a revert naming a commit that never moved the record withdraws nothing" \
	"declares 'Resolves: iss-999', but iss-999 does not enter" -- commits main HEAD

# The RS005 twin: the delivery declared on a commit that ships nothing, the
# intent shipped by a separate commit, and that shipping undone under a line
# naming the declaring commit.
d="$(newrepo_intents rs005-revert-names-another-commit)"
echo "the thing" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
a="$(git -C "$d" rev-parse HEAD)"
ship_intent "$d" 7
git -C "$d" commit -qm "chore: close the spec"
git -C "$d" mv "$INT_DIR/shipped/itd-7-fixture-7.md" "$INT_DIR/planned/itd-7-fixture-7.md"
git -C "$d" mv "$SPC_DIR/closed/spc-7-fixture-7.md" "$SPC_DIR/open/spc-7-fixture-7.md"
git -C "$d" commit -qm "Revert \"feat: build the thing\"

This reverts commit $a."
expect_refusal_naming "$d" "RS005 a revert naming a commit that never shipped the intent withdraws nothing" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD

# The honest shape still withdraws when the reverted commit is not the tip: a
# resolution, an unrelated commit after it, then `git revert` of the resolution
# itself. The revert takes out of resolved/ exactly what the named commit put in.
d="$(newrepo rs001-revert-of-earlier-resolution)"
resolve_record "$d"
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
a="$(git -C "$d" rev-parse HEAD)"
echo "later work" >>"$d/README.md"
git -C "$d" add -A
git -C "$d" commit -qm "docs: later work"
git -C "$d" revert --no-edit "$a" >/dev/null
expect pass "$d" "RS001 a git revert of an earlier resolution still withdraws it" -- commits main HEAD

# A file in a terminal folder that is not a record is not a move. Here the
# resolution also adds wontfix/.gitkeep, so its revert's diff lists that file
# last; the reader of the revert's diff once took the loop's last failed test
# for its own status and ended the gate at exit 2 with no refusal line.
d="$(newrepo rs001-revert-lists-a-non-record-last)"
git -C "$d" rm -q "$ISS_DIR/wontfix/.gitkeep"
git -C "$d" commit -qm "chore: drop the placeholder"
resolve_record "$d"
mkdir -p "$d/$ISS_DIR/wontfix"
touch "$d/$ISS_DIR/wontfix/.gitkeep"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
git -C "$d" revert --no-edit HEAD >/dev/null
expect pass "$d" "RS001 a revert whose diff lists a non-record file last still withdraws" -- commits main HEAD

# A record file sits directly in its status folder and is named <id>.md or
# <id>-<slug>.md. A file under a terminal folder that has an id-shaped name but
# not that shape — nested one directory down, or not markdown — names no record,
# so it neither enters the folder nor, reverted, leaves it. When the id was read
# from the basename alone, adding such a file satisfied a trailer, and a
# `git revert` of the commit that added it withdrew the trailer.
d="$(newrepo rs001-nested-file-enters-nothing)"
mkdir -p "$d/$ISS_DIR/resolved/x"
printf -- '---\nschema_version: 1\nid: "iss-1"\n---\nNested.\n' >"$d/$ISS_DIR/resolved/x/iss-1.md"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-1"
# The lookup agrees with the derivation: record_path answers only a record
# file, so the nested file is no record at all, and the diagnosis says so as it
# does for the non-.md file below, rather than reading the nested path's folder
# as the record's status.
expect_refusal_naming "$d" "RS001 a nested file under resolved/ is not a record entering it" \
	"declares 'Resolves: iss-1', but iss-1 has no record" -- commits main HEAD

d="$(newrepo rs001-non-md-file-enters-nothing)"
echo "not a record" >"$d/$ISS_DIR/resolved/iss-4242.txt"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-4242"
expect_refusal_naming "$d" "RS001 a non-.md file under resolved/ is not a record entering it" \
	"declares 'Resolves: iss-4242', but iss-4242 has no record" -- commits main HEAD

# The revert half: odd files added under resolved/ and declared, then the commit
# reverted. Nothing was put in, so nothing is withdrawn, and each trailer is
# judged — and refused — as not entering.
d="$(newrepo rs001-odd-files-revert)"
mkdir -p "$d/$ISS_DIR/resolved/x"
echo "not a record" >"$d/$ISS_DIR/resolved/README.md"
printf -- '---\nschema_version: 1\nid: "iss-1"\n---\nNested.\n' >"$d/$ISS_DIR/resolved/x/iss-1.md"
echo "not a record" >"$d/$ISS_DIR/resolved/iss-4242.txt"
git -C "$d" add -A
git -C "$d" commit -qm "fix: something

Resolves: iss-1, iss-4242"
git -C "$d" revert --no-edit HEAD >/dev/null
expect_refusal_naming "$d" "RS001 reverting a nested file withdraws nothing for its id" \
	"declares 'Resolves: iss-1', but iss-1 has no record" -- commits main HEAD
expect_refusal_naming "$d" "RS001 reverting a non-.md file withdraws nothing for its id" \
	"declares 'Resolves: iss-4242', but iss-4242 has no record" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 reverting odd files reports no withdrawal" \
	"is withdrawn" -- commits main HEAD

# The merge-base half: a nested id-shaped file already under resolved/ at the
# fork is not the record sitting there, so the honest move of the real record
# out of open/ still enters.
d="$(newrepo rs001-nested-file-at-base-is-not-terminal)"
git -C "$d" checkout -q main
mkdir -p "$d/$ISS_DIR/resolved/x"
printf -- '---\nschema_version: 1\nid: "iss-999"\n---\nNested.\n' >"$d/$ISS_DIR/resolved/x/iss-999.md"
git -C "$d" add -A
git -C "$d" commit -qm "chore: a nested file"
git -C "$d" checkout -q -B work main
resolve_record "$d"
git -C "$d" commit -qm "fix: something

Resolves: iss-999"
expect pass "$d" "RS001 a nested file under resolved/ at the fork does not make the record terminal" -- commits main HEAD

# The RS005 twins: under shipped/, a nested or non-.md file names no intent, so
# it neither ships one nor, reverted, withdraws a delivery.
d="$(newrepo_intents rs005-nested-file-enters-nothing)"
mkdir -p "$d/$INT_DIR/shipped/x"
cat "$d/$INT_DIR/planned/itd-7-fixture-7.md" >"$d/$INT_DIR/shipped/x/itd-7-fixture-7.md"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect_refusal_naming "$d" "RS005 a nested file under shipped/ is not an intent entering it" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD

d="$(newrepo_intents rs005-non-md-file-enters-nothing)"
echo "not a record" >"$d/$INT_DIR/shipped/itd-7.txt"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect_refusal_naming "$d" "RS005 a non-.md file under shipped/ is not an intent entering it" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD

d="$(newrepo_intents rs005-odd-files-revert)"
mkdir -p "$d/$INT_DIR/shipped/x"
cat "$d/$INT_DIR/planned/itd-7-fixture-7.md" >"$d/$INT_DIR/shipped/x/itd-7-fixture-7.md"
echo "not a record" >"$d/$INT_DIR/shipped/itd-8.txt"
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the things

Delivers: itd-7, itd-8"
git -C "$d" revert --no-edit HEAD >/dev/null
expect_refusal_naming "$d" "RS005 reverting a nested file withdraws nothing for its id" \
	"declares 'Delivers: itd-7', but itd-7 does not enter" -- commits main HEAD
expect_refusal_naming "$d" "RS005 reverting a non-.md file withdraws nothing for its id" \
	"declares 'Delivers: itd-8', but itd-8 does not enter" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 reverting odd files reports no withdrawal" \
	"is withdrawn" -- commits main HEAD

# The base half: a non-.md id-shaped file already under shipped/ at the base is
# not the intent sitting there, so the honest close still ships it.
d="$(newrepo_intents rs005-non-md-file-at-base-is-not-shipped)"
git -C "$d" checkout -q main
echo "not a record" >"$d/$INT_DIR/shipped/itd-7.txt"
git -C "$d" add -A
git -C "$d" commit -qm "chore: a stray file"
git -C "$d" checkout -q -B work main
ship_intent "$d" 7
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-7"
expect pass "$d" "RS005 a non-.md file under shipped/ at the base does not make the intent shipped" -- commits main HEAD

# The lookups share the predicate too. intent_path answers only an intent file,
# so a nested planned/x/itd-77.md is no intent and the delivery is told there is
# no record, not diagnosed from the nested path's bucket.
d="$(newrepo_intents rs005-nested-intent-is-no-record)"
mkdir -p "$d/$INT_DIR/planned/x"
intent_fixture "$d" planned/x 77 null
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-77"
expect_refusal_naming "$d" "RS005 a nested file under planned/ is not the intent the lookup finds" \
	"declares 'Delivers: itd-77', but itd-77 has no record" -- commits main HEAD

# open_specs_for derives spec ids through the same predicate: a nested
# open/x/spc-88.md naming itd-8 is not an open spec, so the refusal does not
# send the reader to close it.
d="$(newrepo_intents rs005-nested-spec-is-not-open)"
mkdir -p "$d/$SPC_DIR/open/x"
spec_fixture "$d" open/x 88 itd-8
git -C "$d" add -A
git -C "$d" commit -qm "feat: build the thing

Delivers: itd-8"
expect_refusal_not_naming "$d" "RS005 a nested file under specs/open/ is not an open spec naming the intent" \
	"spc-88" -- commits main HEAD
expect_refusal_naming "$d" "RS005 a nested spec leaves the intent with no spec to close" \
	"itd-8 does not enter .* with no spec to close" -- commits main HEAD

# Criterion 5: the intent rule's refusal has the issue rule's shape and exit
# code — compared here, not judged by a reviewer. Both fixtures are the ordinary
# case (a trailer whose record stays where it was); each refusal is normalised by
# ONE pattern that fixes the shape, and the two must agree byte for byte after it,
# exit code included.
shape_of() {
	local repo="$1" out rc=0
	out="$(cd "$repo" && bash "$GATE" commits main HEAD 2>&1 >/dev/null)" || rc=$?
	printf 'exit=%d\n' "$rc"
	printf '%s\n' "$out" | sed -E \
		"s/^check-issue-resolution: RS[0-9]{3} commit [0-9a-f]{12} declares '[A-Z][a-z]+: [a-z]{3}-[0-9]+', but [a-z]{3}-[0-9]+ does not enter [^ ]+( or [^ ]+)? in main\\.\\.HEAD[.,] .* or drop the trailer\\.\$/check-issue-resolution: <RULE> commit <SHA> declares '<TRAILER>: <ID>', but <ID> does not enter <DEST> in <RANGE>. <REMEDY> or drop the trailer./"
}
d_iss="$(newrepo rs005-shape-issue)"
echo "touched" >>"$d_iss/README.md"
git -C "$d_iss" add -A
git -C "$d_iss" commit -qm "fix: something

Resolves: iss-999"
d_itd="$(newrepo_intents rs005-shape-intent)"
echo "touched" >>"$d_itd/README.md"
git -C "$d_itd" add -A
git -C "$d_itd" commit -qm "feat: something

Delivers: itd-7"
shape_iss="$(shape_of "$d_iss")"
shape_itd="$(shape_of "$d_itd")"
if [ "$shape_iss" != "$shape_itd" ]; then
	printf 'cases: FAIL RS005 refusal shape differs from RS001'"'"'s:\n--- RS001\n%s\n--- RS005\n%s\n' "$shape_iss" "$shape_itd" >&2
	failures=$((failures + 1))
elif ! grep -q '<RULE> commit <SHA>' <<<"$shape_itd" || ! grep -qx 'exit=1' <<<"$shape_itd"; then
	printf 'cases: FAIL RS005 refusal shape — the normaliser matched neither refusal, so the comparison proves nothing:\n%s\n' "$shape_itd" >&2
	failures=$((failures + 1))
else
	printf 'cases: ok   RS005 refusal has RS001'"'"'s message shape and exit code\n'
fi

# --- The way that keeps the commits (iss-2612232158296143) --------------------
#
# A record that became terminal at the base after the branch diverged was told
# only to rebase or to drop the trailer, and neither fits a branch built from
# merges: a rebase rewrites every commit its reviews and receipts name. The
# refusal also names the way that keeps them, and only the form that fits:
# whether the base is merged already is whether the head reaches it. A record
# terminal before the branch diverged keeps the one remedy it has (asserted
# beside each such fixture's own cases).

REC="$ISS_DIR/resolved/iss-999-a-fixture.md"
OPEN_REC="$ISS_DIR/open/iss-999-a-fixture.md"

commit_all() {
	git -C "$1" add -A
	git -C "$1" commit -qm "$2"
}

# collided <name> <own|same> [extra-file]: work resolves iss-999 with a
# `Resolves:`, the extra file in the same commit, and main resolves it too after
# the fork. `own` gives each side its own note, so merging main conflicts; `same`
# leaves the two copies equal, as a merge queue needs to form its entry.
collided() {
	local d
	d="$(newrepo "$1")"
	resolve_record "$d"
	[ "$2" = same ] || echo "resolved on work" >>"$d/$REC"
	[ -z "${3:-}" ] || echo "the fix" >"$d/$3"
	commit_all "$d" "fix: something

Resolves: iss-999"
	git -C "$d" checkout -q main
	resolve_record "$d"
	[ "$2" = same ] || echo "resolved on main" >>"$d/$REC"
	commit_all "$d" "fix: main's own resolution"
	git -C "$d" checkout -q work
	echo "$d"
}

# merge_taking_main <repo> <path>: the merge of main that conflicts on the
# record, settled with main's copy.
merge_taking_main() {
	git -C "$1" merge -q --no-ff --no-edit main >/dev/null 2>&1 || true
	git -C "$1" checkout -q main -- "$2"
	commit_all "$1" "Merge branch 'main' into work"
}

# take_back <repo> <declaring-sha> <record> <back-to> <id>: the first commit of
# the way on a merged base, and take_main the second.
take_back() {
	mkdir -p "$1/$(dirname "$4")"
	git -C "$1" mv "$3" "$4"
	commit_all "$1" "chore: move the record back

This reverts commit $2.
Refs: $5"
}

take_main() {
	git -C "$1" checkout -q main -- "$2"
	git -C "$1" rm -q "$3"
	git -C "$1" commit -qm "chore: take the copy main holds"
}

# same_as_main <repo> <label> <path>...: the way ends with main's copy standing.
same_as_main() {
	local repo="$1" label="$2"
	shift 2
	if git -C "$repo" diff --quiet main HEAD -- "$@"; then
		printf 'cases: ok   %s (the copy of main stands)\n' "$label"
	else
		printf 'cases: FAIL %s — the records differ from those of main\n' "$label" >&2
		failures=$((failures + 1))
	fi
}

d="$(collided keep-unmerged own)"
own="$(git -C "$d" rev-parse work)"
expect_refusal_naming "$d" "RS001 on a stale branch names a revert of the declaring commit beside the rebase" \
	"[Rr]ebase onto main.*merging main alone does not cure this.*git revert $own.*then merge main and keep its copy.*main's copy of the record stands at $REC" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 on a branch that has not merged the base names no merged-base form" \
	"is merged here already" -- commits main HEAD

# Shape A: the commit moves only the record; reverted, then main merged.
git -C "$d" revert --no-edit HEAD >/dev/null
git -C "$d" merge -q --no-ff --no-edit main
expect pass "$d" "the named way passes: revert, then merge the base" -- commits main HEAD
same_as_main "$d" "after revert and merge" "$ISS_DIR"

# Shape C: the declaring commit holds the fix too; only the record is reverted.
d="$(collided keep-unmerged-with-fix own fix.txt)"
git -C "$d" revert --no-commit HEAD >/dev/null
git -C "$d" checkout -q HEAD -- fix.txt
git -C "$d" commit -q --no-edit
git -C "$d" merge -q --no-ff --no-edit main
expect pass "$d" "the named way passes with the commit's other changes kept" -- commits main HEAD
same_as_main "$d" "after a revert that keeps the fix" "$ISS_DIR"
if [ -f "$d/fix.txt" ]; then
	printf 'cases: ok   the fix survives the way that keeps the commits\n'
else
	printf 'cases: FAIL the fix did not survive the way that keeps the commits\n' >&2
	failures=$((failures + 1))
fi

# Shape B: main merged and nothing else. Still refused, naming the form for a
# merged base.
d="$(collided keep-merged own)"
own="$(git -C "$d" rev-parse work)"
merge_taking_main "$d" "$REC"
expect_refusal_naming "$d" "RS001 merging the base alone is still refused, naming the form for a merged base" \
	"merging main alone does not cure this, and main's closing is merged here already.*one commit that moves $REC back to $ISS_DIR/open/.*This reverts commit $own\\..*Refs: iss-999.*second commit that takes main's copy again" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 on a merged base does not prescribe git revert" \
	"git revert" -- commits main HEAD

# Shape D: that form, followed. Stopped after its first commit it leaves the
# record open over the base's closing, which RS007 refuses: a revert that only
# takes back a closing made in the range is no reopening, even with its `Refs:`.
take_back "$d" "$own" "$REC" "$OPEN_REC" iss-999
expect_refusal_naming "$d" "RS007 a take-back with its Refs: line is no deliberate reopening" \
	"RS007 iss-999 stands in $ISS_DIR/open/" -- commits main HEAD
take_main "$d" "$REC" "$OPEN_REC"
expect pass "$d" "the named way passes on a merged base" -- commits main HEAD
same_as_main "$d" "after the way on a merged base" "$ISS_DIR"

# In the queue the head is the queue's merge, so the base reads as merged; the
# author's branch has not merged it, and the named form must work there too.
d="$(collided keep-queue same)"
own="$(git -C "$d" rev-parse work)"
queue_merge "$d"
expect_refusal_naming "$d" "RS001 in the queue names the form for a merged base" \
	"[Rr]ebase onto main.*main's closing is merged here already.*This reverts commit $own\\..*Refs: iss-999" -- commits main HEAD
git -C "$d" checkout -q work
take_back "$d" "$own" "$REC" "$OPEN_REC" iss-999
take_main "$d" "$REC" "$OPEN_REC"
expect pass "$d" "the form named in the queue passes on the branch" -- commits main HEAD
git -C "$d" checkout -q -B queue main
git -C "$d" merge -q --no-ff --no-edit work
expect pass "$d" "and passes when the queue forms the entry again" -- commits main HEAD

# `git revert` copies the subject, so where that names the issue the revert needs
# a `Refs:` line of its own, and the form asks for one.
d="$(collided keep-unmerged-named own)"
git -C "$d" commit -q --amend -m "fix: iss-999, something

Resolves: iss-999"
own="$(git -C "$d" rev-parse work)"
expect_refusal_naming "$d" "RS001 the unmerged form asks for the Refs: line too" \
	"git revert $own.*add the line 'Refs: iss-999' to that message" -- commits main HEAD
git -C "$d" revert --no-edit HEAD >/dev/null
git -C "$d" commit -q --amend -m "$(git -C "$d" show -s --format=%B HEAD)

Refs: iss-999"
git -C "$d" merge -q --no-ff --no-edit main
expect pass "$d" "the named way passes where the subject names the id" -- commits main HEAD

# The RS005 twins. The record goes back to planned/.
SHIPPED_REC="$INT_DIR/shipped/itd-7-fixture-7.md"
PLANNED_REC="$INT_DIR/planned/itd-7-fixture-7.md"

collided_intent() {
	local d
	d="$(newrepo_intents "$1")"
	ship_intent "$d" 7
	[ "$2" = same ] || echo "shipped on work" >>"$d/$SHIPPED_REC"
	commit_all "$d" "feat: build the thing

Delivers: itd-7"
	git -C "$d" checkout -q main
	ship_intent "$d" 7
	[ "$2" = same ] || echo "shipped on main" >>"$d/$SHIPPED_REC"
	commit_all "$d" "feat: main's own delivery"
	git -C "$d" checkout -q work
	echo "$d"
}

d="$(collided_intent keep-intent-unmerged own)"
own="$(git -C "$d" rev-parse work)"
expect_refusal_naming "$d" "RS005 on a stale branch names a revert of the declaring commit beside the rebase" \
	"[Rr]ebase onto main.*git revert $own.*back in $INT_DIR/planned/.*then merge main.*main's copy of the record stands at $SHIPPED_REC" -- commits main HEAD
git -C "$d" revert --no-edit HEAD >/dev/null
git -C "$d" merge -q --no-ff --no-edit main
expect pass "$d" "the named way passes for an intent: revert, then merge the base" -- commits main HEAD
same_as_main "$d" "intent, after revert and merge" "$INT_DIR" "$SPC_DIR"

d="$(collided_intent keep-intent-queue same)"
own="$(git -C "$d" rev-parse work)"
queue_merge "$d"
expect_refusal_naming "$d" "RS005 in the queue names the form for a merged base" \
	"[Rr]ebase onto main.*main's closing is merged here already.*moves $SHIPPED_REC back to $INT_DIR/planned/.*This reverts commit $own\\..*Refs: itd-7" -- commits main HEAD

d="$(collided_intent keep-intent-merged own)"
own="$(git -C "$d" rev-parse work)"
merge_taking_main "$d" "$SHIPPED_REC"
take_back "$d" "$own" "$SHIPPED_REC" "$PLANNED_REC" itd-7
take_main "$d" "$SHIPPED_REC" "$PLANNED_REC"
expect pass "$d" "the named way passes for an intent on a merged base" -- commits main HEAD
same_as_main "$d" "intent, after the way on a merged base" "$INT_DIR"

# --- RS007: a merge must not reopen a closed record (iss-2612240200150552) ----
#
# A branch that holds the base's closing of an issue, takes back a closing of its
# own and merges again meets no conflict: the common ancestor has the record
# closed, so only the branch changed it, and it stays in open/. No declaration
# in the range is left unmet, so only the trees can show it: closed at the merge
# base, open at the head.

# reopened <name> [line]: the order that reopens. work closes iss-999, main
# closes it too, work merges main, takes its own closing back (the line added to
# the revert's message, when given), and merges main once more.
reopened() {
	local d
	d="$(newrepo "$1")"
	resolve_record "$d"
	commit_all "$d" "fix: something

Resolves: iss-999"
	git -C "$d" checkout -q main
	resolve_record "$d"
	commit_all "$d" "chore: main's closing"
	echo "A later note on the record." >>"$d/$REC"
	commit_all "$d" "docs: annotate the closed record"
	git -C "$d" checkout -q work
	git -C "$d" merge -q --no-ff --no-edit main
	git -C "$d" revert --no-edit 'HEAD^1' >/dev/null
	if [ -n "${2:-}" ]; then
		git -C "$d" commit -q --amend -m "$(git -C "$d" show -s --format=%B HEAD)

$2"
	fi
	git -C "$d" checkout -q main
	echo "later work" >"$d/later.txt"
	commit_all "$d" "chore: later work on main"
	git -C "$d" checkout -q work
	git -C "$d" merge -q --no-ff --no-edit main
	echo "$d"
}

d="$(reopened rs007-reopened)"
if [ -f "$d/$OPEN_REC" ] && [ ! -f "$d/$REC" ]; then
	printf 'cases: ok   RS007 fixture: the last merge leaves the record open, with no conflict\n'
else
	printf 'cases: FAIL RS007 fixture does not reopen the record, so its cases prove nothing\n' >&2
	failures=$((failures + 1))
fi
closer="$(git -C "$d" log -n1 --format=%h --grep="main's closing" main)"
expect_refusal_naming "$d" "RS007 a merge that reopens a closed record names the record, the closing and the way back" \
	"RS007 iss-999 stands in $ISS_DIR/open/ at HEAD.*$ISS_DIR/resolved/ holds it at [0-9a-f]{12}.*$closer chore: main's closing closed it on main's side.*git checkout main -- $REC.*git rm $OPEN_REC" -- commits main HEAD
take_main "$d" "$REC" "$OPEN_REC"
expect pass "$d" "RS007 the way back it names passes" -- commits main HEAD

# The `Refs:` line on the take-back changes nothing.
d="$(reopened rs007-reopened-with-refs "Refs: iss-999")"
expect_refusal_naming "$d" "RS007 the take-back with a Refs: line is still refused" \
	"RS007 iss-999" -- commits main HEAD

# closed_on_main <name>: main closes iss-999, and work is cut after that.
closed_on_main() {
	local d
	d="$(newrepo "$1")"
	git -C "$d" checkout -q main
	resolve_record "$d"
	commit_all "$d" "chore: close the record"
	git -C "$d" checkout -q -B work main
	echo "$d"
}

d="$(closed_on_main rs007-deliberate)"
git -C "$d" mv "$REC" "$OPEN_REC"
commit_all "$d" "chore: reopen a record the fix did not cure

Refs: iss-999"
expect pass "$d" "RS007 a deliberate reopening with a Refs: line passes" -- commits main HEAD
git -C "$d" checkout -q main
echo "later work" >"$d/later.txt"
commit_all "$d" "chore: later work on main"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
expect pass "$d" "RS007 a deliberate reopening followed by a merge of the base passes" -- commits main HEAD

d="$(closed_on_main rs007-undeclared)"
git -C "$d" mv "$REC" "$OPEN_REC"
commit_all "$d" "chore: reopen a record"
expect_refusal_naming "$d" "RS007 a reopening that names no record is refused" \
	"RS007 iss-999.*chore: close the record closed it" -- commits main HEAD

# A `Refs:` line on a commit that does not itself move the record says nothing
# about reopening it.
git -C "$d" commit -q --allow-empty -m "chore: a note

Refs: iss-999"
expect_refusal_naming "$d" "RS007 a Refs: line on a commit that moves no record admits nothing" \
	"RS007 iss-999" -- commits main HEAD

# wontfix/ is a closed folder too.
d="$(newrepo rs007-wontfix)"
git -C "$d" checkout -q main
git -C "$d" mv "$OPEN_REC" "$ISS_DIR/wontfix/iss-999-a-fixture.md"
commit_all "$d" "chore: wontfix the record"
git -C "$d" checkout -q -B work main
git -C "$d" mv "$ISS_DIR/wontfix/iss-999-a-fixture.md" "$OPEN_REC"
commit_all "$d" "chore: reopen a record"
expect_refusal_naming "$d" "RS007 a record closed in wontfix/ is held too" \
	"RS007 iss-999.*$ISS_DIR/wontfix/ holds it" -- commits main HEAD

# A merge's own resolution can reopen a record with no other commit in the
# range; the trees show it all the same.
d="$(closed_on_main rs007-merge-only)"
git -C "$d" checkout -q main
echo "later work" >"$d/later.txt"
commit_all "$d" "chore: later work on main"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-commit main
git -C "$d" mv "$REC" "$OPEN_REC"
commit_all "$d" "Merge branch 'main' into work"
expect_refusal_naming "$d" "RS007 a merge commit alone that reopens a record is refused" \
	"RS007 iss-999" -- commits main HEAD

# The comparison is with the merge base, never the base's tip: a branch cut
# before a closing holds the record open and never touched it.
d="$(newrepo rs007-cut-before)"
echo "work" >"$d/work.txt"
commit_all "$d" "chore: unrelated work"
git -C "$d" checkout -q main
resolve_record "$d"
commit_all "$d" "chore: close the record"
git -C "$d" checkout -q work
expect pass "$d" "RS007 a branch cut before the closing passes" -- commits main HEAD

# --- The base moved on after the merge (iss-2612232158296143) -----------------
#
# "Terminal before the branch diverged" is asked of the declaring commit's own
# fork point, not of the merge base: a branch that has merged the base's closing
# holds it at the merge base too once the base moves on, and was told only to
# drop the trailer. The form follows what the head holds: with the closing
# merged, "revert, then merge the base" would reopen the record with no conflict.

main_moves_on() {
	git -C "$1" checkout -q main
	echo "later work" >>"$1/later.txt"
	commit_all "$1" "chore: later work on main"
	git -C "$1" checkout -q work
}

# merges_again <repo> <label>: after the way, the base merged once more.
merges_again() {
	git -C "$1" merge -q --no-ff --no-edit main
	expect pass "$1" "$2" -- commits main HEAD
}

d="$(collided keep-moved-on own)"
own="$(git -C "$d" rev-parse work)"
merge_taking_main "$d" "$REC"
main_moves_on "$d"
expect_refusal_naming "$d" "RS001 a base that moved on after the merge is still a closing from the base" \
	"the closing came from main's side.*[Rr]ebase onto main.*main's closing is merged here already.*moves $REC back to $ISS_DIR/open/.*This reverts commit $own\\." -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 a base that moved on after the merge gets no git revert" \
	"git revert|before this branch diverged" -- commits main HEAD
take_back "$d" "$own" "$REC" "$OPEN_REC" iss-999
take_main "$d" "$REC" "$OPEN_REC"
expect pass "$d" "the named way passes after the base moved on" -- commits main HEAD
merges_again "$d" "and passes with the base merged again"
same_as_main "$d" "after the base moved on and was merged again" "$ISS_DIR"

d="$(collided_intent keep-intent-moved-on own)"
own="$(git -C "$d" rev-parse work)"
merge_taking_main "$d" "$SHIPPED_REC"
main_moves_on "$d"
expect_refusal_naming "$d" "RS005 a base that moved on after the merge is still a delivery from the base" \
	"the closing came from main's side.*[Rr]ebase onto main.*main's closing is merged here already.*moves $SHIPPED_REC back to $INT_DIR/planned/.*This reverts commit $own\\." -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 a base that moved on after the merge gets no git revert" \
	"git revert|before this branch diverged" -- commits main HEAD
take_back "$d" "$own" "$SHIPPED_REC" "$PLANNED_REC" itd-7
take_main "$d" "$SHIPPED_REC" "$PLANNED_REC"
expect pass "$d" "the named way passes for an intent after the base moved on" -- commits main HEAD
merges_again "$d" "and passes for an intent with the base merged again"
same_as_main "$d" "intent, after the base moved on and was merged again" "$INT_DIR"

# The later base commit may move the record itself. The copy to take back is the
# one held here; the copy to end with is the base's.
WONT_REC="$ISS_DIR/wontfix/iss-999-a-fixture.md"
d="$(collided keep-moved-folder own)"
own="$(git -C "$d" rev-parse work)"
merge_taking_main "$d" "$REC"
git -C "$d" checkout -q main
git -C "$d" mv "$REC" "$WONT_REC"
commit_all "$d" "chore: the base disposes of the record anew"
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 a base that moved the record after the merge names the copy held here to take back" \
	"moves $REC back to $ISS_DIR/open/.*main's copy of the record stands at $WONT_REC" -- commits main HEAD
take_back "$d" "$own" "$REC" "$OPEN_REC" iss-999
take_main "$d" "$WONT_REC" "$OPEN_REC"
expect pass "$d" "the named way passes when the base moved the record" -- commits main HEAD
merges_again "$d" "and passes with that base merged again"
same_as_main "$d" "after the base moved the record" "$ISS_DIR"

# A record already terminal at the declaring commit's own fork point names no
# way, however the branch met the base afterwards: merged, a later edit of the
# record included, and then moved past.
drop_only() {
	expect_refusal_naming "$1" "$2: says to drop the trailer" \
		"already sat in $3 before this branch diverged from main.*[Dd]rop the trailer" -- commits main HEAD
	expect_refusal_not_naming "$1" "$2: names no way" \
		"[Rr]ebase|revert|merged here" -- commits main HEAD
}

d="$(closed_on_main keep-terminal-at-fork)"
echo "touched" >>"$d/README.md"
commit_all "$d" "fix: something else

Resolves: iss-999"
git -C "$d" checkout -q main
echo "A later note on the record." >>"$d/$REC"
commit_all "$d" "docs: annotate the closed record"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
drop_only "$d" "RS001 terminal at the fork, the base merged later" "$ISS_DIR/resolved/"
main_moves_on "$d"
drop_only "$d" "RS001 terminal at the fork, the base merged and then moved on" "$ISS_DIR/resolved/"

d="$(newrepo_intents keep-intent-terminal-at-fork)"
echo "touched" >>"$d/README.md"
commit_all "$d" "feat: build the thing again

Delivers: itd-6"
git -C "$d" checkout -q main
echo "A later note on the shipped intent." >>"$d/$INT_DIR/shipped/itd-6-fixture-6.md"
commit_all "$d" "docs: annotate itd-6"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
drop_only "$d" "RS005 shipped at the fork, the base merged later" "$INT_DIR/shipped/"
main_moves_on "$d"
drop_only "$d" "RS005 shipped at the fork, the base merged and then moved on" "$INT_DIR/shipped/"

# --- RS007: a `git revert` of a closing on the base is a deliberate reopening --
#
# Everyday work: a fix on the base turns out wrong and is taken back. The message
# names the commit it reverts, and that commit's own diff closed the record.

d="$(closed_on_main rs007-revert-of-base)"
git -C "$d" revert --no-edit HEAD >/dev/null
expect pass "$d" "RS007 a git revert of a closing on the base passes with no Refs: line" -- commits main HEAD
main_moves_on "$d"
merges_again "$d" "RS007 and passes with the base merged after it"

d="$(newrepo rs007-revert-of-merged-closing)"
echo "work" >"$d/work.txt"
commit_all "$d" "chore: unrelated work"
git -C "$d" checkout -q main
resolve_record "$d"
commit_all "$d" "chore: close the record"
closing="$(git -C "$d" rev-parse main)"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
git -C "$d" revert --no-edit "$closing" >/dev/null
expect pass "$d" "RS007 a git revert of a closing merged since the fork passes" -- commits main HEAD

d="$(closed_on_main rs007-revert-names-no-closing)"
git -C "$d" checkout -q main
echo "later work" >"$d/later.txt"
commit_all "$d" "chore: later work on main"
git -C "$d" checkout -q -B work main
git -C "$d" mv "$REC" "$OPEN_REC"
commit_all "$d" "Revert \"chore: later work on main\"

This reverts commit $(git -C "$d" rev-parse main)."
expect_refusal_naming "$d" "RS007 the same words over a commit that never moved the record are refused" \
	"RS007 iss-999" -- commits main HEAD
expect_refusal_naming "$d" "RS007 the refusal names both ways to reopen on purpose" \
	"To reopen it on purpose.*git revert.*either way, put the line 'Refs: iss-999' in that commit's message" -- commits main HEAD

# A whole merge taken back. Changes land as merge commits, so `git revert -m 1`
# is how a faulty one is undone, and one merge can close many records. The merge
# has no diff of its own: what it brought to its first parent is what counts.
d="$(newrepo rs007-revert-of-a-merge)"
git -C "$d" checkout -q main
printf -- '---\nschema_version: 1\nid: "iss-998"\n---\nAnother fixture issue.\n' >"$d/$ISS_DIR/open/iss-998-other.md"
commit_all "$d" "chore: capture another record"
git -C "$d" checkout -q -b change
resolve_record "$d"
git -C "$d" mv "$ISS_DIR/open/iss-998-other.md" "$ISS_DIR/resolved/iss-998-other.md"
commit_all "$d" "fix: a change that closes two records"
git -C "$d" checkout -q main
git -C "$d" merge -q --no-ff --no-edit change
git -C "$d" checkout -q -B work main
git -C "$d" revert --no-edit -m 1 HEAD >/dev/null
if [ -f "$d/$OPEN_REC" ] && [ -f "$d/$ISS_DIR/open/iss-998-other.md" ]; then
	printf 'cases: ok   RS007 fixture: the revert of the merge reopens both records\n'
else
	printf 'cases: FAIL RS007 fixture: the revert of the merge did not reopen both records\n' >&2
	failures=$((failures + 1))
fi
expect pass "$d" "RS007 a git revert of a merge on the base reopens every record it closed" -- commits main HEAD

# merged_beside <name>: main closes iss-999, then merges a branch cut before the
# closing, so the merge's first parent is the closing commit; work is cut after.
merged_beside() {
	local d
	d="$(newrepo "$1")"
	git -C "$d" checkout -q main
	git -C "$d" checkout -q -b change
	echo "side" >"$d/side.txt"
	commit_all "$d" "chore: unrelated side work"
	git -C "$d" checkout -q main
	resolve_record "$d"
	commit_all "$d" "chore: close the record"
	git -C "$d" merge -q --no-ff --no-edit change
	git -C "$d" checkout -q -B work main
	echo "$d"
}

# The merge brought no closing to its first parent, and the record is moved back
# by hand in the revert. git's message names the closing commit on its second
# line, "changes made to <sha>.", which says nothing is reverted there.
d="$(merged_beside rs007-revert-of-an-unrelated-merge)"
git -C "$d" revert --no-commit -m 1 HEAD >/dev/null
git -C "$d" mv "$REC" "$OPEN_REC"
git -C "$d" commit -q --no-edit
message="$(git -C "$d" log -1 --format=%B)"
if grep -qx "changes made to $(git -C "$d" rev-parse 'main^1')\\." <<<"$message"; then
	printf 'cases: ok   RS007 fixture: the second line of the message names the closing commit\n'
else
	printf 'cases: FAIL RS007 fixture: the message does not name the closing commit on its second line:\n%s\n' "$message" >&2
	failures=$((failures + 1))
fi
expect_refusal_naming "$d" "RS007 a revert of a merge that never touched the record admits nothing" \
	"RS007 iss-999" -- commits main HEAD

# -m 2 takes back the other side: the record reopens, and the closing was never
# in what the merge brought to its first parent.
d="$(merged_beside rs007-revert-of-the-other-side)"
git -C "$d" revert --no-edit -m 2 HEAD >/dev/null
expect_refusal_naming "$d" "RS007 a revert with -m 2 needs its Refs: line" \
	"RS007 iss-999" -- commits main HEAD

# A merge made inside the range and reverted there is no closing on the base.
d="$(newrepo rs007-revert-of-a-merge-in-range)"
git -C "$d" checkout -q -b change
resolve_record "$d"
commit_all "$d" "fix: something"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit change
inside="$(git -C "$d" rev-parse HEAD)"
git -C "$d" checkout -q main
resolve_record "$d"
commit_all "$d" "chore: main's closing"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
git -C "$d" revert --no-edit -m 1 "$inside" >/dev/null
git -C "$d" commit -q --amend -m "$(git -C "$d" show -s --format=%B HEAD)

Refs: iss-999"
expect_refusal_naming "$d" "RS007 a revert of a merge made inside the range is still refused" \
	"RS007 iss-999" -- commits main HEAD

# --- Two merge bases -----------------------------------------------------------
#
# A branch that merged another branch the base merged too has two merge bases
# with the base: that branch, and the commit of the base it was cut from. Plain
# `git merge-base` names one of them.

# dated <repo> <date> <message>: a commit at a set time, so that the order git
# names merge bases in does not turn on the second the fixture ran in.
dated() {
	git -C "$1" add -A
	GIT_AUTHOR_DATE="$2" GIT_COMMITTER_DATE="$2" git -C "$1" commit -qm "$3"
}

# two_merge_bases <repo> <label>: the fixture is the shape its cases are about.
two_merge_bases() {
	if [ "$(git -C "$1" merge-base --all main work | grep -c .)" = 2 ]; then
		printf 'cases: ok   %s fixture: main and work have two merge bases\n' "$2"
	else
		printf 'cases: FAIL %s fixture does not have two merge bases, so its cases prove nothing\n' "$2" >&2
		failures=$((failures + 1))
	fi
}

# both_closed <name>: `other`, cut before the last commit on main, closes
# iss-999; work closes it with a `Resolves:` and merges other; main merges other.
# The merge base git names first holds the record open.
both_closed() {
	local d
	d="$(newrepo "$1")"
	git -C "$d" checkout -q main
	echo "last" >"$d/last.txt"
	dated "$d" 2026-03-02T00:00:00Z "chore: the last commit on main"
	git -C "$d" checkout -q -b other 'main^'
	resolve_record "$d"
	echo "resolved on other" >>"$d/$REC"
	dated "$d" 2026-03-01T00:00:00Z "chore: other's closing"
	git -C "$d" checkout -q -B work main
	resolve_record "$d"
	echo "resolved on work" >>"$d/$REC"
	commit_all "$d" "fix: something

Resolves: iss-999"
	git -C "$d" merge -q --no-ff --no-edit other >/dev/null 2>&1 || true
	git -C "$d" checkout -q other -- "$REC"
	commit_all "$d" "Merge branch 'other' into work"
	git -C "$d" checkout -q main
	git -C "$d" merge -q --no-ff --no-edit other
	git -C "$d" checkout -q work
	echo "$d"
}

d="$(both_closed bases-rs001)"
two_merge_bases "$d" "RS001"
own="$(git -C "$d" log -n1 --format=%H --grep='^Resolves: iss-999' work)"
expect_refusal_naming "$d" "RS001 a closing held at either merge base is merged here already" \
	"main's closing is merged here already.*moves $REC back to $ISS_DIR/open/.*This reverts commit $own\\." -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 with two merge bases prescribes no git revert" \
	"git revert" -- commits main HEAD
take_back "$d" "$own" "$REC" "$OPEN_REC" iss-999
expect_refusal_naming "$d" "RS007 a record one of the merge bases holds closed is held" \
	"RS007 iss-999.*a merge base of main and HEAD.*git checkout main -- $REC" -- commits main HEAD
take_main "$d" "$REC" "$OPEN_REC"
expect pass "$d" "the way named with two merge bases passes" -- commits main HEAD
same_as_main "$d" "after the way with two merge bases" "$ISS_DIR"

d="$(newrepo_intents bases-rs005)"
git -C "$d" checkout -q main
echo "last" >"$d/last.txt"
dated "$d" 2026-03-02T00:00:00Z "chore: the last commit on main"
git -C "$d" checkout -q -b other 'main^'
ship_intent "$d" 7
echo "shipped on other" >>"$d/$SHIPPED_REC"
dated "$d" 2026-03-01T00:00:00Z "chore: other's delivery"
git -C "$d" checkout -q -B work main
ship_intent "$d" 7
echo "shipped on work" >>"$d/$SHIPPED_REC"
commit_all "$d" "feat: build the thing

Delivers: itd-7"
own="$(git -C "$d" rev-parse work)"
git -C "$d" merge -q --no-ff --no-edit other >/dev/null 2>&1 || true
git -C "$d" checkout -q other -- "$SHIPPED_REC"
commit_all "$d" "Merge branch 'other' into work"
git -C "$d" checkout -q main
git -C "$d" merge -q --no-ff --no-edit other
git -C "$d" checkout -q work
two_merge_bases "$d" "RS005"
expect_refusal_naming "$d" "RS005 a delivery held at either merge base is merged here already" \
	"main's closing is merged here already.*moves $SHIPPED_REC back to $INT_DIR/planned/.*This reverts commit $own\\." -- commits main HEAD
take_back "$d" "$own" "$SHIPPED_REC" "$PLANNED_REC" itd-7
take_main "$d" "$SHIPPED_REC" "$PLANNED_REC"
expect pass "$d" "the way named for an intent with two merge bases passes" -- commits main HEAD

# A record the base's tip holds open is not this change's reopening. main closes,
# work merges that, main takes the closing back, work merges main again.
d="$(newrepo bases-reopened-on-base)"
echo "work" >"$d/work.txt"
commit_all "$d" "chore: unrelated work"
git -C "$d" checkout -q main
resolve_record "$d"
dated "$d" 2026-01-01T00:00:00Z "chore: close the record"
git -C "$d" checkout -q -b other main
echo "side" >"$d/side.txt"
dated "$d" 2026-03-02T00:00:00Z "chore: side work cut from the closing"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
git -C "$d" checkout -q main
mkdir -p "$d/$ISS_DIR/open"
git -C "$d" mv "$REC" "$OPEN_REC"
dated "$d" 2026-03-01T00:00:00Z "chore: reopen it on main

Refs: iss-999"
git -C "$d" checkout -q work
git -C "$d" merge -q --no-ff --no-edit main
expect pass "$d" "RS007 a record the base reopened and the branch merged passes" -- commits main HEAD
# Then each side merges `other`, which still holds the record closed.
git -C "$d" merge -q --no-ff --no-edit other
git -C "$d" checkout -q main
git -C "$d" merge -q --no-ff --no-edit other
git -C "$d" checkout -q work
two_merge_bases "$d" "reopened on the base"
expect pass "$d" "RS007 and passes with a second merge base that still holds it closed" -- commits main HEAD
resolve_record "$d"
commit_all "$d" "fix: close it again

Resolves: iss-999"
expect pass "$d" "RS001 closing that record again passes" -- commits main HEAD

# `git merge-base` answering 1 means there is none; any other failure is a fault.
d="$(closed_on_main bases-fault)"
echo "work" >"$d/work.txt"
commit_all "$d" "chore: unrelated work"
mkdir -p "$tmproot/failing-merge-base"
printf '%s\n' '#!/usr/bin/env bash' \
	'for a in "$@"; do [ "$a" != --is-ancestor ] || exec "$REAL_GIT" "$@"; done' \
	'for a in "$@"; do [ "$a" != merge-base ] || exit 128; done' \
	'exec "$REAL_GIT" "$@"' >"$tmproot/failing-merge-base/git"
chmod +x "$tmproot/failing-merge-base/git"
real_git="$(command -v git)"
out="$(cd "$d" && REAL_GIT="$real_git" PATH="$tmproot/failing-merge-base:$PATH" bash "$GATE" commits main HEAD 2>&1)" && rc=0 || rc=$?
if [ "$rc" -eq 2 ] && grep -q 'git merge-base failed' <<<"$out"; then
	printf 'cases: ok   a failed merge-base listing is a fault, exit 2\n'
else
	printf 'cases: FAIL a failed merge-base listing must exit 2 and say so, got exit %d:\n%s\n' "$rc" "$out" >&2
	failures=$((failures + 1))
fi

# --- Unusual file names --------------------------------------------------------
#
# A refusal names a record by its id where its file name is unusual. An ordinary
# name prints as the cases above read it.

UNUSUAL="file name holds characters no record name has"

# unusual_reopening <name> <file> <pattern-the-output-must-not-carry>
unusual_reopening() {
	local d
	d="$(closed_on_main "$1")"
	mkdir -p "$d/$ISS_DIR/open"
	git -C "$d" mv "$REC" "$ISS_DIR/open/$2"
	commit_all "$d" "chore: reopen a record"
	expect_refusal_naming "$d" "RS007 $1: names the record by its id" \
		"RS007 iss-999 stands in $ISS_DIR/open/.*$UNUSUAL" -- commits main HEAD
	expect_refusal_not_naming "$d" "RS007 $1: leaves the file name out" \
		"$3|git checkout|git rm" -- commits main HEAD
}

unusual_reopening unusual-semicolon 'iss-999-a;b c.md' ';b c'
unusual_reopening unusual-quote "iss-999-a 'b' c.md" "'b'"

# The name main holds is the unusual one, in both forms of the way.
odd='iss-999-a;b c.md'
d="$(newrepo unusual-on-base)"
git -C "$d" checkout -q main
git -C "$d" mv "$OPEN_REC" "$ISS_DIR/open/$odd"
commit_all "$d" "chore: rename the record"
git -C "$d" checkout -q -B work main
for side in work main; do
	git -C "$d" checkout -q "$side"
	git -C "$d" mv "$ISS_DIR/open/$odd" "$ISS_DIR/resolved/$odd"
	echo "resolved on $side" >>"$d/$ISS_DIR/resolved/$odd"
	commit_all "$d" "fix: something

Resolves: iss-999"
done
git -C "$d" checkout -q work
expect_refusal_naming "$d" "RS001 an unusual name, base not merged: names the record by its id" \
	"RS001 commit [0-9a-f]{12} declares 'Resolves: iss-999'.*$UNUSUAL" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 an unusual name, base not merged: prints no file name" \
	";b c" -- commits main HEAD
merge_taking_main "$d" "$ISS_DIR/resolved/$odd"
expect_refusal_naming "$d" "RS001 an unusual name, base merged: names the record by its id" \
	"RS001 commit [0-9a-f]{12} declares 'Resolves: iss-999'.*$UNUSUAL" -- commits main HEAD
expect_refusal_not_naming "$d" "RS001 an unusual name, base merged: prints no file name" \
	";b c" -- commits main HEAD

d="$(newrepo unusual-stamp)"
printf -- '---\nschema_version: 1\nid: "iss-999"\nresolved_by:\n  commit: "feedfacefeedface"\n---\nA fixture issue.\n' \
	>"$d/$ISS_DIR/resolved/$odd"
git -C "$d" rm -q "$OPEN_REC"
commit_all "$d" "chore: a record with a stamp that names nothing"
expect_refusal_naming "$d" "RS003 an unusual name: names the record by its id" \
	"RS003 iss-999 stamps resolved_by.commit 'feedfacefeedface'.*$UNUSUAL" -- ledger HEAD
expect_refusal_not_naming "$d" "RS003 an unusual name: prints no file name" \
	";b c" -- ledger HEAD

# Text from a file or a message that the check could not read is not quoted back.
# A name holding a line break is read as two lines, so the path of the second is
# no path of the ledger.
d="$(newrepo unread-path)"
printf -- '---\nschema_version: 1\nid: "iss-999"\nresolved_by:\n  commit: "feedfacefeedface"\n---\nA fixture issue.\n' \
	>"$d/$ISS_DIR/resolved/"$'x\n12345odd words.md'
commit_all "$d" "chore: a file whose name holds a line break"
expect_refusal_naming "$d" "RS003 a path it cannot read: names the rule and the commit" \
	"RS003 a file under $ISS_DIR/ stamps resolved_by.commit 'feedfacefeedface'" -- ledger HEAD
expect_refusal_not_naming "$d" "RS003 a path it cannot read: quotes none of it" \
	"odd words" -- ledger HEAD

d="$(newrepo_intents unread-spec-id)"
intent_fixture "$d" planned 8 "odd words here"
commit_all "$d" "feat: build the thing

Delivers: itd-8"
expect_refusal_naming "$d" "RS005 a spec id it cannot read: names the rule and the commit" \
	"RS005 commit [0-9a-f]{12} declares 'Delivers: itd-8'.*a spec_id that is no spec id" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 a spec id it cannot read: quotes none of it" \
	"odd words" -- commits main HEAD

d="$(newrepo_intents closed-spec-id)"
intent_fixture "$d" planned 8 "spc-9999"
commit_all "$d" "feat: build the thing

Delivers: itd-8"
expect_refusal_naming "$d" "RS005 a spec id it can read: names the spec" \
	"RS005 commit [0-9a-f]{12} declares 'Delivers: itd-8'.*its spec spc-9999 is closed" -- commits main HEAD

d="$(newrepo_intents unread-delivery-line)"
echo "touched" >>"$d/README.md"
commit_all "$d" "feat: build the thing

Delivers: itd-7 odd words here"
expect_refusal_naming "$d" "RS005 a line it cannot read: names the rule and the commit" \
	"RS005 commit [0-9a-f]{12} carries a delivery line RS005 cannot read \(one of its 'Delivers:' lines\).*Delivers: itd-N" -- commits main HEAD
expect_refusal_not_naming "$d" "RS005 a line it cannot read: quotes none of it" \
	"odd words" -- commits main HEAD

if [ "$failures" -gt 0 ]; then
	printf 'cases: FAILED — %d case(s) did not behave\n' "$failures" >&2
	exit 1
fi
echo "cases: OK — every rule refused its violating fixture and passed its clean one"
