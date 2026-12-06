---
schema_version: 1
id: "iss-2612060845099676"
slug: "a-pull-request-body-can-name-a-security"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/land.go"
remedy: "Have land, before it arms a pull request, compare the pull request's title and body with the findings and notes sections of the security receipt it recorded for the head, and refuse with the overlapping sentence named when a run of distinctive words from a finding appears in the public text."
---

A pull-request body can name a security reviewer's notes in public, and nothing in abcd stops it: the outbound lint judges session links, tool footers and quoted people only. On 6 December racegate-1205's prepared body described two of its security review's carried notes in plain words, and passed the lint; it was reworded by hand before the pull request was opened. The rule that a security finding is named nowhere public rests entirely on the session reading every body it posts.
