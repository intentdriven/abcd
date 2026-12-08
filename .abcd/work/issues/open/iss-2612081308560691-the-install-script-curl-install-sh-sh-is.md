---
schema_version: 1
id: "iss-2612081308560691"
slug: "the-install-script-curl-install-sh-sh-is"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "site-src/install.sh.tmpl"
remedy: "In site-src/install.sh.tmpl, print one short line per step as it starts and a tick line as it finishes (platform detected, latest release found with its version, downloaded, checksum verified, provenance verified or the existing warning, installed to its path, PATH checked), keep warnings inline at the step they belong to, and end with one summary line naming the version, the install path and the next command; on a terminal use a spinner and colour, otherwise plain lines with no escape codes, and keep everything on stderr except the final summary. Re-render the README install block and test the output shape against a fake release in the existing install-script tests."
---

The install script (curl ... install.sh | sh) is almost silent: it prints only warnings and errors, so a person cannot see what it is doing or what it did. Other CLIs' installers show each step as it happens (detecting the platform, finding the latest version, downloading, checksum verified, extracting, configuring the shell) and end with one line naming what was installed, where, and the command to run next. The person asked for abcd's install to be that transparent.
