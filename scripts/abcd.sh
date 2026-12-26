#!/usr/bin/env bash
# The source checkout's own abcd (iss-2610241240133009): the tree's binary,
# built to the checkout's local tier and run there, so its exit code reaches
# the caller. `go run ./cmd/abcd` turned every nonzero exit into 1, so exit 2
# (a usage error, a guard that could not judge) and exit 3 (reserve: back off)
# arrived as the 1 a guard block also exits with.
#
# `go build -o` relinks only when an input changed: it compares the build ID it
# would write with the one the existing binary carries, so an unchanged tree
# costs a hash of its inputs and no compile. The build goes to a private name
# that starts as a hard link to the current binary, then is renamed into place,
# so a call running at the same moment runs the old binary or the new one,
# never one half written, even where go copies its output across file systems.
#
# -buildvcs=false builds what `go run` built: no VCS stamp, so no `git status`
# on every call, and one binary whether the tree is the main checkout or a
# linked worktree (where go finds no .git directory to stamp from). The path is
# abcdrepo.CheckoutBuildRel, and the script names the binary it has just built
# in ABCD_CHECKOUT_BUILD (abcdrepo.CheckoutBuildEnv) before it runs it, which is
# how vintage.CheckoutBuild tells the tree as it stands from a copy left in the
# tier and run directly. In a checkout this account cannot write to, the build
# goes to a private temporary directory instead, runs as a child, and is
# removed afterwards.
#
# -trimpath takes the checkout's directory out of go's compile key, so every
# worktree of a repository reuses one compiled copy of each package rather than
# adding its own to the build cache, and two trees that match link one binary.
#
# The build is the tree as it stands, however old, so a tree more than a day
# behind origin's default branch or its own upstream, as last fetched, is named
# in one line on stderr first (iss-2612022220481334, behind_note below). It
# never fetches, never refuses and never touches the exit code.
#
# Usage: scripts/abcd.sh <verb> [args...] from the checkout root, or by its path
# (or a symlink to it) from anywhere; the verb runs in the caller's working
# directory. A tree that does not build exits 2 and runs nothing, so a broken
# build never reads as a guard's block.
set -euo pipefail
# The mark below vouches for the build this run makes and starts, and for
# nothing an earlier run left in the environment.
unset ABCD_CHECKOUT_BUILD
# A go test this checkout's gate starts finds no home folder of the person's:
# the gate gives it this path, which nobody can make, as HOME (itself and every
# other command keep the real one). It is set for this repository alone.
export ABCD_TEST_HOME=/a-test-must-set-its-own-HOME
# And the gate is asked to start every command under a write refusal for the
# person's listed settings files and folders, as the Makefile asks (macOS only).
export ABCD_PROTECT_RUNS=1

src="${BASH_SOURCE[0]}"
while [ -L "$src" ]; do
	dir="$(CDPATH='' cd -P -- "$(dirname -- "$src")" && pwd)"
	src="$(readlink -- "$src")"
	case $src in /*) ;; *) src="$dir/$src" ;; esac
done
root="$(CDPATH='' cd -P -- "$(dirname -- "$src")/.." && pwd)"
if [ ! -f "$root/cmd/abcd/main.go" ]; then
	# The folder in its ~ form, as every abcd surface prints a home path. The
	# literal ~ is the output wanted, not an expansion left undone.
	shown="$root"
	# shellcheck disable=SC2088
	case $root in "${HOME:-/nonexistent}"/*) shown="~/${root#"$HOME"/}" ;; esac
	echo "scripts/abcd.sh: $shown holds no cmd/abcd/main.go, so it is not a source checkout of abcd; nothing ran" >&2
	exit 2
fi

# behind_note: one line on stderr when the tree lacks changes that landed on
# origin's default branch or on the branch's upstream, as last fetched, the
# oldest of them more than a day ago. origin's default branch is read as ahoy
# reads it: refs/remotes/origin/HEAD, else origin's main, master, trunk or
# develop, the first there is. A change is a commit on that branch's
# first-parent line, so the age is when the branch first moved past the tree,
# not when a merged branch's own commits were made. A repository whose config
# names no origin is passed over with no git spent: its config is read as a
# file, through the .git folder or a linked worktree's .git file and its
# commondir. Where there is an origin it costs two git calls, both local
# reads: one listing of the upstream and the candidate branches, and the
# first-parent log, which verifies no signature whatever log.showSignature
# says. Neither has a deadline: there is no portable one (macOS has no
# timeout), and dcn-2612022356262040 says why they go without. Any failure,
# and a session whose GIT_DIR points git elsewhere, says nothing.
behind_note() {
	local dotgit="$root/.git" gitdir="" common="" line="" up="" out="" ct="" ref=""
	local n=0 oldest="" where="" now="" days="" what="" branch="" refs="" def="" name="" ref_up=""
	[ -z "${GIT_DIR:-}" ] || return 0
	if [ -d "$dotgit" ]; then
		gitdir="$dotgit"
		common="$dotgit"
	elif [ -f "$dotgit" ]; then
		IFS= read -r line <"$dotgit" || [ -n "$line" ] || return 0
		gitdir="${line#gitdir: }"
		[ "$gitdir" != "$line" ] || return 0
		case $gitdir in /*) ;; *) gitdir="$root/$gitdir" ;; esac
		common="$gitdir"
		if [ -f "$gitdir/commondir" ]; then
			line=""
			IFS= read -r line <"$gitdir/commondir" || [ -n "$line" ] || return 0
			case $line in /*) common="$line" ;; *) common="$gitdir/$line" ;; esac
		fi
	else
		return 0
	fi
	grep -qs '^\[remote "origin"\]' "$common/config" || return 0
	line=""
	IFS= read -r line <"$gitdir/HEAD" 2>/dev/null || true
	case $line in "ref: refs/heads/"*) branch="${line#ref: }" ;; esac
	refs="$(git -C "$root" for-each-ref --format='%(refname) %(upstream)' ${branch:+"$branch"} refs/remotes/origin/HEAD refs/remotes/origin/main refs/remotes/origin/master refs/remotes/origin/trunk refs/remotes/origin/develop 2>/dev/null)" || return 0
	while read -r ref ref_up; do
		[ -z "$branch" ] || [ "$ref" != "$branch" ] || up="$ref_up"
	done <<<"$refs"
	# A local upstream is the branch config's text as written, so only a ref
	# name is passed to git log, never what could read as an option.
	case $up in refs/*) ;; *) up="" ;; esac
	for name in HEAD main master trunk develop; do
		while read -r ref ref_up; do
			[ "$ref" != "refs/remotes/origin/$name" ] || def="$ref"
		done <<<"$refs"
		[ -z "$def" ] || break
	done
	[ -n "$def$up" ] || return 0
	out="$(git -C "$root" log --no-show-signature --ignore-missing --first-parent --format='%ct %S' '^HEAD' ${def:+"$def"} ${up:+"$up"} -- 2>/dev/null)" || return 0
	[ -n "$out" ] || return 0
	while read -r ct ref; do
		case $ct in '' | *[!0-9]*) continue ;; esac
		n=$((n + 1))
		if [ -z "$oldest" ] || [ "$ct" -lt "$oldest" ]; then
			oldest="$ct"
			where="$ref"
		fi
	done <<<"$out"
	[ -n "$oldest" ] || return 0
	now="$(date +%s 2>/dev/null)" || return 0
	case $now in '' | *[!0-9]*) return 0 ;; esac
	[ $((now - oldest)) -gt 86400 ] || return 0
	days=$(((now - oldest) / 86400))
	case $where in
	refs/remotes/origin/HEAD) what="origin's default branch" ;;
	refs/remotes/*) what="${where#refs/remotes/}" ;;
	*) what="${where#refs/heads/}" ;;
	esac
	[ "$days" -eq 1 ] && days="1 day" || days="$days days"
	[ "$n" -eq 1 ] && n="1 change" || n="$n changes"
	# The backquotes are the line's own, around the command it names.
	# shellcheck disable=SC2016
	printf 'scripts/abcd.sh: this tree is %s behind %s as last fetched (%s landed there that it lacks), and this abcd is built from it as it stands; run scripts/abcd.sh from an up-to-date worktree, such as one `scripts/abcd.sh ahoy worktree add <name>` makes\n' "$days" "$what" "$n" >&2 || true
}
behind_note || true

# build <output>: link the tree to <output>, or exit 2 having run nothing.
build() {
	if ! (cd "$root" && go build -trimpath -buildvcs=false -o "$1" ./cmd/abcd); then
		echo "scripts/abcd.sh: cmd/abcd did not build, so nothing ran" >&2
		exit 2
	fi
}

bin="$root/.abcd/.work.local/bin/abcd"
if ! mkdir -p -- "${bin%/*}" 2>/dev/null || [ ! -w "${bin%/*}" ]; then
	tmp="$(mktemp -d "${TMPDIR:-/tmp}/abcd.XXXXXX")"
	trap 'rm -rf -- "$tmp"' EXIT
	build "$tmp/abcd"
	"$tmp/abcd" "$@" && rc=0 || rc=$?
	exit "$rc"
fi

next="$bin.$$"
trap 'rm -f -- "$next"' EXIT
ln -f -- "$bin" "$next" 2>/dev/null || rm -f -- "$next"
build "$next"
if [ "$next" -ef "$bin" ]; then
	rm -f -- "$next"
else
	mv -f -- "$next" "$bin"
fi
trap - EXIT
export ABCD_CHECKOUT_BUILD="$bin"
exec "$bin" "$@"
