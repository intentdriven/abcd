---
id: spc-2612281014127771
slug: a-person-points-one-of-a-build-s-two
intent: itd-2612241131523235
origin: researcher-authored
production_mode: hand-written
---
# a-person-points-one-of-a-build-s-two

## Summary

Delivers itd-2612241131523235: in a run a session steps, one reviewer's place of one
role is given to a model the person connected. abcd composes the whole review as one
request with the code the hand-run review runs, and files the answer as an ordinary
verdict. Vertex comes first and a keyless model on the person's computer after it
(dcn-2612280908043090).

**What may be built, and what may not run.** Steps 1 to 6 may be built now. They admit
no provider for a connected review outside tests, where a stand-in takes its place
(dcn-2612280908277730). Step 7 admits Vertex. It is not started until the person has
confirmed dcn-2612261027202216 at their own terminal, which no one else can do, and
adr-2612261157312670 is accepted, which the technical facilitator may do, on auto too.
Step 8 needs that acceptance alone, though a step 7 handed back in the same run can keep
it from being opened. A step's `needs:` line names step numbers only, and abcd has no
line for a wait on a record (iss-2609260932372448), so both steps open by reading the
records they need: a builder that finds one not yet so builds nothing and hands the lane
back. A hand-back ends the run's opening of lanes and leaves the spec open, and a lane
running beside it finishes and is held until a person releases it. Once the records are
as needed, the run's directory is removed and the intent is built again, which takes up
only the steps not yet landed. Until step 7 lands, a person whose setting names a Vertex
block is told it is not yet in use and their reviews run as they do today.

**Proof.** Offline, with a stand-in on this computer speaking the Vertex protocol and a
home directory of the test's own. No lane calls a paid model or is handed a key. The
live proof after step 7 is the person's.

### Requirements that hold in every step

- One assembly, one screening, one send: `internal/core/landreview`, given the commits
  to read, the role's instructions, the lane's context, the size limit and the verdict
  form by its caller (dcn-2612280908058985). `abcd land review` behaves as before.
- A review given to the connected model never passes to the host, a runner or another
  model because it could not be given. The one way to the host is a rule that keeps the
  change from being sent, or the person's own settings.
- A private key, whole or in part, is never blanked and sent, and a change under which
  the scan's own settings differ from the base commit is not sent: the host reviews both
  (dcn-2612280939588955).
- Where outcomes meet, the host comes first, then the hold, then the wait
  (dcn-2612280939594092). A writer not yet known is judged before all three.
- A reported model is compared with the configured one as the hand-run review compares
  models (`internal/core/landing/reviewer.go`); a writer is compared as the loop
  compares writers today
  (dcn-2612280940008445).
- The place is marked as the connected model's when it is handed out, under the run's
  lock, so a stopped and restarted step does not hand it to the host. From then on its
  verdict comes from abcd's call to that model and from nowhere else: before sending,
  while the request is out, after a step cut short and while held alike. Any other return
  offered for the place is turned away and told why, and one found where the verdict is
  expected does not stand in for the model's answer. The loop's rule under which such a
  file wins over a runner's answer does not reach a marked place. The place becomes the
  host's again only when abcd itself makes it so, on a rule that keeps the change at home
  or on the person's own settings (dcn-2612281053259570).
- Nothing is filed as a pass unless one whole answer states one verdict on the reviewed
  commit and the provider reports a model that wrote none of the change. The model
  judged and recorded is the one the provider reports.
- A request that may have left counts as sent.
- The request states an output limit of 65536 tokens, reasoning counted, lowered to the
  model's largest listed output and, on a server on this computer, to what its context
  leaves (dcn-2612280935503964). The sum set aside is reckoned from that limit.
  `abcd land review` states no limit, as today.
- A connected review cannot be named on a command line or in the environment, and no
  step opens such a way: the setting is read from the person's file alone. Any that is ever
  added is refused before any launch (dcn-2612280940003497). The rule is about the
  review a build or a drain gives: `abcd land review` keeps its `--model`. At the
  intent's audit the criterion is shown by the list of flags and variables; what it
  says of a later one binds later work through adr-2612100728170293.
- A writer not yet known refuses no run. One still unknown when the review is due hands
  the lane back, as the loop does for any reviewer it cannot tell apart, with nothing
  sent (dcn-2612280935497933).
- A very large change can end with no whole answer (iss-2612271352433203,
  iss-2612261346204567). That is a held review.

## Footprint

- packages: internal/core/landreview, internal/core/oracle, internal/core/implement/loop, internal/surface/cli/build.go, internal/surface/cli/drain.go, internal/core/landing, commands/ahoy.md, commands/build.md, commands/drain.md, commands/implement.md, docs/reference/cli/commands.md, docs/reference/cli/commands/implement.json, .abcd/development/release/surface.json, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/35-drain.md
- tests: internal/core/landreview/options_test.go, internal/core/landreview/limit_test.go, internal/core/oracle/connected_test.go, internal/core/implement/loop/connected_review_test.go, internal/core/implement/loop/connected_money_test.go, internal/core/implement/loop/connected_start_test.go, internal/core/implement/loop/connected_held_test.go, internal/core/implement/loop/connected_drain_test.go, internal/core/implement/loop/drive_test.go, internal/surface/cli/implement_connected_test.go

## Steps

1. A connected review goes out and comes back through a build, against a stand-in
   - needs: none
   - packages: internal/core/landreview, internal/core/oracle/connected.go, internal/core/implement/loop/connected_review.go, internal/core/implement/loop/validate.go, internal/core/implement/loop/state.go, internal/core/implement/loop/reviewers.go, internal/surface/cli/build.go, internal/core/landing
   - tests: internal/core/landreview/options_test.go, internal/core/oracle/connected_test.go, internal/core/implement/loop/connected_review_test.go, internal/surface/cli/implement_connected_test.go
   - `oracle.connected_review` is read from the person's file alone: role, place,
     provider block, model, wait for the answer to begin (dcn-2612280908261548,
     dcn-2612280908257161). The same key in a repository's file is skipped with a notice
     saying where it belongs. No flag and no environment variable is added for it.
   - See fail first: `abcd implement step` on a lane at review sends one request to the
     stand-in and the verdict lands on the usual receipt at the place's class, with a
     record of the provider, the model asked, the model reported, the tokens, the
     redactions and that the reviewer saw only what it was sent; a role with two
     reviewers keeps the other; with admission closed
     nothing is sent and the setting is named as not yet in use; nothing sent leaves the
     review waiting with its reason and the next step sends once the cause is gone; each
     way of bringing back no usable review leaves it held; the key appears nowhere in
     records, returns, logs or messages; the existing tests of `abcd land review` pass
     unchanged.
   - See fail first: the stand-in receives the request stating its output limit, lower
     for a model listed with a smaller one; a lane whose writer's model is not known at
     review is handed back with nothing sent; a dated or suffixed spelling of the
     configured model is taken, and another model is not.
   - See fail first: the request carries the role's instructions, the lane's title,
     branch, brief, reports and resolution notes, its commit messages, the diff and the
     touched files as the reviewed commit has them, and offers the model no tool.
   - See fail first: a return offered for the place while the stand-in still holds its
     answer back is turned away and told why, and a file put where the verdict is
     expected leaves the stand-in's answer the one filed; both hold after a step cut
     short before it judged the reply.
   - landed: 798d1176a512, b3f0e4f4dab2, a1bd82349690, 427aabf8f5eb, ec51838d6a07, 12268583e07b, e33dbe594409, 32a09425bf7a, f6d14820bbac, 8c50eab61b49, 05fd4cc3f466, 66fe5f20a0bc, 1bea6c07fd40, 2db34aeee818, 0daaa947aa78

2. What is sent fits, and what must not go stays
   - needs: 1
   - packages: internal/core/landreview, internal/core/implement/loop/connected_review.go, internal/core/implement/loop/reviewers.go
   - tests: internal/core/landreview/limit_test.go, internal/core/implement/loop/connected_review_test.go
   - The assembly takes its limit as a value and sends files in part until the request
     fits; the diff is never cut (dcn-2612280908234382).
   - The assembly says which kind each refusal is: a rule that keeps the change at home,
     a cause in the change itself, or something outside it, a check that cannot run among
     the last. Where one change gives several kinds, the first in that order decides.
   - See fail first: a change over a small limit but within it in parts is sent; a
     private name, a text under embargo, a file named as a secret, a private key or its opening
     line, a secret that cannot be blanked or stands in a part not sent, changed scan
     settings and a repository that keeps its reviews at home each give the review to the
     host with nothing sent, the rule named and the matched text not repeated; a file both
     secret-named and not text goes to the host; a file that cannot
     travel as text, a change the model helped write and a change too large even in
     parts are held with nothing sent (dcn-2612280908229848).
   - landed: 3bde985baea6, 2c08a354d819, 40c0cb791015, a59188cc97da, 74194a7cf01a, 66fa0b5b551a, dce2b6a1160e, 87232cf83676, c294ecc5549f, 79124b2b4a34, bc293028a52e, 78d0f0ffb502, 5ed9ea50f6c4
   - also in this step: 36069c817465, 7bbd3467b00d, 1bea6c07fd40, 2db34aeee818

3. The money is set aside before the request and settled after it
   - needs: 1
   - packages: internal/core/implement/loop/connected_review.go, internal/core/implement/loop/connected_money.go
   - tests: internal/core/implement/loop/connected_money_test.go
   - Look at the default branch first. Where the ledger's gate
     (spc-2612232334382302, step 2) is there, wire no reservation; carry its refusals
     into waiting and its cost into the record. Where it is not, reserve under the
     block's key against day, week and month, and settle by the ledger's rules
     (dcn-2612261157549652, dcn-2612280908258358).
   - Either way the output side of the sum is the request's stated limit, never the
     model's largest output. A sum above a figure itself is told apart from one that
     only exceeds what is left of it: the first waits saying the limit is too low, the
     second saying which period it waits for (dcn-2612280935503964).
   - See fail first: a request leaves only after its worst cost is set aside; a reached
     figure, an unpriced model, a price too old and any other refusal send nothing and
     leave the review waiting; a figure too low for the request is named as too low; an
     ending with no usable answer is charged as the ledger says; the record carries the
     cost marked as abcd's estimate.
   - landed: 4b776da9c6e8, 8aeffacf08a3, 656f17a6a606, 6e5b8dc8d3b8, a018b65853d8, da366a7c2e73, 9381be6d067b, 84ab865c8b70, ce37099ecd49, 5fce7a87d885, 2a2c7fb50970, b665ed6fe7a8, e9a67da5bd71, 26f54b4f38d1, f27f8ddc0f10, ce8e16b8bc4f
   - also in this step: 2d15bb8bf783, 30f4a6954e0b, 21a8e2a69ffa, de9e7f06ec7a, e077d8ae6e82, 8e7bea967324, d0e5249ea601

4. What refuses a run at its start, and what is checked again before each request
   - needs: 1, 3
   - packages: internal/core/implement/loop/reviewset.go, internal/core/implement/loop/connected_review.go, internal/core/oracle/connected.go
   - tests: internal/core/implement/loop/connected_start_test.go
   - See fail first: a place the role does not run, none named of two
     (dcn-2612280908059111), a model name that cannot be compared or that matches a
     known writer (dcn-2612280935497933), both roles left without a reviewer that opens
     files, a provider elsewhere that is unlisted or takes no key, a Vertex block with
     no key, a route that would spend with no enforced limit, and a figure below the
     price of the output limit alone, where a price is to hand (dcn-2612280935503964),
     each refuse the start and say what to change; a writer not yet known, the drive, a
     repository that keeps its reviews at home and a planning run start; each cause
     arising mid-run sends nothing and leaves the review waiting, save a writer found
     to match, which holds it (dcn-2612280908229848).
   - Where mid-run the setting no longer names one place the role runs, a review already
     handed to the model remains the model's, and reviews of that role not yet handed out
     wait: none goes to the host over it.
   - landed: dd8486112abb, e6b9511e1de3, eb78d97c5017
   - also in this step: 4c6cf37b1255

5. Waiting and held reviews stay where they are
   - needs: 1, 2
   - packages: internal/core/implement/loop/drain.go, internal/core/implement/loop/drain_inwork.go, internal/core/implement/loop/stuck.go, internal/surface/cli/drain.go, internal/core/implement/loop/runner_pause.go, internal/core/implement/loop/drive.go, internal/core/implement/loop/terminal.go, internal/core/implement/loop/validate.go, internal/surface/cli/build.go, commands/implement.md, commands/drain.md, docs/reference/cli/commands.md, docs/reference/cli/commands/implement.json, .abcd/development/release/surface.json, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/core/implement/loop/connected_drain_test.go, internal/core/implement/loop/connected_held_test.go, internal/core/implement/loop/drive_test.go, internal/surface/cli/implement_connected_test.go
   - `abcd implement step` gains a flag that names one held review and asks the model
     once more. The drive cannot pass it.
   - A session's drain (dcn-2612281002409742): a lane whose connected review waits or is
     held is left out of the lanes in work and keeps its reservation; the drain opens
     further lanes, comes back to a waiting one each pass and to a held one after a
     named step, a settings change or a discard, names each with its reason, and records
     no refused step for either. At three or more such lanes, a fixed figure, it opens
     none. While even one remains the drain does not end, whether no issue is left or
     its `--max` is reached. The drain's brief page states both the count and the end.
   - See fail first, for the drain: with one lane in work allowed, a waiting first lane
     lets a second open; with three waiting or held no fourth opens and each is named,
     and with four, under a higher limit on lanes in work, none opens either;
     a lane held or waiting past the stuck bounds, by count and by time, is not handed
     back; with one waiting lane the drain stays open both when no issue is left and when
     its `--max` is reached; a waiting lane whose rules are met is sent at a later pass.
   - See fail first: an ordinary step after a failure sends nothing; the named step
     sends once; the retry of held roles and the release of a role to the host leave a
     connected review alone; for a waiting and for a held review any other return, offered or
     found in place, is turned away and told why, with nothing filed from it
     (dcn-2612281053259570); the drive passes a session's lane over, whether its review waits, is
     held or first falls due under the drive, and reviews its own lanes as today
     (dcn-2612280908243992, dcn-2612280935514314); a lane whose change a rule gives to the
     host is reviewed by the drive as today; changed settings, or a removed cause of a hold nothing was
     sent for, are followed at the next step; status and record name the cause and the
     ways it can move.
   - landed: 934b022d4810, 5e640c0ca895, 20dea38c359c, ab8aa25af502, 8fcd0a1b37d4, 7dbf9a7fdc78, 8f6f93b26fc8, 26b413ba63f7, ac5f78b1eeae, 0359b281dbf0, 61e67bbd1c0c, 31031cead823, b9b1f7a2ef3d, 36283a8f03d6, 4a28fe440bee, fe7d3d16ff51
   - also in this step: ece87916afb3, 1bf94d6701be, f527359ae195, da71616dada8, f1268b19c793, 8d2c81b41e17, 9708a5f085e8, 988205321a10, 8b79039f976c, 5b9ee857bab7, 2377adb08735, 8c349fbc5e20

6. A provider elsewhere takes only what the person allows
   - needs: 2
   - packages: internal/core/oracle/config.go, internal/core/oracle/selfcontained.go, internal/core/oracle/connected.go, internal/core/implement/loop/connected_review.go
   - tests: internal/core/oracle/connected_test.go, internal/core/implement/loop/connected_review_test.go
   - The list of providers is `oracle.bundled_context_providers`, already read from the
     person's file. The parts list and the size cap, per project over the person's
     default, take the shape itd-2609301918174237 gives `oracle.bundles`; use that
     intent's code where it has landed.
   - A Vertex block counts as elsewhere whatever address it names: it needs the person's
     list entry and is bound by the parts list and the cap, a stand-in's block included.
   - The record of such a review names the list and the cap applied.
   - See fail first: an unlisted provider is sent nothing; the project's cap beats the
     person's default and neither raises the limit on a whole request; a part left out
     that is not a changed file is named to the model; a changed file left out sends
     nothing and holds the review (dcn-2612280908220836); a repository's list or cap is
     warned and ignored.
   - landed: 6925d6f63c71, 0f3ded09ea3e, 0897a5db06ac, 500daf18537f, 65108d959492, 2cd429d8bafc, 1e46d7787f83, 0cb3fb2f2ca7, 2ddacfbc86b6
   - also in this step: f44cac997687, 178bb4fadcf0, 68263a65b4c2, 5606ab3bef5b, 4f68abd076c2, 2dcf8f7fff7b, 623ce57d1687, fde6cd7e6a53, 720a7dad1c33

7. Vertex is switched on
   - needs: 2, 3, 4, 5, 6
   - packages: internal/core/oracle/connected.go, commands/build.md, commands/implement.md, commands/drain.md, commands/ahoy.md, docs/reference/cli/commands.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: internal/core/oracle/connected_test.go, internal/surface/cli/implement_connected_test.go
   - Before anything is built, read dcn-2612261027202216 and adr-2612261157312670 at the
     lane's base. The decision must carry the person's review mark with the verdict
     `accepted`, and the ADR's status must be `accepted`, whether the person or the
     facilitator on auto accepted it. Where either is not so, build nothing and hand the
     lane back as a `trust-rule` finding naming the record.
   - Until this step lands, a Vertex setting is answered as not yet in use and reviews
     run as today.
   - Admitted: a Vertex block that names a key, has a weekly limit and is on the
     person's list, for a review their own file names.
   - Invariant 2 takes its exception where step 8 has not written it, and a new
     invariant states what a keyed provider may be sent, with this one exception.
   - The command pages say that a review can take many minutes and that a session runs
     the step so that its host's command time limit does not end it.
   - See fail first: the stand-in, set up as a person sets up a provider, receives the
     review with no test opening the admission; a block without a key, a weekly limit or
     a list entry receives nothing.
   - landed: 3113771a6ee6, 666159f84288, 27f59abe1dcc, 9826bb1f42eb, c3f0e0f30089, 1e3ea0f76fae, 9c690bf93a49, a7cac43b2a36, e405fa713337, 9582a94a4008

8. A keyless model on the person's own computer gives the review
   - needs: 2, 4, 5, 6
   - packages: internal/core/oracle/connected.go, internal/core/oracle/localpin.go, internal/core/implement/loop/connected_review.go, commands/build.md, commands/implement.md, docs/reference/cli/commands.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: internal/core/oracle/connected_test.go, internal/core/implement/loop/connected_review_test.go
   - Before anything is built, read adr-2612261157312670 at the lane's base: unless its
     status is `accepted`, whether the person or the facilitator on auto accepted it,
     build nothing and hand the lane back as a `trust-rule` finding.
     The step also waits for step 6, which it does not use, so that such a hand-back
     cannot stop that step from being built.
   - It does not wait for step 7 or for dcn-2612261027202216: the server takes no key,
     and the person's own naming of it is what carries the sending
     (dcn-2612280936595848). Where it listens says nothing of where the contents end up, so
     a run that would use it says at its start that abcd cannot see whether the server
     passes requests on, and each review's record notes it. If this step lands before step
     7, it writes invariant 2's exception.
   - The context holds prompt and answer together, so files are fitted to leave at least
     16384 tokens for the answer, the output limit stated is what is left up to 65536,
     and a confirmed context of no more than 16384 refuses the start, or,
     found mid-run, leaves the review waiting (dcn-2612281002418579). The 16384 is a
     floor under which nothing is sent, not room enough for every answer. The lane builds
     the figure as written and hands nothing back over it, having no server to measure;
     the figure is looked at again in the live proof after this step, against a real
     server's answers.
   - The setting gains the other names by which the server may report the model.
   - See fail first: a confirmed context takes the review, prompt and stated limit
     inside it; a request that would not fit
     it is not sent; a server that answers without a confirmable context refuses the
     start; one that does not answer lets the run start and the review wait
     (dcn-2612280908243988); a keyed server here and a keyless one elsewhere are
     refused; a run that would use the server says at its start that abcd cannot see
     whether it passes requests on.

## Open Questions

_All resolved. The answers are the decisions the intent lists._
