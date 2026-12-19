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
remedy: "Resolve each stub's real tool through one helper that accepts only a compiled binary after symlinks."
resolution: "A realTool helper follows symlinks, accepts only Mach-O or ELF, falls back to /usr/bin and /bin, and skips otherwise; both stubs use it, with a test that a PATH-walking wrapper is refused."
impact: internal
---

The git and tar stubs in internal/core/lint/preflightscans_test.go exec the first git or tar on the test's PATH, so a host wrapper that finds the next tool by walking PATH would loop with the stub, exactly as the rm stub did (iss-2612191703595406). <!-- record-lint: forward-looking -->
