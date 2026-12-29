---
schema_version: 1
id: "iss-2612261236243141"
slug: "a-lab-cannot-share-its-design-mock-ups"
severity: "minor"
category: "future-work-seed"
source: "user-observation"
found_during: "lab"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/lab.md"
remedy: "Have a lab that made mock-ups ask before publishing any of them at a private address, naming that address's limits in the question; unless the person says yes, every file stays local; treat a project abcd cannot classify (today, every one) as sensitive, and offer a sensitive project no sharing until planning has said how it is recognised and whether it may share"
---

Only someone at the person's computer can see the mock-ups a lab makes. Some are meant for other eyes, and abcd cannot get them there.

The product thinker wants private publication through a single address of abcd's own. A lab with something worth showing may offer it, and the person chooses whether to take the offer. Left alone, nothing is shared and no file leaves the machine.

For now the ruling of 26 December 2026 (dcn-2612261237165810) wants a private address that guesswork cannot find and search engines do not list. A page cannot ensure the second: it can only ask to be excluded, and an engine may disregard that. The ruling also wants set text for whoever reaches that address of abcd's without a share's own address, as on abcdesign.app's front page. This issue proposes besides:

- The person passes the address to whoever they pick.
- Opening a design to everyone takes a further, later act.
- The question offering to share states the limits before the person answers: viewers never sign in; the person cannot see the address being passed on; a hosting company stores the pages; no date is set for the share to end; abcd cannot promise that search engines will leave it out; and no way of taking it down is agreed. It adds that software, such as a chat preview or a mail scanner, may open the address on its own, and that removing a share leaves any saved copy where it is.

A random address only resists guessing. Nobody signs in, so whoever it reaches sees the whole share, including someone a recipient forwarded it to, unknown to the person. It can leak in other ways too:

- Each viewer's browser keeps the address in its history.
- A page that loads material from elsewhere may tell that site the address it was opened at.
- A pasted address also gets opened unasked, by a chat app building a preview or by an email security check.

If one host served every share, a script in any share would run in the same web origin as the others. If that host also bore abcd's name, a page imitating the sign-in request of abcdesign.app's session page would borrow a trusted name. Nothing yet warns a person against writing a share's address into a public record.

## Open for planning

**Hosting.** Under adr-2610091016270711 abcd runs no server, holds no key and, permanently by the product thinker's ruling, hosts no project content. A single address of abcd's own taking any lab's files conflicts with that. The ADR stands. Planning has to settle how such an address can sit with it, and under which account, using what credential, the publishing happens.

**Who.** No ruling says who on a project may share a lab's designs, or who may make them public. iss-2610290730539347 and the draft itd-2610290858115394 already propose that maintainers alone make a private lab public. The person asked on 10 December (iss-2612100805538284) for a third, team-wide visibility for labs and ideas, and a repository setting under which a second team member confirms before a record goes public. All three concern records, and in the December request "public" means published to the forge. Here it means a web page anyone can open. Planning risks confusing the two, and has to say whether either rule covers such a page.

**Sensitive projects.** This too is unruled. adr-2610161400542916 keeps such a project's brief session away from abcdesign.app, and the draft itd-2612090653342817 does likewise for its brief and mock pages; neither decides anything about a lab's share. abcd has no setting that marks a project as sensitive. The nearest is `sessions.live` in `.abcd/config.json`, which records where live brief sessions may run, the local route of that ADR included, but says nothing about sensitivity. The facilitator, on auto, adds a caution that is not a ruling: until planning settles how a sensitive project is recognised and whether it may share or make designs public, it gets no offer, and one that abcd cannot classify is treated as sensitive. abcd can classify none, so for now the offer reaches no project.

**Search engines and ending a share.** What besides the page's request keeps a share unlisted is undecided. Neither an end date nor a take-down is ruled for a lab's share.

## What exists

One trial by hand, outside this repository; abcd ships none of it. It serves static pages. A share holds a sequence of iterations, and each page opens in a mock-up viewer. The viewer has up to two drop-downs, one listing the rounds in which the page appears and one listing the variations within the chosen round; a drop-down with a single entry stays hidden. Where a page has several rounds, they can also be viewed side by side. A control returns to the list. The trial copies the viewer from one design lab's store (lab-261016142621-a46cdaa); it follows the test layout of dcn-2612040756150452. As checked on 26 December 2026, a link leading off the share passes no referrer and no page fetches external content.

The trial's script can also switch off one share, by name, with a command of its own. That stops the share's pages being served and drops its link, while other shares stay up. Copies that people saved are beyond its reach.

Related records, none of which has a lab offer its own output to chosen people at such an address:

- iss-2610180913376757: design rounds, assessed by a person alone.
- itd-2610171228577260 (draft): runs such rounds, and has a colleague invited later to rank on abcdesign.app.
- iss-2610170713227840: a different route, putting a round's mock-ups in the project's own space, reached by team sign-in.
- iss-2610161928115039: later kinds of abcdesign.app session, comparing design mocks among them. A guest joins a session by code (adr-2610091016270711 decision 2), so outside judges could take part.
