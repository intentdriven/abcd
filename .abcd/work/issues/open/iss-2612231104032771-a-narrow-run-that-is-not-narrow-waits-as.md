---
schema_version: 1
id: "iss-2612231104032771"
slug: "a-narrow-run-that-is-not-narrow-waits-as"
severity: "minor"
category: "process"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "With --wait --narrow, refuse such a command at once with exit 2, naming why it is not narrow and the form that is, since dropping --narrow is how a caller asks for a whole run; check first whether a caller such as precheck-audits relies on the fallback."
---

A run asked for with --narrow that does not count as narrow says so once and then waits as a whole run. A shell script, a race run or four or more packages is such a run: abcd implement load --wait --narrow prints in its first line that the command is not a narrow run, so --narrow marks nothing, and waits. An agent that starts it in the background reads the last line of the log, so nobody sees the notice. On 23 December 2026 five runs of three sessions waited up to an hour each, and past its turn such a run makes every narrow run stand aside for up to five minutes.

## Figures 2026-12-24, eighth round

Seen again on 24 December. A run of four packages held a whole-run place for 25 minutes: it was in the background, and nobody read its first line, which did say that it was no narrow run (reported). A test of 0.14 seconds run with `-overlay` took such a place too, and tests under `-exec` do the same. Settled: refuse with exit 2, naming what makes it no small run and the two ways on, which are to change the command or to leave `--narrow` out and wait as a whole run, so that nobody gets a larger place than they asked for. `-overlay` with a plain file may count as small in a second step; `-exec` may not, since it can start anything.

## Note, 24 December 2026, eleventh round

Commands that load the computer little still wait as whole runs. On 24 December three builders ran one package's test inside a write-denying sandbox (`sandbox-exec ... go test <package>`, or `go test -exec`), as sessions do since a test replaced a person's file on 23 December, and each stood in the queue for whole runs; one got round it by passing the sandbox in an environment variable. Two builders saw the same for `go generate`. A small run must begin with the word `go` and be `go test` without `-exec` (`IsNarrowCommand` in `internal/core/machineload/narrow.go`), so the refusal settled above would turn the sandboxed form away altogether, and the careful form costs most. Count `sandbox-exec -f <profile> go test ...`, and `go test -exec` with that wrapper, by the `go test` inside, since the sandbox only narrows what the test may write; whether a `go generate` of one package counts as small is to be measured.

## Note, 24 December 2026, twelfth round

On 24 December `go test -C <dir> ...` waited eight minutes in the queue of whole runs, and the line said only that the command is not a narrow run, not which word made it so. (The `-C` form is repaired: iss-2612160446186779.)

## Note, 24 December 2026, thirteenth round

On 24 December one named test run with `-overlay`, used to run a new test on the code before a change, counted as a whole run.
