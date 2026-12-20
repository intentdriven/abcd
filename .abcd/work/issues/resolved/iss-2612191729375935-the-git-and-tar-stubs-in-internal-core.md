---
schema_version: 1
id: "iss-2612191729375935"
slug: "the-git-and-tar-stubs-in-internal-core"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "vulnhup-1219 Opus trust review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/preflightscans_test.go"
duplicates: ["iss-2612191749330684"]
remedy: "Resolve each stub's real tool through one helper that accepts only a compiled binary after symlinks."
resolution: "A realTool helper checks that a candidate resolves to a regular Mach-O or ELF file, returns it under the name it was found by, refuses a path holding a quote, falls back to /usr/bin and /bin, and fails under CI or skips elsewhere when nothing qualifies; the git, tar and rm stubs use it, rm from the system directories only, with a test that a PATH-walking wrapper script is refused."
impact: internal
---

The git and tar stubs in internal/core/lint/preflightscans_test.go exec the first git or tar on the test's PATH, so a host wrapper that finds the next tool by walking PATH would loop with the stub, exactly as the rm stub did (iss-2612191703595406). <!-- record-lint: forward-looking -->
