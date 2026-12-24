---
schema_version: 1
id: "iss-2612231233281485"
slug: "abcd-drain-drive-starts-in-a-repository"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "At the drive's start, before anything is reserved, read the make file at the commit lanes are cut from, not the working folder. Refuse only where there is none, or it holds neither the word preflight nor an include line. Do not reuse hasPreflightTarget as it stands: it misses a target that arrives by include or shares a rule line. Say in the refusal which receipt the target must write. Also end the drive, not only the lane, when a lane ends on make's no-rule line for preflight, or on a preflight that passes and leaves no receipt. State the requirement in commands/drain.md, commands/build.md and the drive's plan, make the dry run say when the target is missing, and have abcd build warn rather than refuse. Test, failing first: in internal/surface/cli, a drive in a fixture repository with no make file is refused with no lane opened and nothing reserved."
resolution: "abcd drain --drive refuses to start, before anything is reserved, where the make file at the root of the default branch as last fetched cannot hold a preflight target. Where the start goes on without having seen the word preflight, its plan says the target could not be checked, and why. A drive still opens the next lane after a preflight that lands nothing, which is iss-2612231240380174."
impact: fix
resolved_by:
  commit: "d48f156e68ca7b41dcea4210134779b3959cae14"
---

abcd drain --drive starts in a repository that has no make preflight target, then pays agents for lanes that can never land. It lands every lane through make preflight, but its start checks (drivePreconditions) ask for no make file or target, neither its plan nor commands/drain.md says one is needed, and abcd installs none. Without it make exits 2, which the drive reads as a failed check and answers with up to two paid fix rounds. No lane can repair this, because a lane may not change make files or scripts/. Each issue is built, reviewed and handed back, then the next one opens. A target that passes but writes no receipt lands nothing either. The fixed command and the start checks are older than the reviewed commits (released since v0.16.2); the fix rounds arrived within them. Read in the code; only make's exit status was run. Related: iss-2612100008146974 and dcn-2612091934560186 cover only how one lane reads that status, and dcn-2612131700356577, not built yet, would stop only the fix rounds. None checks at the start.
