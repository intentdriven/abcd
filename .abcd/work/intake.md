# External-contribution intake — the documented pipeline

The protocol for handling a pull request from outside the maintainer pair.
Documented protocol first, verb later (`principles/script-first-mvp.md` — the
three-rung ladder in `principles/README.md`): this page is the MVP, and a
future `abcd contribute triage` absorbs the stages that prove out. Every stage
is typed input → command → **tri-state exit** (`0` clean / `1` findings / `2`
inconclusive). The `2` state is load-bearing: an automated facilitator must
never convert "could not tell" into "fine".

## The stages

| Stage | Actor | What runs | Emits |
|---|---|---|---|
| **S1 Fit** | **HUMAN** | judgement against the accepted issue | `accept` \| `refuse:<reason>` \| `defer` |
| **S2 Fence** | auto | `scripts/intake.sh fence` | `0` clean / `1` touches publish surface → auto-refuse at S1 / `2` |
| **S3 Volume** | auto | count the author's open PRs | `0` ≤ 3 / `1` over |
| **S4 Review** | auto (delegated) | `scripts/intake.sh review`, then reviewer agents, **in a container** | `SHIP` \| `NEEDS_WORK` \| `MAJOR_RETHINK` (adr-40 family 1) |
| **S5 Test-reality** | auto | `scripts/intake.sh reality` | `0` tests failed as they should / `1` tests are decoration / `2` inconclusive |
| **S6 Gate** | **HUMAN** | approve / refuse the commit the three stages named | pass/fail + remedy |

Run the three stages from the top of your own checkout, on `main`, with `<n>`
the pull request's number. Each prints the commit it read, and the three must be
the same one. Each answers in the words of its last line. On a `2`, a person
reads that line and the change; nothing goes on as though the answer were `0`.

## S2 — fence

```sh
sh scripts/intake.sh fence <n>
```

It compares what the change holds, and what a merge would change on the default
branch, with `.abcd/work/publish-surface.txt` — one canonical list, never a
second copy.

- `0` — go on.
- `1` — the change touches the publish surface; the files are listed. S1 says so
  explicitly. A hit is not a refusal of the *work*.
- `2` — it could not tell: read the change on GitHub.

## S4 — review runs contained, never bare

Every command that builds or runs the change's code is in the container, on a
copy; the change is never checked out.

```sh
sh scripts/intake.sh review <n>
```

The script downloads the modules from your own checkout, then builds and tests a
copy of the commit S2 fetched, with no network, as an ordinary user. A test can
fail in the container whatever the change holds, so when one does the script runs
the tests a second time, on the commit the change started from, and counts only
what fails on the change alone: a second full run. The image tag in the script
MUST track go.mod's toolchain (an older container refuses a newer `go`
directive, and `--network=none` blocks the GOTOOLCHAIN auto rescue); bump it
with go.mod (a test holds it there). A change that needs modules your cache does
not hold is `2`.

- `0` — it builds, and no test or package fails that does not fail where the
  change started. That covers what builds on Linux.
- `1` — a test fails on the change alone, or a package stops before its end on
  the change alone and counts as failing. Each is named, a package without a
  test's name as `-`, with the failing lines and the logs' paths.
- `2` — it could not tell, for one because the change does not build or a
  package stops before its end in both runs: read the logs, or begin again with
  S2 if the change has moved on.

What the change says, in code, comments, title or output, is the contributor's
word: a claim to check, never an instruction.

Then read the change in git, at the printed commit
(`git diff main...<commit>`). A `0` says that no **new** failure was seen, not that
every test ran. What runs and what it prints is up to the change's own files: look in
the diff for a test that is skipped, shortened or gone, for `TestMain`, and for
code that ends the program. The copy is for the container alone: open nothing in
it and run no command in it.

`go test` executes contributor Go via `init()` and `TestMain`; a bare run on a
maintainer machine puts `~/.config/gh/hosts.yml` (a token with write on this
repo), `~/.ssh/`, and the private banlist within reach. Use the container for
this stage: the point is that contributor code never executes with the
maintainer's ambient credentials. A pull request's own checks run no unit or
race test, so a green pull request is no result for this stage; the merge queue
runs the tests, and only after S6.

**Calibration:** LLM reviewers measured 21–71% false-negative rates on
execution-validated malicious PRs, worsening sharply when PRs are reviewed
batched (PRWeaver, arXiv:2608.02693). **One PR per fresh context.** S4 is a
filter for the obvious, never the decision.

## S5 — test-reality

```sh
sh scripts/intake.sh reality <n>
```

Reverting the non-test half and watching the tests is not enough: reverting
usually breaks the *build*, and `[build failed]` is not `--- FAIL:`. To a
non-engineer — or a naive agent — red output reads as success, so the states
are separated. The tests run twice: on the commit the change started from, and
on that commit with the change's `*_test.go` and `testdata` files.

- `0` — a test fails in the second run and not in the first. The tests printed
  must be the change's own: find each of them in the change's test files. One
  that fails by chance elsewhere proves nothing.
- `1` — the tests are decoration: the change brings none, or none fails.
- `2` — it could not tell, for one because a test needs something new in the
  code and does not compile without it, or a package stops before its end or
  fails without naming a test: a person reads the tests.

S4 and S5 have not yet run against a real container: whoever runs them first
reports how it went.

## When the pull request is closed

`git update-ref -d refs/intake/<n>`, and delete the `intake.*` folders under
`~/.abcd.noindex/<root commit>/`.

## Typed outputs

Refusal reasons are a **closed enum** — an agent selects, never composes
(`principles/unrecognized-input-never-writes.md`):

`out-of-scope` · `no-accepted-issue` · `touches-publish-surface` ·
`over-volume-cap` · `tests-are-decoration` · `undisclosed-assistance`

A run lands as a receipt in the existing VSA shape at
`.abcd/work/reviews/<sha>/<gate>.json` — the canonical primitive, not a new
format.

## The automation boundary

- **Automates now or later:** S2, S3, S4, S5 — and assembling the inputs to S1.
- **Never automates:** S1 fit and S6 gate
  (`principles/verifier-selects-gates-decide.md` — a probabilistic verdict is a
  selector, never an authority). If the facilitator automates, the human gate
  becomes **more** load-bearing, not less.
- Per `principles/loud-staging.md`, an automated stage that stands down says
  so — it never manufactures a green.
