---
schema_version: 1
id: "iss-2612231233302222"
slug: "abcd-experiment-sets-a-paid-try-aside"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/hiddenrun.go"
remedy: "Build this together with iss-2612231240421984, the record on the check's one run on the frozen commit, because leaving links out alone would turn unscored tries into failed ones. Only a copy the repository's own check scores changes; a hidden-test copy keeps today's rule, unexamined with its reason, or lab matrix would count unscored tries as failed. Leave out of the export and digest what the frozen commit's ignore rules name and it does not hold, read from that commit, never from the copy. Leave out, and name on the trial, any other uncommitted link the export cannot carry. Carry a relative link only if every step resolves inside the tree. A committed link still not carried leaves the try unexamined; that one run finds it first. makeBundle and bundleStands share exportInto, so a try with anything left out is not packed and keeps its folder. Correct the report's advice to keep transcripts. TestAnExportCarriesOnlyALinkLeadingDownItsTree changes with this. Test, failing first: in internal/core/matrix, a copy with an ignored node_modules/.bin link and a committed docs/README.md link to ../README.md is scored; a scored copy with a builder-written ignored file keeps its folder. Also test that a hidden-test copy with an ignored link stays unexamined."
resolution: "A copy the repository's own check scores is exported without what the frozen commit's ignore rules name and the commit does not hold, read from that commit and never from the copy; a relative link whose every step stays inside the tree is carried, any other link the commit does not hold is left out and named on the trial, and one where the commit holds a path leaves the try unexamined. Its review reads the same files. Its pack holds the whole clone but .git, ignored files among it, so only a link a pack cannot carry keeps a folder. A copy hidden tests score is unchanged: exported whole or left unexamined with its reason, so lab matrix counts no unscored try as failed; scoring such a try where its builder installed packages is not built. The report's advice to keep transcripts is corrected."
impact: fix
resolved_by:
  commit: "fdde18fad7"
---

abcd experiment sets a paid try aside unscored once the builder has installed a JavaScript or Python project's packages. The export that the check runs in leaves out only .git and gives up at any link that is absolute or holds .. (inertLink in hiddenrun.go). npm's node_modules/.bin links and a virtual environment's bin/python are such links, so the try is marked unexamined and its check never runs. One committed link, such as docs/README.md to ../README.md, does this to every try. A try with nothing installed is scored without packages, so a check that does not install them fails code that may be right. Nothing warns before the yes. Refusing links that leave the tree is deliberate and tested; no record considers installed or ignored files. Real link layouts were looked at; no Go test was run, and how often builders install was not observed. abcd experiment is in no release yet. The link rule is older than the reviewed commits, which opened it to a repository's own check. It also binds abcd lab matrix runs with hidden tests, released since v0.18.0. This record does not change how a copy scored by hidden tests is treated.
