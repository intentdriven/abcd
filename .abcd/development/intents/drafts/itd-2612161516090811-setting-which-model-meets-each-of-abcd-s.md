---
id: itd-2612161516090811
slug: setting-which-model-meets-each-of-abcd-s
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611101419006280, itd-2610030821294016, itd-2612092118041024]
related_intents: [itd-2612100728152309, itd-2612161234177016, itd-2612161516007424, itd-2611040344170206, itd-2610032150577708, itd-2610030810370060, itd-2612141858405723, itd-2612230820598786]
related_adrs: [adr-2612100728170293, adr-2610241101463288]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# abcd ahoy finds the models a person can reach and helps them map each class

## Press Release

> Setting which model meets each of abcd's classes is easy. During abcd ahoy, abcd finds out which model services and subscriptions the person can already reach, shows abcd's suggested model for each class beside what is available, asks the person what they want each class to mean, and offers to help put the answer in their own settings, showing every file it would change before anything is written. For now the command line gives the basic picture: each class, the model it resolves to on this machine, where that came from, and the routes found. A fuller guided setup, with comparisons and walkthroughs, comes later in abcd's web interface. abcd's classes stay suggestions; the map is the person's.

## Why This Matters

> The product thinker ruled on 16 December that abcd's classes are only suggestions and that each person sets which model meets each class in their own settings; they added that this must be easy, with abcd finding the person's options during setup, asking what they want and offering to help, the full guidance most likely in a later web interface or native app and only basic information on the command line for now (dcn-2612161515497836). Their ruling of 25 December (dcn-2612251401449816) drops a native app from what abcd aims for. The web is built first, and an app comes up again only if the web turns out to fall short.
>
> Today the map is `models.classes` and `models.effort` in `~/.abcd.noindex/config.json`, read over a bundled map of one vendor's models (the brief's configuration chapter, The model classes and their effort). A person learns of it from that chapter, and nothing in setup says which class resolves to which model on their machine, where that came from, or which other routes they could point a class at. `abcd ahoy connect` already verifies a provider and offers its models (itd-2610030821294016), and the planned itd-2612092118041024 lets a person name their vendor once; neither shows the whole map or asks the person what they want it to be.

## Mechanism

> We expect a person to set a map they understand, rather than run on one they never saw, because setup already reaches every place the routes are recorded (the person's file, the providers `ahoy connect` verified, the profiles a person registered) and can show them beside abcd's suggestion in one screen, under the transparent-prompts rule setup already meets. This would be shown wrong if, after setup, a person could not say which model their research and default classes run, or if setup wrote any part of the map without the person's own act.

## Scope Conditions

- The map is `models.classes` and `models.effort` in the person's own file, read under adr-2612100728170293 point 2; a repository's value is skipped as it is today.
- The routes found are those abcd can see without a network call the person did not agree to: the person's file, the providers already connected and the profiles registered. Asking a vendor which models it serves stays the person's explicit act, as it is in `ahoy connect`.
- This intent covers the command line's basic information and the setup questions. The full guided setup belongs to abcd's web interface, and no record carries it yet.

## Acceptance Criteria

- **Given** a person with no `models.classes` in their own file, **when** they run `abcd ahoy`, **then** the report names each class, the model abcd suggests for it, that the suggestion is abcd's and not theirs, and the one step that lets them set their own. *(Proposed; unconfirmed.)*
- **Given** a person whose file maps some classes, **when** they ask ahoy for the model map, **then** it lists each class with the model and effort it resolves to on this machine and the file that set each, and lists the connected providers and registered profiles a class could be pointed at. *(Proposed; unconfirmed.)*
- **Given** a person who answers the setup questions on what each class should mean, **when** abcd offers to put the answer in place, **then** it shows the command and every file it would change, for the person to run themselves, and an agent never writes the person's file (adr-2612100728170293 point 6). *(Proposed; unconfirmed.)*
- **Given** a class mapped to a model on a route the person has not connected, **when** ahoy reports the map, **then** it names the class, the model and the missing connection, and the step that connects it. *(Proposed; unconfirmed.)*
- **Given** a host session, **when** ahoy asks the setup questions, **then** each question follows the asking rules and the transparent-prompts invariant, one thing at a time, with what each option means and how to change it later. *(Proposed; unconfirmed.)*
- **Given** any abcd release, **when** ahoy shows abcd's suggestion for a class, **then** the suggestion comes from the table that release bundles, one row per vendor, Anthropic's row naming fixed model ids or the vendor's harness aliases (dcn-2612181519325688) and every other row pinning each class to a fixed model id (never a vendor's floating alias such as a `-latest` name), each beside the effort suggested for it, or none where the model has no effort setting (itd-2612230820598786), with the date the row was last reviewed and the source it rests on, and the suggestion changes only when abcd itself is updated, never by a fetch between releases. *(Proposed from the public ideate verdict of 18 Dec; unconfirmed.)*
- **Given** a person whose own file maps a class, **when** that class resolves anywhere in abcd, **then** the person's model is used and abcd's suggestion is only shown beside it. *(Proposed from the same verdict; unconfirmed.)*
- **Given** a person who asks ahoy which models their connected key can reach, **when** the check runs, **then** abcd lists the vendor's models through that key, proves each suggested or mapped model answers with a one-token call whose cost it shows before asking for the person's yes, and names any model past or near its retirement date; it never ranks models, never picks a class and never runs without that request. *(Proposed from the same verdict; unconfirmed.)*

## What's Out of Scope

- The full guided setup with comparisons and walkthroughs: the later web interface (the dashboard of itd-2610032150577708), which no record yet owns for this.
- A list of tested models abcd ships as authoritative: the ruling keeps abcd's classes as suggestions (dcn-2612161515497836).
- Assigning a role to a route or a class per context: itd-2612100728152309.
- Fetching a class map between releases, taking classes from a public model registry or leaderboard, and an agent that tests models to assign classes: each was weighed and rejected in the public ideate verdict of 18 Dec (model-class-mapping). A registry may supply facts (ids, prices, lifecycle) on the person's request, never the classes.

## Open Questions

- **The suggestion's force.** Whether a run with no class map in the person's file runs on abcd's suggested map after one line saying so, as today, or waits until the person has set or accepted it.
- **The native app.** No record carries a native app for abcd; whether one is filed, or the web interface is the only later home, is for the product thinker. **Resolved 2026-12-25:** none is filed, and the web interface is the later home (dcn-2612251401449816).

## Typed Links

- builds on itd-2611101419006280: the classes and the person's map this setup fills in.
- builds on itd-2610030821294016: the connection step whose verified providers setup lists as routes.
- builds on itd-2612092118041024: naming a vendor once, which becomes one answer setup can offer.
- related: itd-2612230820598786, which gives each class of the suggested table a model and an effort.
- dcn-2612181519325688: the reconciliation with the alias table, Anthropic's row on harness aliases and every other row on pinned ids.
- refines the public ideate verdict model-class-mapping (.abcd/development/research/ideas/488a0aa96ac5de805348635b27036addf15cddc2/2026-12-18-ideate-model-class-mapping.md, reframed): the shape of the suggestion table and the on-request reach check above follow it.
- The class words are those the product thinker ruled on 16 December (dcn-2612162156442887): hardest, strong, everyday and light, which the bundled table uses once itd-2612230820598786 renames them.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
