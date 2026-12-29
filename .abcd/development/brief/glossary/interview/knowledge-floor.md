---
term: knowledge-floor
bounded_context: interview
definition: What each of the two people abcd addresses is assumed to know, the measure an explanation in an abcd interview is held to, as against the register, which sets only its tone.
aliases: ["knowledge floor", "floor"]
forbidden_synonyms: ["reading level", "audience level"]
status: stable
introduced_in: itd-201
starts_when: null
ends_when: null
not_to_be_confused_with: [core/persona, core/record-families]
versions: null
---
<!-- Adapted from mattpocock/skills (MIT). See README Acknowledgements. -->

# knowledge-floor

The register sets the tone; the **knowledge floor** is what an explanation is measured against.
The asking rules every abcd interview follows (the GRILL rule domain) point here in one line,
and this page states the floor in full.

The [product thinker](../core/product-thinker.md) knows the product, its users, what done looks
like, and the ordinary vocabulary of using software: a file, a folder, a name, a version, an
account, a link, a permission someone grants. They are not assumed to know version control (a
checkout, a branch, a merge, a commit, a worktree, a repository, a pull request, a rebase, git,
a push, the origin, a diff), a shell, file ownership and permission bits, continuous integration
or a merge queue, a hook, an environment variable, a checksum, a symbolic link, a security
advisory, a draft advisory, a private advisory, an advisory text, a quality gate, a release gate,
a merge gate, a build gate, a build queue, a job queue, a test queue, or the record ids.

The [technical facilitator](../core/technical-facilitator.md) knows all of that as well, so
explaining it to them is padding, and leaving the ids out of their answer withholds the handle
they act on.

A concept below the product thinker's floor that cannot be avoided is introduced in one sentence
in product terms before it is used, without naming the tool that implements it: a lock is one
person holding the pen, a checksum is a fingerprint saying two copies are identical. A question
that fails this is rewritten, not annotated.

## Words below the product thinker's floor

The words the paragraph on the product thinker names, one to a row, each in the singular, with
the other ways it is written and the plain words to use instead. The other written forms are the
same word to a reader who knows it, its past tense, a clipping or a negation (merged, a repo,
uncommitted), so a sentence introducing the word introduces them; a negation carries its own
plain words, in brackets after it. A short form is an initialism or a coinage (CI, a PR, a
symlink), which a reader does not link to the word unless told, so it is introduced on its own,
or named in the sentence introducing the word. abcd's question check refuses each one in a
question to the product thinker, joined to another word by a hyphen ("auto-merge",
"pre-commit") included, unless the question introduces it in one sentence before its first use.
The check holds the same list (`internal/core/question/floor.go`), and a test holds the two
equal: a word is added to or taken from both, and from the paragraph, in one change.

A gate, a queue and an advisory are on the list only in their two-word forms: each word alone is
ordinary English. The check also refuses a code name in a question to the product thinker: a
snake_case word, a camelCase word with at least two inner capitals, a name written as a call, or
a source path. A product's name (iPhone, macOS, GitHub), a file name a common camera or
phone writes, without its ending (IMG_4032), a web address, a file that is not source
(report.pdf) and words in quotation marks pass. A bracket run straight on after a word that
opens small and has a capital inside makes a call of it, unless the word opens on i or e and
then a capital (iPad, eBay).

| Word | Also written | Short form | Plain words |
|---|---|---|---|
| version control | none | none | the kept history of every change |
| checkout | none | none | the project's folder of work |
| branch | none | none | a separate line of work |
| merge | merged, merging, unmerged (not yet added to the project) | none | adding finished work to the project |
| commit | committed, committing, uncommitted (not yet saved) | none | a saved change |
| worktree | none | none | a second folder of the project's work |
| repository | repo | none | the project's files and their history |
| pull request | none | PR | a request to add finished work |
| rebase | rebased, rebasing | none | moving work onto the newest version |
| git | none | none | the program that keeps the project's history |
| push | pushed, pushing | none | sending saved changes to the shared copy |
| origin | none | none | the shared copy of the project |
| diff | none | none | the lines a change alters |
| shell | none | none | the window where commands are typed |
| file ownership | none | none | which account a file belongs to |
| permission bit | none | none | who may open or change a file |
| continuous integration | none | CI | the automatic checks |
| merge queue | none | none | the line finished work waits in before it is added |
| hook | none | none | a step that runs by itself at a set moment |
| environment variable | none | none | a setting a program reads when it starts |
| checksum | none | none | a fingerprint saying two copies are identical |
| symbolic link | none | symlink | a file that stands for another file |
| security advisory | none | none | a notice of a safety fault, private or published |
| draft advisory | none | none | a safety notice not yet published |
| private advisory | none | none | a safety notice only its readers see |
| advisory text | none | none | the wording of a safety notice |
| quality gate | none | none | a check that must pass before work moves on |
| release gate | none | none | a check that must pass before a release |
| merge gate | none | none | a check that must pass before work is added |
| build gate | none | none | a check that must pass while the program is built |
| build queue | none | none | the line builds wait in |
| job queue | none | none | the line tasks wait in |
| test queue | none | none | the line test runs wait in |
| record id | none | none | the record's title |

## When to use

Use "knowledge floor" when judging whether an explanation or a question suits the person it is
for: what it may take as known, and what it must introduce first. It is the measure behind the
register, which is how the question sounds.

## When NOT to use

Do not use "reading level" or "audience level": the floor is a list of what is known, not a
grade of prose. Do not use it for a [persona](../core/persona.md), a modelled user archetype in
an intent or a brief; the floor belongs to the two people abcd addresses.

## Examples

- "The question named the checkout, which is below the product thinker's knowledge floor; it
  now reads 'the project's folder of work'."
- "For the technical facilitator the record ids stay in: they are above the floor, and leaving
  them out withholds the handle they act on."

## Related terms

- [record families](../core/record-families.md): the one page that maps the record families and how they relate
- [product thinker](../core/product-thinker.md): the person whose floor most explanations are measured against
- [technical facilitator](../core/technical-facilitator.md): the person who knows the mechanism and the ids
- [session](session.md): the interview in which questions are held to the floor
