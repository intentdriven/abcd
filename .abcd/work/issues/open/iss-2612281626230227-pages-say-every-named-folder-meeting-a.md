---
schema_version: 1
id: "iss-2612281626230227"
slug: "pages-say-every-named-folder-meeting-a"
severity: "minor"
category: "documentation"
source: "review-followup"
found_during: "review of the write protection"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/writewall/list.go"
remedy: "Say in both pages which variables' folders are left writable where they meet the checkout and that the others stay refused"
---

Two pages say that a folder a variable names which meets the checkout the run works in is left writable and said, and that holds only for some variables. internal/core/writewall/list.go does it for the variables marked workedIn in its table; GH_CONFIG_DIR, ANTHROPIC_CONFIG_DIR, GNUPGHOME, CLOUDSDK_CONFIG, AWS_LOGIN_CACHE_DIRECTORY and DIRENV_CONFIG are not marked, so their folders are refused all the same, with no line. The sentences are in commands/implement.md (beginning: A plugin, settings or code folder a variable names) and .abcd/development/brief/04-surfaces/27-implement.md.

Added 31 December 2026: commit caa73ea28c removed the false sentence from both pages, which now say that such a folder may be left writable and that some stay refused. What is left is naming the folders that stay refused. They are nine: those of ANTHROPIC_CONFIG_DIR, DOCKER_CONFIG, GH_CONFIG_DIR, GNUPGHOME, CLOUDSDK_CONFIG, AWS_LOGIN_CACHE_DIRECTORY, DIRENV_CONFIG, GRADLE_USER_HOME and VSCODE_APPDATA; the list above misses DOCKER_CONFIG, GRADLE_USER_HOME and VSCODE_APPDATA.
