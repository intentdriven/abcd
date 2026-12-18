---
schema_version: 1
id: "iss-2612161552494309"
slug: "guard-reads-captures-through-a-variable"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "building the experiment guard entry"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/payload.go"
remedy: "In payloadRefs, read a program word by its last path segment when that segment is literal and the word is quoted so the shell cannot split it, and fall through to the cases for a named program; keep the guessed reading where the last segment is unknown or the word is unquoted, since its variable may then split into eval and more. It changes how every entry judges such a line, so run the whole guard suite and review it on its own. Tests: the three captures above are allowed; a last segment of bash with -c, or of eval, is still read as a script; \"$X\" experiment resume and \"${DIR}/${NAME}\" experiment resume stay refused; and TestStartingAnExperimentIsThePersonsAct takes back the argument line naming abcd experiment resume."
---

The guard refuses an ordinary capture when abcd is called through a path that opens with a variable and the quoted text names one of the person's acts. "${CLAUDE_PLUGIN_ROOT}/abcd" capture "an agent ran abcd experiment resume" is refused as abcd-experiment-start-any-program, and the same line naming abcd facilitator human or abcd needs waive jq as the any-program entry of that act, though the same captures through a bare abcd are allowed. The command pages tell an agent to call the binary through such a path. The cause is not in those entries: payloadRefs (internal/core/guard/payload.go) asks whether the whole program word holds an unknown part, so a word whose last path segment is literal counts as one that may be eval or a shell, and guessedEvalPayload reads its quoted arguments as a command line. The other readers of a program name, nameCouldBe and actReadings, read the last segment alone.
