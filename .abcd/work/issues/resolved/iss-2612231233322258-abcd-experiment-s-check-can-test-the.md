---
schema_version: 1
id: "iss-2612231233322258"
slug: "abcd-experiment-s-check-can-test-the"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/declaredcheck.go"
remedy: "Take out of the scoring run's PATH, for the check and hidden tests alike, every entry inside the checkout and every bin folder whose parent holds a pyvenv.cfg. Look up on that PATH the check's program and, at planning, before money is spent, each task's test_command: else a program found only in .venv ends the run after the first paid try. Refuse a bare name found only on the full PATH, as it would test the project it is installed for, not the try, and name uv run pytest or a committed script that builds its own environment. Refuse an absolute path into a virtual environment too. Give the builder's shell the same PATH. Build this with iss-2612231240421984's one run on the frozen commit, or a make test project fails every try after the money is spent; that run alone does not find this fault. Say in commands/experiment.md that an editable install reached another way, such as in the system's Python, still tests the checkout. Test, failing first, in internal/core/matrix: a check or test_command found only in the checkout's .venv/bin is refused at planning, the check with ErrCheckSetting, and testEnv keeps no virtual environment's bin folder on PATH."
resolution: "The check, hidden tests and the builder's shell run on a search path without the checkout's folders or any virtual environment's bin. The check's program and each task's test_command are looked up on that path when the run is planned, before any money, and one found only in such a folder, or named by a whole path into it, is refused. Hidden-test copies are otherwise unchanged. commands/experiment.md says an editable install reached another way still tests the checkout."
impact: fix
resolved_by:
  commit: "fc6a33ad39"
---

abcd experiment's check can test the person's own checkout instead of the try, so they pick a model on wrong pass rates. A bare program name is looked up on the person's PATH, and the scoring run gets that PATH unchanged (declaredcheck.go, hiddenrun.go). With the project installed in editable mode in an active .venv, a try that fixes the code and adds a test can fail, one that breaks it can pass, and nothing warns. Reproduced with pytest in throwaway folders, without abcd: in a src layout, pytest and python -m pytest both import the checkout; so does bare pytest in a flat layout whose tests/ is not a package. The try is tested with pythonpath=src in the src layout, with python -m pytest or tests/__init__.py in the flat one, and with uv run pytest. Read only: a make target calling pytest, or such an environment kept outside the checkout, does the same, and the builder's own shell carries the same PATH. The refusal of a program not found leads the person to activate the .venv. No Go test was run. For experiment.check it is in no release yet. testEnv and runTestCommand also serve hidden tests, so an abcd lab matrix test_command such as pytest has had it since v0.18.0.
