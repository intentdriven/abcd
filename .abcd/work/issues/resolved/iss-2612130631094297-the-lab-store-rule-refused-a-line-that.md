---
schema_version: 1
id: "iss-2612130631094297"
slug: "the-lab-store-rule-refused-a-line-that"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "Read the activate scripts uv and virtualenv write against their pinned templates, and judge a sourced file that is one of them, as the tool filled it, as one that cannot change the shell's directory and sets PATH, with a test that each stock file is allowed and an edited copy is not."
resolution: "The guard reads a sourced file that is one of the bash activate templates of virtualenv 20.38.0 to 21.17.5 or uv 0.4.0 to 0.13.15, filled as each tool fills it, as one that cannot change the shell's directory and sets PATH, and reads uv's cygpath test in such a file as the command builtin it runs, so a line after any of them is allowed; any other text is judged as before. A source inside a string a shell runs (bash -c or zsh -c) is judged by what runs before it as one on the line is: a shell that is its command's whole program, with only plain options and no startup file named on it or earlier on the line, is not counted as a command that writes the sourced file, so such a line is allowed as it was at v0.18.3, while the shell's own redirections still count; a shell a wrapper such as xargs runs, or one handed a startup file, is counted as before."
impact: fix
---

The lab store rule refused a line that sourced a uv or virtualenv activate script and then wrote any relative file, in any checkout: source .venv/bin/activate && pip freeze > requirements.txt was refused as lab-matrix-store-write where the standard library's activate script was allowed. That rule first shipped after v0.18.3.
