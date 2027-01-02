---
schema_version: 1
id: "iss-2612301119044112"
slug: "what-the-plan-screen-of-abcd-ahoy"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "abcd ahoy install in a managed repository, 2026-12-30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "Proceed does exactly what the plan lists, or the plan lists those items as questions still to come; the report's needs-you items come from what is left after the run and never from the detection before it; a run is not reported clean while anything needs the owner; a test runs a setup to a clean end and refuses any needs-you item for a step the run did"
deferred_after: v0.19.3
deferral_reason: "The product thinker asked for this to be recorded first and not repaired yet. The repair goes with that of iss-2612301109114904, which touches every setup question and changes the ruling in adr-2610241101463288, and does not fit before this cut; it is the first work after it, together with the draft itd-2612141858405723. What holds until then, as seen: the plan screen starts on cancel, so Enter alone writes nothing from it. Answering ? does not protect here, because the list it shows is the one that leaves the two badges out. Customise asks about each README part by name, although the badge questions start on on, and --readme-parts none removes written parts, leaving one blank line. Nothing stops the closing report listing finished steps as needing the person; its done lines and the files show what was written."
resolution: "Proceed now takes the plan's defaults from an answers file as it does at a terminal, the plan lists only what the run writes and as it writes it, the needs-you list is read after the run, and a run with anything on that list is reported partial. Offers passed over are named apart from it."
impact: fix
---

What the plan screen of abcd ahoy install lists, what the run does and what it reports disagree.

Reproduced on v0.19.3 in throwaway repositories with a home of their own; the code is the same on main.

1. At a terminal, Proceed writes README badges the plan did not list. The plan says the README parts it keeps are "the licence line and the links" (planDefaultFor in internal/core/ahoy/setup_plan.go, a fixed text), while planDefaults answers yes to the README question and takes each part's own default, and the release and build badges are on by default in a project declared public (readmePartOn in readme_ask.go). In a public managed repository with the README question unanswered, Proceed wrote both badges with no question about README.md.

2. Away from a terminal, Proceed does not take what the plan lists. takeDefaults is set only at a terminal, and the README question and the drain rule are put only to a person at one (stepReadme, stepDrainRule). Answered from a file, neither was written, both came back as skipped and as needs-you items, and the two routing defaults the same list shows were asked as questions instead.

3. A run that leaves nothing required open reports as needing the person the steps it has just done. In Install (apply.go) a deferred fallback fills an empty needs list from the detection made before the run, and a full run with nothing left has an empty list. An upgrade run stamped setup_version and then listed, first, abcd ahoy install --only-waiting to stamp it. A first setup that answered every question it was asked listed twenty items, fifteen of them done by that same run, and ended by saying to do step 1.

4. Such a run reports status clean and "abcd is set up in this repository" while it lists items under needs you, the optional offers it skipped among them (six items on the upgrade run).

The main record of the setup questions is iss-2612301109114904. Related: iss-2612230853148568 (the plan ignores typed value flags) and iss-2612232247266639 (README parts left out without a word).

## Deferral 2026-12-30

Deferred past v0.19.3: The product thinker asked for this to be recorded first and not repaired yet. The repair goes with that of iss-2612301109114904, which touches every setup question and changes the ruling in adr-2610241101463288, and does not fit before this cut; it is the first work after it, together with the draft itd-2612141858405723. What holds until then, as seen: the plan screen starts on cancel, so Enter alone writes nothing from it. Answering ? does not protect here, because the list it shows is the one that leaves the two badges out. Customise asks about each README part by name, although the badge questions start on on, and --readme-parts none removes written parts, leaving one blank line. Nothing stops the closing report listing finished steps as needing the person; its done lines and the files show what was written.
