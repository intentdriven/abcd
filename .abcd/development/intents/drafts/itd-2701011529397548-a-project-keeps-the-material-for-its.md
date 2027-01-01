---
id: itd-2701011529397548
slug: a-project-keeps-the-material-for-its
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-102]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-140, itd-2609061543533170, itd-2610091010348892, itd-2611011151475128]
related_issues: [iss-2701011921493150]
---

# A project keeps its landing-page material in one standard form

## Press Release

> A project keeps the material for its landing page in one standard form. Ask your agent for a landing page, and abcd takes you through what a page needs: the words that describe the project, a few settings, a logo and a recording where you have them, and the one line your forge shows as the repository's description. It proposes an answer from what your repository already says, and leaves out whatever it cannot fill honestly. The words, the settings and the files are kept in your repository and are yours. The description is no file: abcd gives you the line, and you set it at the forge yourself. A website that reads this form can build a page from it, while abcd itself builds and publishes none. So treat what you put there as public: what you merge, now or in any later change, may appear on such a page. A project that never asks is never told about it. "I asked for a landing page and got a handful of questions instead of a week spent guessing at file names," said Iris, a product lead. "When we renamed our release files, the preview of the next release pointed at the part of the page material that had gone wrong."

## Why This Matters

_Written by the agent on 2027-01-01 from a report filed to abcd's inbox (rpt-2612302028158067) and the product thinker's answers that day, restated; the planning interview confirms or rewrites it._

Several projects, abcd among them, now have landing pages that a website builds from files in each repository (abcd's is https://intentdriven.sh/abcd/; the product thinker's answer on 2026-10-14 was to take this page down, and on 2026-12-31 they agreed to putting abcd's own files for it on the default branch, so whether the earlier answer still holds is among the Open Questions). Each was set up by hand, and each time the same questions came up again: what goes where, under which name, within which limit. Without a standard, four things go wrong:

- The rules for these files are not kept with the project, so nobody working in it can test a file before merging it. Small rules are easy to miss: a status word has to stand alone in the repository's description, and nothing in the project says so.
- A recording goes out of date unnoticed. Even abcd's own has the version it shows written only in the message of the commit that added it.
- A release that changes an install command or renames a released file leaves the page material describing the one before.
- Any other website would have to work out the whole form again.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## What's In Scope

The material, called the kit below, as it stands on 2027-01-01:

- **Words in the README**, each section between a pair of comments, `<!-- web:NAME -->` and `<!-- /web:NAME -->`. Every project has `tagline` and `intro`. The install sections vary with the project and are taken from `install`, `open`, `client`, `marketplace` and `plugin`.
- **A settings file**, `.github/landing-page.json`: `highlight` (one feature, 30 characters at most), `color` (dark enough to carry white text), `background` (the colours behind the recording), `footer` (up to six labelled entries, each a file or folder of the repository, or a section of a Markdown file in it), `downloads` (for an app, which released file suits which system) and `alternatives` (open source tools, nine at most, each with a name, a link, a reason of 160 characters at most and, in a field named `github`, that tool's repository written as `owner/name`).
- **A folder of finished files**, `.github/landing-page/`: `logo.png` or `logo.svg`, `logo-dark.png`, `demo.mp4` and `poster.jpg`. abcd's own folder and settings file on its default branch are a working example.
- **The description the forge holds for the repository**: one line, with the status standing alone as `EXPERIMENTAL.`, `ALPHA.` or `BETA.`, and the page's address. It is not a file of the repository. Setup words it and the person sets it; abcd changes nothing at the forge.

A project keeps words, settings and finished files. The scripts and tools that make a video or a picture stay with the website, so the project is asked for none of them; what it does say is which version a recording shows. A figure may carry a caption and never has to.

The form also sets bounds, and abcd's checks refuse a kit that breaks one. Whether or not a kit has passed them, each value in it is untrusted input to whoever reads it, abcd and a website alike.

- **Links.** A link, in the settings file or in a README section, is a plain `https` address and no other kind. Such an address has the `https` scheme and a host name, and may go on to a path, a query and a section. It has no user name, password or port. _The agent's proposal, not yet confirmed._
- **Colours.** Every colour in the settings file, `color` and each entry of `background`, is written one way: `#` followed by six hexadecimal digits. Any other value is refused.
- **Shaped values.** `github` is an owner and a name joined by a single `/`, each made of letters, digits, hyphens, underscores and full stops, and neither of full stops alone. `downloads` groups labels by system, and each label gives the file name of one released file, with no folder and no address. A name can carry `{version}` at any point in it. The tag of a release, `v1.2.3` for instance, takes its place there, so that an entry such as `notes-{version}.zip` stays right from one release to the next. With the tag filled in, the name holds only letters, digits, dots, hyphens, underscores and plus signs, and begins with a letter or a digit. A value in another shape is refused. _Which characters a file name may hold, and that letters and digits here and in `github` mean `A` to `Z`, in either case, and `0` to `9`, are the agent's proposal, not yet confirmed._
- **Free text.** `highlight`, a footer label, a download's label or system name, and an alternative's name and reason are plain text, shown as it stands. A line break or a control character in one is refused. Markup has no meaning there, so a reader shows it as the characters written. _The agent's proposal, not yet confirmed._
- **Paths.** A path is relative and ends inside the repository. Neither a part of the kit nor anything it names reaches outside the repository, whether by path or by symbolic link.
- **Footer entries.** An entry names a file or folder of the repository. The path of a Markdown file may be followed by `#` and one of its sections, as in `README.md#security`. The bound on paths, and the need to exist, apply to what stands before the `#`; nothing looks for the section. _That the section is not looked for is the agent's proposal, not yet confirmed._
- **README sections.** `intro` is one paragraph. Each install section (`install`, `open`, `client`, `marketplace` and `plugin`) is a code fence holding one line, with nothing else beside it but comments. Every section is Markdown and holds no picture, whether written as Markdown or as HTML: pictures belong in the folder, so showing a section loads nothing from anywhere. The only HTML they hold is comments and the elements `p`, `br`, `strong`, `em` and `code`, without attributes.
- **An SVG logo.** The form lists the drawing elements and attributes that `logo.svg` may use, a short list, and an SVG using any other is refused. The bound reaches attribute values too: an address in one, written as a link or inside `url()`, points within the same file, at one of its own parts or at a raster picture written out there, and an SVG pointing anywhere else is refused. abcd already limits an SVG it inlines into a page in both respects (`internal/core/site/assets.go`), which is the precedent. A PNG logo needs no list of this kind.

What abcd does with the kit: it sets it up with the person when asked and, from then on in that project only, checks it with `abcd lint`. At a release preview it lists the parts that no longer match the repository, compares the file names in `downloads` with the files being released, and states which version the recording shows.

## What's Out of Scope

- Building, hosting or publishing a page. abcd promises no project a page on any website, and most of the projects abcd manages will have none on intentdriven.sh.
- Making the logo, the recording or the poster, and drawing a figure.
- When and how a website picks the material up, and who approves it there.
- The site abcd itself builds (`abcd site`).

## The default

_The agent's proposal, not yet confirmed._

abcd proposes, and the person accepts, changes or declines. A proposal comes only from what the repository already holds, and a part with no source is left out, as the site abcd builds renders a part only where the repository holds it (the brief's site chapter; itd-140 rule 1).

- **Tagline and intro.** abcd already records an identity block for a project (itd-102): a title and a tagline, which it requires, and where given a name, descriptor, purpose, pitch and listing. Where there is a block, its tagline is the proposal for `tagline`, and `intro` is proposed from the README's opening paragraph, or from the purpose and pitch. The check that holds other public texts to the block should hold these too, so the tagline does not gain a second wording.
- **No tagline.** With no identity block, abcd asks for one line and offers to record it there. It composes none from the repository's name.
- **No logo.** The logo files are left out. abcd draws none, and how a page shows a project without one is the website's business.
- **No recording.** The film and the poster are both left out, and no recording version is asked for.
- **Install sections.** Marked around each install command the README already has in the form above; none is invented.
- **Settings.** A colour that meets the contrast limit, footer entries only for files that exist, no highlight or alternative the person did not supply, and `downloads` only where releases carry files for people to download.
- **Forge description.** A line built on the tagline, with a status word standing alone where the person names one and the page's address where they have one. abcd shows it for the person to set.

## Found by asking

The kit is off until a project takes it, and it is not offered. abcd already has two ways of matching what a person asks to what an agent loads, and neither needs the project to have taken anything:

- The host picks a command page by its `description:`, which may carry one clause opening "Use when"; the `ahoy` and `library` pages carry one today.
- The rules loader injects a domain's rules when a prompt matches that domain's recall keywords or aliases.

Both answer a request, so the kit needs no third way. Planning has two things to watch. abcd already uses "landing" for merging a branch (`abcd land`, `abcd landings`), so a match on that word alone would answer the wrong requests. And a command's description is in front of the agent in every project, which stays short of an offer only while the agent says nothing until asked.

## Beside the site abcd builds

- Under itd-2609061543533170, abcd sets up and builds a site for a managed repository, landing page included, and under itd-2610091010348892 an opted-in project's record is published on its own GitHub Pages. There abcd renders the pages. Here abcd renders nothing: it keeps material that a website elsewhere reads. The kit changes no page, workflow or setting of that site, and a project may have either, both or neither. Switching the project site on still writes no file for a website, as itd-2610091010348892 promises.
- itd-140 divides the site into a generic record side and a composed side that a repository opts into. The kit is off by default in the same spirit, and the record pages read none of its files.
- iss-2610262043369188 records that itd-140 calls the built site's landing page opt-in while itd-2609061543533170 always renders it. That concerns the front page of the site abcd builds. This intent neither settles it nor relies on it.

## Decisions

- 2027-01-01: the product thinker ruled that the idea is wanted in abcd and is written down now; no order to build it has been given.
- 2027-01-01: the product thinker ruled that every managed repository can have it, starting from a sensible default that abcd proposes.
- 2027-01-01: the product thinker ruled that what a project gets from using it is a standard record of this material. The intent promises no page on any website.
- 2027-01-01: the product thinker ruled that it is off by default: until a project takes it up, setup, lint, releases and the status board all stay silent about it.
- 2027-01-01: the product thinker ruled that the way in is a request to an agent for a page of this sort, which the agent answers by guiding the person, and that nobody is offered it who has not asked.
## Acceptance Criteria

_Seeded by the agent on 2027-01-01 from the report and the product thinker's answers; not yet confirmed._

- Given a managed repository that has not taken the kit, when setup, lint, a release preview or cut, or the status board runs, then none of them mentions it.
- Given such a repository, when the person asks an agent for a landing page, then the agent finds the kit and leads them through it; and when they ask for nothing of that kind, then the agent does not raise it.
- Given a person being led through, when parts are missing, then abcd asks for them one at a time, each with its proposal, writes the README sections, the settings file and the folder from the answers, and sends nothing anywhere.
- Given the same walk-through, when it ends, then abcd has shown the line to set as the repository's description, has changed nothing at the forge, and has said that a website reading the repository may publish the words, the settings and the files once they are merged, and every change to them merged afterwards.
- Given a project with no logo, no recording or no tagline, when the kit is set up, then a missing logo or recording is left out rather than made, and the tagline is taken from the identity block or asked for, never composed.
- Given a project that has taken the kit, when `abcd lint` runs, then an unknown field, an over-long value, a colour too light, a footer entry whose file or folder does not exist and a wrong file type or size are each reported with the field and the limit.
- Given a footer entry that names a section of a Markdown file, such as `README.md#security`, when `abcd lint` runs, then it passes where the file is there and is reported as missing where the file is not.
- Given a project that has taken the kit with an `intro` of more than one paragraph, or an install section that is anything other than a code fence holding one line, comments aside, when `abcd lint` runs, then each is reported as an error that names the section and the limit.
- Given a project that has taken the kit with a line break or a control character in `highlight`, a footer label, a download's label or system name, or an alternative's name or reason, when `abcd lint` runs, then it is reported as an error that names the field; markup in such a value is accepted as ordinary characters.
- Given a project that has taken the kit with a link that is not a plain `https` address, one with a user name, a password or a port among them, a path or symbolic link ending outside the repository, a picture or HTML in a README section beyond what the bounds allow, or an SVG logo using an element or attribute off the form's list or holding an address that leads out of the file, when `abcd lint` runs, then each is reported as an error that names where it is, and nothing outside the repository is read.
- Given a project that has taken the kit with a colour not written as `#` and six hexadecimal digits, or a `github` or `downloads` value that does not have its stated shape, a download's file name being judged with `{version}` filled in, when `abcd lint` runs, then each is reported as an error that names the field and the form it takes.
- Given a kit with file names in `downloads`, when a release is previewed, then abcd puts that release's tag in place of `{version}`, compares each name with the files being released, and lists a name that matches none of them as out of date, with its label.
- Given a release that changes an install command or the name of a released file, when it is previewed, then abcd lists as out of date the parts of the kit that state a fact the repository no longer bears out, and no others.
- Given a kit that names the version its recording shows, when a release is previewed, then the preview states that version next to the one about to be released and leaves the judgement to the person: a difference between the two does not by itself mark the recording as out of date.
- Given a recording added to the kit, when the kit is checked, then it names the version the recording shows, and no script or steps for making it are asked for.
- Given a figure whose facts the project declares, when a file, document or sample that proves one of them changes, then the figure is marked for review, with or without a caption.
- Given the kit in a repository on any host, when a website other than the first reads it, then nothing in it needs a particular website, organisation or host to be understood.
- Given a project that has taken the kit and a forge description with the status word inside a sentence, when the kit is checked, then abcd says so and gives the wording that works.

## Open Questions

- **abcd's own page, for the product thinker.** Does their answer of 2026-10-14, that https://intentdriven.sh/abcd/ be removed (recorded under Decisions in itd-2610091010348892), still hold? On 2026-12-31 they agreed to putting abcd's own files for that page on the default branch, where they are (`.github/landing-page.json` and `.github/landing-page/`), and they have not been asked whether the earlier answer is withdrawn. The same entry also limits a page to what the public repository holds, and whether that limit reaches this page belongs to this question. Hangs on it: whether abcd keeps a page at that address, and what it may show. Nothing the kit needs in a managed repository waits on the answer.
- **The headline.** Whether it is part of the kit; today a website writes it. Hangs on it: whether two websites show the same headline, and whether the identity block's name and descriptor supply the proposal.
- **The install steps.** Whether the wording that walks a visitor through installing is part of the kit; today a website writes it. The kit's README sections hold the commands, and neither they nor the settings file has a place for the steps around them, so this waits with the headline and is put neither in nor out. Hangs on it: whether a project can word its own steps, whether two websites show the same ones, and whether a release preview can report a step as out of date.
- **The sharing picture.** Whether the kit holds the image that goes along with a shared link to the page; today the website keeps it. Hangs on it: whether a project can choose it, whether the folder gains a fixed name for it, and which size limit lint holds it to.
- **The figure.** Whether a "How it works" figure is data (steps, labels, facts) that a website draws, or a finished drawing kept in the folder. Hangs on it: the criterion about proven facts needs data, and a drawing carries none. So does the place a caption is written, since neither the README sections nor the settings file has one for a figure or its caption.
- **Who owns a README section.** For a section that the render of itd-2611011151475128 reaches, whether the kit's setup writes it, that render does, or the person does. Hangs on it: whether one overwrites or repeats the other, where the markers sit around a generated block, and whether setup may write `tagline` and `intro` at all once they come from the brief.
- **The missing values.** No contrast value for `color`, no largest size for the logos, the recording or the poster, and no list for an SVG logo is written yet. Hangs on it: the lint criteria on colour, size and SVG content cannot be tested until they are.
- **One schema.** Whether abcd publishes the form and its checks as one schema. Hangs on it: whether abcd's lint and a website can come to disagree, whose limits lint reports, and how a change of form reaches projects already using it.
- **A page kept private until the first release.** How the kit says so. Hangs on it: whether a website may publish before there is a release to take a version and file sizes from.
- **What marks a project as having taken it.** The settings file being there, or a switch in abcd's own settings, as itd-140 declares its opt-in in `.abcd/site.json`. Hangs on it: whether projects already set up by hand are checked without doing anything, whether a stray file turns the checks on, and how a project stops.
- **The command and its name.** Which command page carries the setup, an existing one or a new one. Hangs on it: what the agent matches, and how the kit is told apart from `abcd site` and from the landing of a branch.
- **The recording's version.** The settings file has no field for it. Hangs on it: both criteria that name a recording's version.
- **One home for a picture.** abcd's folder holds byte copies of the logos under `docs/assets/img/`. Either the kit holds copies or it points at the project's own files. Hangs on it: whether a changed logo is caught, and whether a website can rely on one fixed folder. iss-2610150529485165 carries a ruling that pictures chosen for the site abcd builds are not stored in a folder written for a website; confirm that it does not reach this folder.
- **Names that belong to one host.** The folder sits under `.github/`, and an alternative's repository sits in a field named `github` that holds `owner/name`. Hangs on it: the criterion that nothing needs a particular host, how an alternative kept on another host is named, and the files projects already keep under these names, which another choice would move.
- **The forge description.** It is not a file in the repository, and reading it is a network call to a particular forge. Hangs on it: whether its check is part of the kit on every host, or only where abcd can read it.

## Typed Links

- **builds on `itd-102`** (the identity block): the source of the proposed tagline.
- Neighbours, none of them superseded, reversed, duplicated or refined: itd-2610031348087517 and itd-2610031651058674 keep and check README parts that abcd writes, while the kit marks sections for a website to read.
- **Meets the rulings on README prose:** dcn-2611011248594647 and dcn-2611011551216958, which itd-2611011151475128 carries out. The first holds that documentation keeps no prose of its own, and binds section by section as abcd comes to render it. The second has install sections rendered from the repository's facts now, sections sourced from the brief compulsory once the brief has an editing surface, and the text the README opens with written by the product thinker. Both reach the kit. `tagline` and `intro` are opening text with a source in the brief. `install`, `open`, `client`, `marketplace` and `plugin` hold install commands, which are facts about the release and not the person's own words. Who owns such a section is an open question above, and this intent asks nothing of that one.
- iss-2608220150157506 holds that a README template is offered and never imposed. One half is shared: nothing is imposed or written unasked. The other is not: its remedy has abcd put the template forward during scaffolding, and this kit is put to nobody who has not asked.
- **Meets an entry of itd-2610091010348892:** under Decisions, 2026-10-14, the product thinker's answer was that the page at https://intentdriven.sh/abcd/, where abcd's landing page is today, be removed. On 2026-12-31 they agreed to putting abcd's own files for that page on the default branch. This draft claims no ruling between the two; the first of the Open Questions asks it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
