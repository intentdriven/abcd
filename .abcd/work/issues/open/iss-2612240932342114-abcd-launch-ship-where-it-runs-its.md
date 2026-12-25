---
schema_version: 1
id: "iss-2612240932342114"
slug: "abcd-launch-ship-where-it-runs-its"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/gates.go"
remedy: "Change words only. Where an untracked file is among the changes, add to the refusal: a file that only `core.excludesFile` in your global git settings covers still counts; put its pattern into `.gitignore`, the repository's `info/exclude` or `~/.config/git/ignore` (`$XDG_CONFIG_HOME/git/ignore` where that is set). Say the same in `commands/launch.md`. Do not let the gate read that setting. Test, failing first: with such a list covering an untracked file the refusal holds the sentence; once `info/exclude` names the file, the gate passes."
---

`abcd launch ship`, where it runs its pre-flight gates, can refuse a tree that `git status` shows as clean, and the preview names the same finding. abcd's reading git calls leave out the person's global git settings, so that one computer's settings do not change the answer. A `.DS_Store` or an editor's folder that only the list named by `core.excludesFile` covers therefore counts as an uncommitted change. The refusal names the file and says to commit it, discard it or pass `--allow-dirty`, which waives the gate for every other change too. It does not say why the file counts, nor that the repository's `info/exclude` and git's default list are read (`~/.config/git/ignore`, or `$XDG_CONFIG_HOME/git/ignore` where that variable is set). `commands/sweep.md` states this limit for the sweep; `commands/launch.md` does not. Read in the code; not tried.
