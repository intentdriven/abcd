---
schema_version: 1
id: "iss-2612230020204702"
slug: "a-model-experiment-that-failed-while-it"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/resume.go"
remedy: "Before a resume hands out or buys anything, and before the screen asks for the yes, look for a task whose declaration names hidden tests and whose record is missing (remakeCut and PlanResume in matrix/resume.go). Every record is written before the first copy is handed out, so a missing one proves that nothing has been bought yet. Remove what is left of its folder and place the tests under the lock, or refuse, name the task and tell the person to start again. As a backstop, have launch.go refuse such a copy in an experiment. Test that a resume of a run in that state launches nothing without its checks."
---

A model experiment that failed while it was starting can be resumed, and then buys copies that abcd never scores. A start writes its plan first and places each task's hidden tests afterwards. If it is ended in between, or placing the tests fails, for example on a full disk, the run looks startable, but the task has no record of its hidden tests. abcd reads the missing record as a task without hidden tests. A resume then pays for every copy of that task, marks each as handed back to the host, and no later resume can score it. abcd experiment resume, which made this possible, came in with 91700af05b.
