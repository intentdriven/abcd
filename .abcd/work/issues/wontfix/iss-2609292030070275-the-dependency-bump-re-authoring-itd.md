---
schema_version: 1
id: "iss-2609292030070275"
slug: "the-dependency-bump-re-authoring-itd"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "autonomous run A resumed 2026-09-25, lane depReauthor"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/dependency-reauthor.yml"
deferred_after: "v0.11.1"
deferral_reason: "owed by the person (rulings 7 and H2 of 2026-09-29): creating and installing the GitHub App, storing its two Dependabot secrets and setting the owner are the person's acts; the lane built everything else and cannot run the live forge"
remedy: "the person creates and installs the App, stores the two Dependabot secrets and sets the owner; one live bump is watched through, then spc-2609221843355061 closes"
wontfix_reason: "The re-author route this waits on is retired in this repository (adr-2612162248157957): the dependency bot now authors its own bumps, the workflow and script are removed, and its spec is closed, so no bump will ever be watched re-authored as the owner here."
---

The dependency-bump re-authoring (itd-2609221842494980, spc-2609221843355061) has never run against the live forge, so its first acceptance criterion is proven only offline, against a stand-in App API and a local remote. The person's steps are owed: create a GitHub App with Contents read and write, install it on this repository, store its id and private key as the Dependabot secrets DEPENDENCY_REAUTHOR_APP_ID and DEPENDENCY_REAUTHOR_APP_KEY, and set owner_name and owner_email in .abcd/config/dependency-reauthor.conf. Until then every in-bound bump is refused by name and stays a person's to land. Done when one real dependabot go_modules or pip bump is watched re-authored as the owner, re-checked green by the attribution gate and merged; then the spec closes and the intent ships (Refs: iss-2609221820487644).

## Grounds

- declined: no live re-authoring run can happen in this repository; a re-author workflow restored here would show it wrong
