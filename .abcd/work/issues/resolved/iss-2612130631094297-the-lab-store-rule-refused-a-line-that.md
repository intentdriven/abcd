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
resolution: "The guard reads a sourced file that is one of the bash activate templates of virtualenv 20.38.0 to 21.17.5, or uv 0.5.17's, filled as each tool fills it, as one that cannot change the shell's directory and sets PATH, so a line after it keeps its v0.18.3 verdict; any other text is judged by the allow-list as before. A script any other uv release writes is still refused by the script-reading rule, as at v0.18.3."
impact: fix
---

The lab store rule refused a line that sourced a uv or virtualenv activate script and then wrote any relative file, in any checkout: source .venv/bin/activate && pip freeze > requirements.txt was refused as lab-matrix-store-write where the standard library's activate script was allowed. That rule first shipped after v0.18.3.
