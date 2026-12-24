---
schema_version: 1
id: "iss-2612230335199285"
slug: "when-abcd-cannot-read-who-the-technical"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "When the mode cannot be read, refuse a step that has no class and write nothing. The refusal says why the mode could not be read, and names --act <class> for an act that is the person's and abcd decide for any other question. It offers another try only after a timeout; where the loader refuses a settings file it names the file to mend, because every later run is refused too. The words of ErrActRequired do not fit, since they say that the facilitator is on auto. A repository with no default branch yet still reads as human, as it does today; a personal settings file that is refused counts as not read. Correct commands/mode.md and the help of mode queue, which call --act optional outside auto. A line on stderr alone would leave the step queued without a class, which is the fault. Cover a timeout too, for which the prompt hook prints nothing. Test that a repository with no default branch still takes a step with no class. Add three tests that run the verb without a stand-in, each with a step that has no class and must be refused: facilitator.mode auto committed to a fixture's default branch, a settings file the loader refuses, and a git that does not answer in time."
---

When abcd cannot read who the technical facilitator is, abcd mode queue drops its demand for an act class and says nothing. queueFacilitatorAuto answers no on any error from git or from the settings, such as git not answering within ten seconds or a committed config.json that the loader refuses. The verb then queues a technical question for the person with no class, which is the fault iss-2612201903496156 was fixed for. The prompt hook prints a line when the settings are refused, but it too says nothing when git runs out of time. It is rare. Every test of the refusal replaces queueFacilitatorAuto, and none runs it on a repository set to auto, so a change that made it always answer no would pass.
