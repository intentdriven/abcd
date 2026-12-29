---
schema_version: 1
id: "iss-2612231526064515"
slug: "code-citation-not-rechecked-when-record"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "planning itd-2612231258074417"
origin: researcher-authored
production_mode: hand-written
remedy: "Once the check of itd-2612231258074417 is built, measure how often a cited record's text changes in a way that matters to the code; only if it does, keep a fingerprint of each cited record and list the citations whose record changed since, as a report and not a refusal."
---

A comment in code that cites a decision, intent or issue is not marked for another look when the text of that record changes. The link still resolves, so nothing says that the code may rest on wording that is gone. itd-78 plans this for links between intents only, and the check planned in itd-2612231258074417 reports superseded, deprecated and missing records, not edited ones.
