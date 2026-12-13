package guard

import (
	"strings"
	"testing"
)

// corpusLines spells @T@ as abcd's home folder written from `~` and @R@ as
// the root commit the stores are keyed on; labValueLines then fills @L@,
// @H@ and @S@.
func corpusLines(lines []string) []string {
	r := strings.NewReplacer("@T@", homeDir, "@R@", labTestSHA)
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = r.Replace(l)
	}
	return out
}

// TestEverydayLinesNamingTheHomeAreReadByWhatTheyWrite: lines of the kind
// sessions run every day, kept in the shape they were run in (paths written
// from `~`), name abcd's home folder, a worktree or a verifier's copy in it,
// or carry text that spells state and matrix: a sed expression, the script a
// python or node reads from a here-document, the body a cat writes, a loop
// over files in a scratch folder, a folder made by mktemp. Only what each
// line writes is judged, so none of them is refused as a write into the
// matrix records.
func TestEverydayLinesNamingTheHomeAreReadByWhatTheyWrite(t *testing.T) {
	_, regs := labWalkRegistries(t)
	lines := corpusLines([]string{
		`W=@T@/worktrees/@R@/connect-1211/internal/surface/cli; sed -i '' 's|// "<back>" for ESC. It keeps|// "<back>" for ESC, "<interrupt>" for Ctrl-C. It keeps|' $W/ahoy_connect_wizard_test.go; grep -n '"<interrupt>" for' $W/ahoy_connect_wizard_test.go`,
		`W=@T@/worktrees/@R@/drivescreen-1211; cd $W; sed -i '' 's/driveScreenNow\.Store(s)/driveScreenStanding.Store(s)/; ' internal/surface/cli/drain_drive_screen.go`,
		"cd @T@/worktrees/@R@/autoscope-1211/internal/core/implement; python3 - <<'EOF'\np='load_wait.go'\ns=open(p).read()\nold='''\t// open reports the race gate opening at once'''\nnew='''\t// open reports the race gate'''\nopen(p,'w').write(s.replace(old,new,1))\nEOF",
		"S=~/src/app/.abcd/.work.local/scratch/r30; sed -e 's/regression-r29.tsv/regression-r30.tsv/' -e 's#/r29/moves-r29.txt#/r30/moves-r30.txt#' $S/../r29/rerun.py > $S/rerun.py; cat >> $S/rerun.py <<'EOF'\nextra = [\n    \"echo > @T@/lab/x/state/matrix/r.json\",\n]\nEOF",
		`cd @T@/worktrees/@R@/guardnul-1209 && F=.abcd/work/decisions/dcn-1.md && sed -i '' 's/An assignment word is read only where the shell takes one: (before the command)/An assignment word is read where the shell takes one/' "$F"`,
		"cd @T@/worktrees/@R@/connect-1211 && cat > internal/term/hidden.go <<'EOF'\npackage term\n\nimport \"errors\"\n\n// ErrInterrupted is Ctrl-C during a hidden read (it returns *nothing*).\nvar ErrInterrupted = errors.New(\"interrupted\")\nEOF",
		"W=@T@/worktrees/@R@/autoscope-1211; cd $W && cat >> internal/surface/cli/autoscope_test.go <<'EOF'\n\n// TestGuardSettings: a replace ref [x] for the base's {settings} blob.\nfunc TestGuardSettings(t *testing.T) {}\nEOF",
		"W=@T@/worktrees/@R@/autoscope-1211; cd $W && sed -i '' 's/\\t\\t\\tres.Agent = len(cmp.Changes) == 0 || (res.Auto \\&\\& cmp.Stricter)/\\t\\t\\tres.Agent = len(res.Changes) == 0/' internal/surface/cli/guard_settings.go && go build ./internal/surface/cli/",
		"cd /private/tmp/s/ansic && D=@T@/dogfood/@R@/2037a1b/abcd; $D guard check --help 2>&1 | sed -n 1,25p; cat > cases.txt <<'EOF'\ngit push --force origin main\n$'\\g'it push --force origin main\nEOF",
		"C=~/src/app/.abcd/.work.local/scratch/cmp; S=$(grep -E '^#|rows differ' $C/cmp-raw.txt | paste - - | sed 's/######## /  /; s/\\t/: /'); python3 - \"$C/compare.txt\" \"$S\" <<'EOF'\nimport sys\np,s=sys.argv[1],sys.argv[2]\nt=open(p).read()\nopen(p,'w').write(t.replace('Per screen:\\n\\n','Per screen:\\n'+s,1))\nEOF",
		`D="~/Desktop/Design labs/Live drive"; for m in start lanes run; do bash "$D/mock-v2.sh" $m | sed 's/\x1b\[[0-9;]*m//g; s/[[:space:]]*$//' > /private/tmp/s/plain-$m.txt; done`,
		`cd ~/src/app/.abcd/.work.local/scratch/r20 && sed -i '' -e 's#,"wip2":V+"bin-r20wip2/abcd"##' t-r20b.py && for f in t-r20b t60; do python3 -I $f.py > timing-$f.txt 2>&1; done`,
		"cd ~/src/app/.abcd/.work.local/scratch && for f in r19/t-adv3.py r18/t60.py; do sed -E 's#^bins=.*#bins={\"base\":V+\"bin-base/abcd\"}#' $f > r20/$(basename $f); done && cat > r20/t-r20.py <<'EOF'\nimport subprocess, sys\nV=\"@T@/verify/@R@/\"\nEOF",
		`D=~/src/app/.abcd/.work.local/scratch/r19; S=/private/tmp/s; for f in rv17/adv3.py rv18/adv4.py; do n=$(basename $f .py); sed 's|bins={"base":V+"bin-base/abcd","head":sys.argv\[1\]}|bins={"r19":sys.argv[1]}|' $S/$f > $D/t-$n.py; done`,
		`f=~/src/app/.abcd/.work.local/scratch/reviews/r-ruthless.md; sed -i '' '51{/^$/d;}' "$f"; grep -n -A1 '^### Verdict' "$f"`,
		"S=/private/tmp/s; cat > $S/rv16/sh.py <<'EOF'\nimport subprocess, sys, time\nV=\"@T@/verify/@R@/\"\nbins={\"base\":V+\"bin-base/abcd\",\"head\":sys.argv[1]}\nEOF",
		"S=/private/tmp/s; cat > $S/rv16/g.txt <<'EOF'\necho hi > \"$dir/$name.txt\"\necho hi > \"$a/$b/$c.txt\"\ncp x @T@/lab/@R@/lab-1/state/matrix/r.json\nEOF",
		`S=/private/tmp/s; mkdir -p $S/rv16 && cp @T@/worktrees/@R@/routeflag-1210/.abcd/.work.local/bin/abcd $S/rv16/abcd; sed -e 's#V+b+"/abcd"#(b if b.startswith("/") else V+b+"/abcd")#' $S/rv15/nest.py > $S/rv16/nest.py`,
		"WT=@T@/worktrees/@R@/routeflag-1210; cd $WT/internal/core/guard; cat >> labmatrix_store_test.go <<'EOF'\n// a do whose command is named done, a climb after `~-`, a cd to @S@/matrix\nEOF",
		"S=~/src/app/.abcd/.work.local/scratch; T=$S/regression-r11.tsv; { printf 'set\\texpected\\n'; cat $S/r11/d0.tsv $S/r11/d1.tsv | sort -n -k1,1 | cut -f2-; } > $T; wc -l $T",
		`D=/private/tmp/s/r7; sed -i '' 's|/config\\\.json/|/con[^ ]*fig\\.json/|' $D/table.awk; awk -f $D/table.awk $D/head1.tsv > ~/src/app/out.tsv`,
		`D=@T@/worktrees/@R@/dash-1204-8/internal/surface/dashboard; sed -i '' -e '574,775s/exchangeBoard(t, /boardAnswer(t, /' $D/routes_board_test.go`,
		"cd /private/tmp/s && python3 -I - hl_draft.go <<'PY'\nimport sys\np=sys.argv[1]; s=open(p).read()\na='''\n// PreflightFinalPrefix begins [the] final of a refusal: *spent*.\n'''\nopen(p,'w').write(s.replace(a,'',1))\nPY",
		"D=~/src/app/.abcd/.work.local/scratch/drivetui; cat > $D/mb/reports/9a.md <<'EOF'\n# 9a report\nFail-first copies (@T@/verify/488a.../): mb-9a-control exit 1\nEOF",
		"S=~/src/app/.abcd/.work.local/scratch/fog; cat > $S/glide-real.cjs <<'EOF'\nconst fs = require(\"fs\"), path = require(\"path\");\nconst { chromium } = require(\"@T@/fog-tools/node_modules/playwright\");\nEOF",
		`cd @T@/worktrees/@R@/routeflag-1210 && tmp=$(mktemp -d) && cd "$tmp" && tar xzf ~/Downloads/release.tgz`,
		`cd @T@/worktrees/@R@/routeflag-1210 && cd "$(mktemp -d)" && git clone https://github.com/example/repo.git .`,
	})
	for _, reg := range regs {
		wantNotLabBlock(t, reg, lines)
	}
}

// TestAWriteThatReachesTheRecordsIsStillRefusedWhateverTheLineCarries: the
// same shapes, where what is written does reach the matrix records, are
// refused: the file a cat or a sed names, a cp that fills the lab's state
// folder or places matrix in it,
// the names a loop reads from a here-document, a mktemp name
// given another value before the write.
func TestAWriteThatReachesTheRecordsIsStillRefusedWhateverTheLineCarries(t *testing.T) {
	_, regs := labWalkRegistries(t)
	lines := corpusLines([]string{
		"cat > @L@/state/matrix/r.json <<'EOF'\n{}\nEOF",
		`sed -i '' 's/a/b/' @L@/state/matrix/r.json`,
		`L=@L@; sed -i '' 's/a/b/' $L/state/matrix/r.json`,
		`L=@L@; echo x > $L/state/matrix/r.json`,
		`L="@L@"; echo x > "$L/state/matrix/r.json"`,
		`cp -R /tmp/x/ @L@/state`,
		`cp -R /tmp/matrix @L@/state/`,
		`L=@L@; cp -R /tmp/x $L/state`,
		"while read f; do echo x > \"$f\"; done <<'EOF'\n@L@/state/matrix/r.json\nEOF",
		`tmp=$(mktemp -d); tmp=@L@/state; cd "$tmp" && cp /tmp/r.json matrix/r.json`,
		`TMPDIR=@L@/state; tmp=$(mktemp -d); cp /tmp/r.json "$tmp"/../matrix/r.json`,
		// The record named in the body of a here-document whose output
		// the line reads: a substitution (quoted or not), a process
		// substitution, a pipe after a group, a function, a loop or a
		// backslash-newline.
		"cp /tmp/x \"$(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)\"",
		"echo '{}' > \"$(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)\"",
		"echo '{}' | tee \"$(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)\"",
		"f=\"$(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)\"; cp /tmp/x \"$f\"",
		"f=\"$(cat <<EOF\n@L@/state/matrix/r/run.json\nEOF\n)\"; cp /tmp/x \"$f\"",
		"f=\"$(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)\"\ncp /tmp/x \"$f\"",
		"f=\"`cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n`\"; cp /tmp/x \"$f\"",
		"while read f; do cp /tmp/x \"$f\"; done < <(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)",
		"mapfile -t fs < <(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n); cp /tmp/x \"${fs[0]}\"",
		"{ cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"( cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n) | xargs -I{} cp /tmp/x {}",
		"f() { cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n}; f | xargs -I{} cp /tmp/x {}",
		"for i in 1; do cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ndone | xargs -I{} cp /tmp/x {}",
		"cat <<'EOF' \\\n| xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		// Editors that write their files in place, as sed -i does.
		`gsed -i 's/a/b/' @L@/state/matrix/r/run.json`,
		`perl -i -pe 's/a/b/' @L@/state/matrix/r/run.json`,
		`perl -pi -e 's/a/b/' @L@/state/matrix/r/run.json`,
		`perl -i.bak -pe 's/a/b/' @L@/state/matrix/r/run.json`,
		`perl -pi.bak -e 's/a/b/' @L@/state/matrix/r/run.json`,
		`perl -pie 's/a/b/' @L@/state/matrix/r/run.json`,
		`cd @L@/state && perl -pi -e 's/a/b/' matrix/r/run.json`,
		`gawk -i inplace '{print}' @L@/state/matrix/r/run.json`,
		`awk -i inplace '{print}' @L@/state/matrix/r/run.json`,
		`gawk --include=inplace -f fix.awk @L@/state/matrix/r/run.json`,
		`ruby -i -pe 'sub(/a/, "b")' @L@/state/matrix/r/run.json`,
		`ruby -pi.bak -e 'sub(/a/, "b")' @L@/state/matrix/r/run.json`,
		// Lines whose here-document output a later word, a pipe, a
		// function or a descriptor can carry: any of them on the line keeps
		// every body as written.
		"for((i=0;i<1;i++)); do cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ndone | xargs -I{} cp /tmp/x {}",
		"while((i<1)); do cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ni=1; done | xargs -I{} cp /tmp/x {}",
		"{cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"f() cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ncp /tmp/x \"$(f)\"",
		"f() cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nf | xargs -I{} cp /tmp/x {}",
		"function f { cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n}; f | xargs -I{} cp /tmp/x {}",
		"for i in 1; do if :; then :; fi; cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ndone | xargs -I{} cp /tmp/x {}",
		"if :; then if :; then :; fi; cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nfi | xargs -I{} cp /tmp/x {}",
		"for f in a b; do if [ -n \"$f\" ]; then echo \"$f\"; fi; cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ndone | xargs -I{} cp /tmp/x {}",
		"for i in 1; do for j in 1; do :; done; cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ndone | xargs -I{} cp /tmp/x {}",
		"{ echo } >/dev/null; cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"( case a in a) ;; esac; cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n) | xargs -I{} cp /tmp/x {}",
		"exec 3> >(xargs -I{} cp /tmp/x {}); cat <<'EOF' >&3\n@L@/state/matrix/r/run.json\nEOF",
		"cat <<'EOF' |& xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"coproc cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nxargs -I{} cp /tmp/x {} <&\"${COPROC[0]}\"",
		// A number glued to perl's or ruby's -0, -l or -C, a versioned
		// interpreter, an abbreviated gawk option, sponge, yq -i, and an
		// editor xargs runs over the records.
		"perl -0pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -00pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -0777pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -0x1ffpi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -s -0pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -CSDpi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -Mutf8 -CSD -0pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"perl -l0pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"ruby -0pi -e 'sub(/a/, \"b\")' @L@/state/matrix/r/run.json",
		"cd @L@/state/matrix/r && perl -0pi -e 's/a/b/' run.json",
		"perl5.30 -pi -e 's/a/b/' @L@/state/matrix/r/run.json",
		"ruby3.2 -pi -e 'sub(/a/, \"b\")' @L@/state/matrix/r/run.json",
		"gawk --inc=inplace '{print}' @L@/state/matrix/r/run.json",
		"gawk --include inplace '{print}' @L@/state/matrix/r/run.json",
		"jq . /tmp/r.json | sponge @L@/state/matrix/r/run.json",
		"yq -i '.a = 1' @L@/state/matrix/r/run.json",
		"yq --inplace '.a = 1' @L@/state/matrix/r/run.json",
		"yq -P -i '.a = 1' @L@/state/matrix/r/run.json",
		"find @L@/state/matrix -name '*.json' | xargs perl -pi -e 's/a/b/'",
		"find @L@/state/matrix -name '*.json' | xargs sed -i '' 's/a/b/'",
		"find @L@/state/matrix -name '*.json' | xargs gsed -i 's/a/b/'",
		// A reader whose output reaches a pipe as well as a file, or a
		// descriptor or device that is no file.
		"cat <<'EOF' > /tmp/f | xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"{ cat <<'EOF' > /dev/stdout\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat <<'EOF' >&1\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat <<'EOF' > /tmp/f > /dev/fd/1\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat <<'EOF' 1>/tmp/f \"x;\" | xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF\n}",
		// A reader whose output its redirections can still send to a pipe:
		// a descriptor joined to it, a quoted or commented `>`, tee's own
		// operand, a glob qualifier, zsh's =(…), and a substitution.
		"cat <<'EOF' > /tmp/list 2>&1 | xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"cat > /tmp/list <<'EOF' 2>&1 | xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"cat <<'EOF' 1> /tmp/list 2>&1 | xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"cat <<'EOF' > /tmp/list 2>&1 |& xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"cat <<'EOF' > /tmp/list 2>&1 | while read f; do cp /tmp/x \"$f\"; done\n@L@/state/matrix/r/run.json\nEOF",
		"{ cat <<'EOF' > /tmp/a 2>&1 >&3\n@L@/state/matrix/r/run.json\nEOF\n} 3>&1 | xargs -I{} cp /tmp/x {}",
		"{ cat <<'EOF' # > log\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"(cat - \"a >zz b\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n) | xargs -I{} cp /tmp/x {}",
		"{ tee /dev/stderr <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"cat <<'EOF' > /tmp/a(N) | xargs -I{} cp /tmp/x {}\n@L@/state/matrix/r/run.json\nEOF",
		"xargs -I{} cp /tmp/x {} < =(cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n)",
		"(cat <<'EOF' 21>/tmp/zz\n@L@/state/matrix/r/run.json\nEOF\n) | xargs -I{} cp /tmp/x {}",
		"VAR=$(node -e 'process.stdin.on(\"data\", d => process.stdout.write(d))' <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n); cp /tmp/x \"$VAR\"",
		"VAR=$(jq -r 'select(.a > .b) | .path' <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n); cp /tmp/x \"$VAR\"",
		"for f in $(ruby -e 'h = {1 => 2}; puts STDIN.read' <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n); do cp /tmp/x \"$f\"; done",
		"{ grep -v 'a > b c' <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"VAR=`node -e 'process.stdin.on(\"data\", d => process.stdout.write(d))' <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n`; cp /tmp/x \"$VAR\"",
		"f() { node -e 'process.stdin.on(\"data\", d => process.stdout.write(d))' <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n}; cp /tmp/x \"$(f)\"",
		"gawk --i=inplace '{print}' @L@/state/matrix/r/run.json",
		"yq -y --in-place '.a = 1' @L@/state/matrix/r/run.json",
		// A reader other than cat, a reader that prints to standard error,
		// a cat the line itself redefines, and a quoted target that
		// holds a substitution, a backtick, a `>` or a value alone.
		"{ time tee /dev/stderr <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"{ ! tee /dev/stderr <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"for i in 1; do tee /dev/stderr <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\ndone 2>&1 | xargs -I{} cp /tmp/x {}",
		"if true; then tee /dev/fd/2 <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\nfi 2>&1 | xargs -I{} cp /tmp/x {}",
		"{ sort -o /dev/stderr <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"{ uniq - /dev/stderr <<'EOF' > /tmp/log\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"{ jq -R stderr <<'EOF' > /tmp/o\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"{ python3 /tmp/echo2.py <<'EOF' > /tmp/o\n@L@/state/matrix/r/run.json\nEOF\n} 2>&1 | xargs -I{} cp /tmp/x {}",
		"cat() { xargs -I{} cp /tmp/x {}; }; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"function cat { xargs -I{} cp /tmp/x {}; }; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"{ cat > \"$(echo /dev/stdout)\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat > \"`echo /dev/stdout`\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat > \"a>/dev/stdout\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat > \"$X\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		// A cat the line itself redefines, under any spelling of the
		// definition, and a target a shell expands at its first byte or
		// reads a modifier in.
		"cat () { xargs -I{} cp /tmp/x {}; }; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"cat ( ) { xargs -I{} cp /tmp/x {}; }; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"function cat() { xargs -I{} cp /tmp/x {}; }; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"cat() { xargs -I{} cp /tmp/x {}; }\ncat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"cat <<'EOF' > /tmp/f; cat() { xargs -I{} cp /tmp/x {}; }\n@L@/state/matrix/r/run.json\nEOF",
		"if true; then function cat { xargs -I{} cp /tmp/x {}; }; fi; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"function \\\ncat { xargs -I{} cp /tmp/x {}; }; cat <<'EOF' > /tmp/f\n@L@/state/matrix/r/run.json\nEOF",
		"{ cat > ~/../../dev/stdout <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat > =cat <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
		"{ cat > $X:s/a/t <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\n} | xargs -I{} cp /tmp/x {}",
	})
	for _, reg := range regs {
		wantLabBlock(t, reg, lines)
	}
}

// TestACommandsOutputOrAnEditorOutsideTheRecordsIsAllowed: a commit message
// read from a here-document in a substitution, an in-place editor on a file
// outside the records, and a git command that only reads, with --oneline
// and words like it, are not refused as writes into the matrix records.
func TestACommandsOutputOrAnEditorOutsideTheRecordsIsAllowed(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		wantNotLabBlock(t, reg, corpusLines([]string{
			"git commit -m \"$(cat <<'EOF'\nfix: keep the state/matrix records\n\nRefs: iss-1\nEOF\n)\"",
			`perl -pi -e 's/a/b/' src/x.go`,
			`perl -i.bak -pe 's/a/b/' notes.md`,
			`gsed -i 's/a/b/' notes.md`,
			`gawk -i inplace '{print}' notes.md`,
			`ruby -i -pe 'sub(/a/, "b")' notes.md`,
			`git log --oneline -5 > /tmp/s/log.txt`,
			`git -C @L@/snapshot log --oneline -5`,
			`git -C @T@/worktrees/@R@/wt log --oneline -5; ls @L@`,
			`git -C @L@/snapshot log --online -5`,
			`git -C @L@/snapshot show --stat --oneline HEAD`,
			`git -C @L@/snapshot log --ours -5`,
			"git commit -F - <<'EOF'\nfix: keep the state/matrix records\nEOF",
			"cat <<EOF > config.yml\nstore: state/matrix\nEOF",
			"cat <<'EOF' | tee /tmp/notes.md\n@L@/state/matrix/r/run.json\nEOF",
			"gh pr create --title t --body \"$(cat <<'EOF'\nKeeps @L@/state/matrix/r/run.json as written.\nEOF\n)\"",
			"if true; then cat <<'EOF' > /tmp/notes.md\n@L@/state/matrix/r/run.json\nEOF\nfi",
			"for i in 1; do cat <<'EOF' > /tmp/notes.md\n@L@/state/matrix/r/run.json\nEOF\ndone",
			"{ cat <<'EOF' > /tmp/notes.md\n@L@/state/matrix/r/run.json\nEOF\n}",
			"perl -0ne 'print' @L@/state/matrix/r/run.json",
			"perl -0pi -e 's/a/b/' /tmp/x.json",
			"perl5.30 -pi -e 's/a/b/' src/x.go",
			"yq -i '.a = 1' config.yml",
			"jq . a.json | sponge a.json",
			"yq '.a' @L@/state/matrix/r/run.json",
			"find @L@/state/matrix -name '*.json' | xargs perl -ne 'print if /x/'",
			"find @L@/state/matrix -name '*.json' -print0 | xargs -0 perl -ne 'print'",
			"find @L@/state/matrix -name '*.json' | xargs perl -lane 'print $F[0]'",
			"find @L@/state/matrix -name '*.json' | xargs ruby -ne 'print'",
			"find @L@/state/matrix -name '*.json' | xargs yq '.a'",
			"find @L@/state/matrix -name '*.json' | xargs -I{} perl -ne 'print' {}",
			"cd @L@/state/matrix && ls | xargs perl -ne 'print'",
			"Q=.a; yq \"$Q\" @L@/state/matrix/r/run.json",
			"tmp=$(mktemp -d); cat > \"$tmp/notes.md\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nwc -l \"$tmp/notes.md\" | tee \"$LOG\"",
			"cat > \"$OUT\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF",
			"cat > \"$SCRATCH/brief.md\" <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ngit log --oneline | head -5 > \"$LOG\"",
			"cat > ${TMPDIR}/notes.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF",
			"cat > ${TMPDIR}/notes.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"time cat > /tmp/s/notes.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"S=/tmp/s; cat > $S/s3.txt <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nsort $S/s3.txt | tee \"$OUT\"",
			"D=/tmp/s; cat > $D/f2.txt <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ngrep -c run $D/f2.txt | tee \"$OUT\"",
			"cat <<'EOF' > /tmp/s/t.py\nL = \"@L@/state/matrix/r/run.json\"\nEOF\npython3 /tmp/s/t.py | tee \"$LOG\"",
			"cat > notes.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | wc -l > \"$OUT\"",
			// A note to a home path or a name holding plain bytes, and a
			// line naming a function without redefining cat.
			"cat > ~/notes/x.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/notes-2026:12.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/a+b.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/x@y.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/n_1,2.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/n=1.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/50%.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat <<'EOF' > ~/x.md\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ngrep -n function foo.go | tee \"$LOG\"",
			"cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ngrep -rn function src | head > \"$OUT\"",
			"cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ngit diff --function-context | tee \"$LOG\"",
			"cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls src/function/ | tee \"$LOG\"",
			"cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\ngo doc function | tee \"$LOG\"",
			"names=(); cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"log() { echo \"$1\"; }; cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nls | tee \"$LOG\"",
			"cat > /tmp/s/n.md <<'EOF'\n@L@/state/matrix/r/run.json\nEOF\nnames=()\nls | tee \"$LOG\"",
		}))
		wantLabBlock(t, reg, corpusLines([]string{
			`git -C @L@/snapshot log --output=@L@/state/matrix/r/log.txt`,
			`git -C @L@/snapshot log --outp=@L@/state/matrix/r/log.txt`,
			`git -C @L@/snapshot diff --output @L@/state/matrix/r/d.txt`,
			`git -C @L@/snapshot archive -o @L@/state/matrix/r/a.tar HEAD`,
		}))
	}
}

// TestOrdinaryLabWorkIsAllowedAndTheMatrixRecordsAreNot: the rule keeps the
// matrix run records under a lab's state/matrix/, not the whole lab. A cd
// into state/src and a relative write there, a loop writing to the
// temporary folder from it, the lab's report.md and findings.md, a script
// under scripts/, are ordinary lab work and allowed; a write reaching
// state/matrix/, from the same places, is refused.
func TestOrdinaryLabWorkIsAllowedAndTheMatrixRecordsAreNot(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, reg := range regs {
		wantNotLabBlock(t, reg, corpusLines([]string{
			`cd @L@/state/src && echo hi > notes.md`,
			`cd @L@/state/src; for m in a b; do echo x > /private/tmp/s/plain-$m.txt; done`,
			`cd @L@/state; for m in a b; do echo x > plain-$m.txt; done`,
			`L=@L@; echo x > $L/report.md`,
			"L=@L@; cat >> \"$L/findings.md\" <<'EOF'\n## Round 2\nEOF",
			`echo x > @L@/report.md`,
			`L=@L@; sed -i '' 's/a/b/' $L/findings.md`,
		}))
		wantLabBlock(t, reg, corpusLines([]string{
			`cd @L@/state/src && echo hi > ../matrix/r.json`,
			`cd @L@/state; for m in matrix; do echo x > $m/plain.txt; done`,
			`for m in a b; do echo x > @L@/state/matrix/$m.json; done`,
			`L=@L@; echo x > $L/state/matrix/r.json`,
		}))
	}
}

// TestPatternBytesNoShellReadsArePlain: a pattern byte inside single quotes,
// inside double quotes outside a substitution, or in a here-document a
// listed reader takes as data, is text and comes back plain (that body
// blanked whole); one the shell reads (unquoted, in `$( … )`, a subscript
// zsh reads after a value) is kept, and a body never globs, so only its
// expansions are kept, and so is quoted text that spells a store folder as a
// pattern a later expansion could match. The text keeps its length.
func TestPatternBytesNoShellReadsArePlain(t *testing.T) {
	// abcd's home folder from `~`, its last byte a `?`.
	homeGlob := homeDir[:len(homeDir)-1] + "?"
	for _, c := range []struct{ in, want string }{
		{`sed 's/a*b/c/' f`, `sed 's/a_b/c/' f`},
		{`echo "a[1]" > x`, `echo "a_1_" > x`},
		{`echo "$(ls *)" > x`, `echo "$(ls *)" > x`},
		{`echo x > "$D/state/$m[1]/r.json"`, `echo x > "$D/state/$m[1]/r.json"`},
		{`echo x > "${m}[1]/r.json"`, `echo x > "${m}[1]/r.json"`},
		{`ls * > x`, `ls * > x`},
		{"cat > f <<'EOF'\na*b\nEOF", "cat > f <<'EOF'\n   \n   "},
		{"cat > f <<EOF\n$a*b\nEOF", "cat > f <<EOF\n$a_b\nEOF"},
		{"cat > f <<EOF\n$(ls *)\nEOF", "cat > f <<EOF\n$(ls *)\nEOF"},
		{"sh -c 'cp x " + homeGlob + "/lab'", "sh -c 'cp x " + homeGlob + "/lab'"},
	} {
		got := literalPatternsPlain(c.in)
		if got != c.want || len(got) != len(c.in) {
			t.Errorf("literalPatternsPlain(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

// TestAHereDocumentOfTextIsInputNotWords: the placed values read a
// here-document whose body cannot expand as input from nowhere, so a body
// line does not end the assignment before it; one that can expand is left
// for the walk to read.
func TestAHereDocumentOfTextIsInputNotWords(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"L=/a; cat > $L/f <<'EOF'\nx y\nEOF\necho > $L/g", "L=/a; cat > $L/f </dev/null\necho > $L/g"},
		{"L=/a; cat > $L/f <<EOF\nplain\nEOF", "L=/a; cat > $L/f </dev/null\n"},
		{"cat <<EOF\n$x\nEOF", "cat <<EOF\n$x\nEOF"},
		{"cat <<<'x'", "cat <<<'x'"},
	} {
		if got := heredocsAsInput(c.in); got != c.want {
			t.Errorf("heredocsAsInput(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}
