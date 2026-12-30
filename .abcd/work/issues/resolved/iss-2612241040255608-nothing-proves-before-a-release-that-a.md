---
schema_version: 1
id: "iss-2612241040255608"
slug: "nothing-proves-before-a-release-that-a"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "retrospective of 24 December 2026 on dangerous events"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Add one step to `make preflight` and to the release run that starts, through the load gate, a small test program that tries to open for writing, without changing it, each settings file the fence of iss-2612240110361325 protects, and to create a new file in each folder it protects, in the real home folder, found two ways before it starts: from `HOME` as the step was given it, and from the account database. The step passes only when every try fails, and it removes the file by its full path when one succeeds. A try counts as failed only when the write was refused: where a listed file is missing the step tries to create it and removes it again, and with nothing to try the step fails. A home folder of the tests' own does not stop the tries on the folder found from the account database, so the step needs the test runs fenced, on macOS and on the Linux runners, and lands with that change or after it. Test, with stand-in home folders: the step fails and leaves no file when nothing fences the program, and passes when the write is refused."
deferred_after: v0.19.2
deferral_reason: "Put off for v0.19.3 under dcn-2612271228313835. The release therefore goes out without proof that a test cannot write into the protected parts of the home folder; that check also depends on test runs being fenced."
resolution: "Met for the release run: each step of the merge queue's Linux jobs and of the macOS shards that runs Go tests is started through cmd/write-proof, but the one that tests the sandbox itself, which runs outside it. The program raises a write refusal (the preflight's sandbox on macOS, Landlock on Linux), proves it from inside and fails the step where it cannot, and the jobs that tag and publish need those successes. The two kinds of machine differ in one try. On a runner the forge provides, which is thrown away after the job, the proof also makes each listed file that is missing below a home, with any folder above it, and removes it; on macOS an empty folder made on the way can stay. On a person's computer the ruling of 25 December 2026 stands: such a file is named as not tried, so that a stopped proof leaves no settings file behind. A person's own preflight on Linux is not protected, and its proof says so."
impact: internal
---

Nothing proves before a release that a test cannot write into the protected files and folders of the home folder. A test runs with all the rights of the account that runs it. On 23 December 2026 a new test, not yet on the default branch, replaced the account's `.gitconfig` (iss-2612232316506102). Neither `make preflight` nor the release run tries whether a test could do the same, so a release can go out while it can. Any project whose tests run on a person's computer has the same.

## Note, 25 December 2026

Proven in the preflight on macOS; the release run and Linux are owed. `make preflight` now runs `cmd/write-proof` inside its protected stages, which fails them when a write gets through; `launch ship` refuses while the person's `protect.off` is set, but only where its own environment holds `ABCD_PROTECT_RUNS=1`: `scripts/abcd.sh` sets it, and an installed `abcd` started by hand does not, so it does not refuse there. Narrower than the remedy in one point, for safety: where a listed file is missing the proof does not create it, since a kill at that moment would leave a settings file behind (an empty `.gitconfig.lock` stops `git config --global`); it names such paths as not tried. Not done: the step in the release workflow, any protection or proof on Linux, and a records-only preflight, which runs no proof.

## Deferral 2026-12-27

Deferred past v0.19.2: Put off for v0.19.3 under dcn-2612271228313835. The release therefore goes out without proof that a test cannot write into the protected parts of the home folder; that check also depends on test runs being fenced.
