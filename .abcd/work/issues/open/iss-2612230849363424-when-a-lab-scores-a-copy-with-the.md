---
schema_version: 1
id: "iss-2612230849363424"
slug: "when-a-lab-scores-a-copy-with-the"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/declaredcheck.go"
remedy: "Name the third kind of unflagged change in the consent line, in the brief's lab chapter and in commands/lab.md: a settings file of a program that is not on abcd's list. The text is needed whatever the list holds, because any list ends somewhere. Adding programs to the list is worth doing too, but it changes what the decision lists and needs a new decision that refines it. Test: for a check whose program is not on the list, the consent line says that an edit to that program's own settings file is not flagged; for one on the list, it names no such limit."
---

When a lab scores a copy with the repository's own check, abcd tells the person that a copy which edited a file the check rests on is flagged, and for some checks it is not. If the check is pytest and a copy edits the pytest.ini that the frozen commit already holds, the copy is scored as an ordinary pass and nothing names the edit, although that file can decide the result. restsOn knows the default files of a short list of programs, and pytest, tox, rake, mvn and gradle are not on it. The short list is a recorded decision (dcn-2612161424522261). What is wrong is the text around it. The consent line in declaredcheck.go states no limit at all. The brief's lab chapter and commands/lab.md say that a file the program reads by default is flagged and that only two kinds of change are not, and this is neither of the two. A reader who follows the page takes such a pass as one whose check was not touched. It was found by reading; no lab here has met it.
