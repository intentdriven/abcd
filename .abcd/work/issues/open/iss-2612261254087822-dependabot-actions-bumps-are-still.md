---
schema_version: 1
id: "iss-2612261254087822"
slug: "dependabot-actions-bumps-are-still"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "review of the record of dcn-2612261237157278"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-attribution.sh"
remedy: "After iss-209's fix, which takes in the pins in project-site.yml as well as the release templates, admit the declared bot's workflow bumps in the gate, its declaration and its cases in one security-reviewed change, with a new ADR and each statement of the rule updated to match"
blocked_by: [iss-209]
---

The product thinker has ruled that Dependabot may author its own GitHub Actions bumps here (dcn-2612261237157278). For the attribution gate a workflow file remains outside the bot's bound, so until this change is in, these updates are a person's to land. No open record or planned intent carried it: itd-2612241036548918 and its spec spc-2612241128173222 leave abcd's own gate alone, and the draft itd-2609301020001595 reaches pinned-action bumps by a route that adr-2612241036388772 says must be thought through again.

## Conditions

- iss-209 is fixed first. It is graded major, and nobody has tried its proposed remedy.
- That fix covers a third workflow besides the two release ones. `TestAbcdsRecordIsOnTheProjectRouteSetupWrites`, in `internal/core/site/setup_pages_beside_test.go`, requires `.github/workflows/project-site.yml` to equal, byte for byte, what abcd renders; `pinTokenPairs`, in `internal/core/launch/scaffold/pinsync.go`, is the list that takes that file's pins back to its sources. The body of iss-209 speaks only of `release.yml` and `auto-release.yml`; `project-site.yml` comes in only through its remedy line. `actions/checkout` is used by all three. Four more are pinned in `project-site.yml` and in neither release workflow: `upload-artifact`, `download-artifact`, `upload-pages-artifact` and `deploy-pages`. So a fix that handled the release workflows alone would leave a bump of any of these five failing the test, for a person to land. The product thinker's ruling names only the release templates, and nothing here stretches it further.
- This change gets a security review, with the gate's rule named as one of its subjects.

## For the review to examine

- A workflow file deserves less trust than a manifest or lock file. The bound looks at which files a commit modifies and never reads what went into them, the author identity is whatever the committer typed, some workflows can publish releases, and one of them runs the gate.
- Stored credentials are exposed too. `.github/workflows/site.yml` hands the site's deploy credentials, an API token and an account id for production and another pair for previews, to a third-party action, so a bump of that action changes the code that receives them. `.github/workflows/reservation-sweep.yml` reads `RESERVATION_SWEEP_APP_ID` and `RESERVATION_SWEEP_APP_KEY`.
- The open issue iss-2612162353287318 notes that CI takes the gate from the pull request's own merge ref, so an edit to the gate is judged by the edited copy. Workflow files decide how the gate is called. The review should settle whether that issue has to be closed before they enter the bound.
- The open issue iss-2612162322542846 records two parts of the bound that the gate leaves unchecked. It judges what remains exposed on the premise that such a bot commit reaches manifests and lock files alone, and admitting workflow files ends that premise. The review should settle whether those checks must land first.
- Under the remedy iss-209 proposes, the scaffold reads action pins from abcd's committed workflows. A pin the bot wrote would then travel into the release workflows that managed repositories receive from abcd.
- The mirrored rules for `main` ask for no approval (`.abcd/work/rulesets/README.md`). Nothing therefore makes a person read what such a commit contains before it merges.

## What the change touches

- `scripts/check-attribution.sh`, its cases, and `.abcd/config/dependency-bot.conf`, whose header comment keeps Actions bumps with a person.
- A new ADR amending adr-2612162248157957 and item 1 of adr-2612241036388772.
- Brief invariant 20.
- `.github/CONTRIBUTING.md` and the `ATTRIBUTION` domain in `.abcd/rules.json`, which both say a person lands an Actions bump.
- `AGENTS.md`, the comments in `.github/workflows/attribution.yml` and the gate's refusal note mention other bot changes without naming Actions, so each needs a read for truth.

The list comes from searching tracked files for the bot and for Actions bumps and may not be complete.
