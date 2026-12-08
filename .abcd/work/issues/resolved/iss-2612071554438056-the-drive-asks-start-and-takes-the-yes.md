---
schema_version: 1
id: "iss-2612071554438056"
slug: "the-drive-asks-start-and-takes-the-yes"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Run the from-disk wall checks (login state among them) before the question, refusing before Start? is asked, and print one prefix on the refusal; test that a profile with no login is refused with no question asked"
resolution: "The drive asks the harness for the login from disk before its question and refuses a logged-out profile there, on one prefix"
impact: fix
resolved_by:
  commit: "3b845fcb1"
---

The drive asks Start? and takes the yes before it checks the login: on 7 Dec 2026 the person answered yes and only then read that the profile has no login and nothing started, a check the drive can make from disk before it asks; the refusal line also carries a doubled prefix, abcd: abcd drain --drive:.
