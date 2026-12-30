---
schema_version: 1
id: "iss-2612301109114904"
slug: "setup-questions-in-a-terminal-do-not"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "abcd ahoy install in a managed repository, 2026-12-30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_brief.go"
remedy: "Every setup question opens with one plain sentence, readable by itself, saying what will change, who it affects and what happens on a no, with the terms of abcd defined or dropped and each answer carrying its consequence; commands/ahoy.md lets the agent add a plain explanation beside the verbatim question; only asked questions are counted, as step n of m; no path or hash stands in a question; the plan list is in plain words and names one command or answer that changes each default; empty Now and Change later lines are dropped; the run ends with each question, the answer given, the files changed and how to undo them; a test reads every setup question in its short form for a missing subject and for paths; drawn in the look of itd-2612141509467149 as itd-2612141858405723 carries it to abcd ahoy install, with adr-2610241101463288 amended; accepted when someone who has never used abcd can say, for each question, what will change in their project before they answer it"
deferred_after: v0.19.3
deferral_reason: "The product thinker asked for this to be recorded first and not repaired yet. The repair touches every setup question and changes the ruling in adr-2610241101463288, which does not fit before this cut; it is the first work after it, together with the draft itd-2612141858405723. What holds until then, as seen in a terminal: ? shows the whole question (tried on the plan screen and on the commit identity move); the approvals and that move start on no and the plan on cancel, so Enter alone changes nothing at those. This does not hold at every question: the release badge, build badge, licence and links questions start on on, so Enter there chooses to write the part."
---

The questions of abcd ahoy install cannot be understood from what is on screen, so an answer to one is not informed consent.

The person who ran it, upgrading a managed repository to v0.19.3 through the agent host and then in a terminal, found the questions so confusing that they did not know what they were answering, and asks for them to be cleaned up on the basis of the newest command-line screen work. What follows was checked against the code, which is the same on v0.19.3 and main, and the terminal behaviour was repeated in throwaway repositories.

1. Lost subject. A terminal shows each question as one line: BriefQuestion (internal/core/ahoy/setup_brief.go) drops the material, and briefAsk keeps only the closing question, which for an approval of several sentences is the last one. The move of a stored commit identity (stepIdentityMigrate in identity_establish.go) is asked as moving "it" to the person's own machine and out of the repository: that "it" is the commit identity, and that the stored copy tells every other contributor to commit as that person, are both gone (where the stored file also declares a production mode the question is asked whole). The drain rule offer asks to add "this rule" with no rule in view, and the repository routing offer starts "Also write it to" with no table named. The approvals of each kind of change, asked after Customise, point at a list "on the plan", which the plan screen gives only as counts unless ? was pressed there. The question on removing a tool's conventions file drops the reason (it only repeats AGENTS.md), and "Where may sessions run?" does not say which sessions.

2. Terms of abcd with no word on what changes for the owner: "delegated steps" and "routes" (the repository routing offer), "drain" (the drain rule offer), "live brief session" and "the forge" (the README badge questions). The full routing offer for the repository opens "The same table can also be committed with this repository", and no table has been shown: the machine offer, where it is asked at all, gives only counts of agents per tier.

3. Paths and hashes. The identity move names, inside the question, the record for this repository on the person's machine: a long path whose file name is the root commit hash. The repository routing, status line, shell settings and download questions carry paths too, and the lineage question carries a short commit hash.

4. Answers without consequences. BriefQuestion empties the meaning of every option and of deciding later, so the person sees "Yes, make the change", "No, leave it" and "Decide later" (or bare values such as agents_md and skip) and has to press ? to learn what each does.

5. Noise. The full form of every approval, and the same question written for an answers file, ends "Now: not applicable" and "Change later: not applicable".

6. Numbering. The answers the plan takes by itself are recorded as though asked (DefaultRecorder) and each one advances the count (internal/surface/cli/setup_interview.go). The person saw question 1 followed by question 4; a repeat showed 1, then 9, 10, 14 and 15.

7. No account of what was answered. An answered question is erased, leaving its chip and the answer's label, as in "Setup Q4: Yes, make the change". The closing report lists what was written but no question or answer, and no way to undo; the answers go to a file whose name is printed.

8. The plan list (setup_plan.go) speaks in terms internal to abcd ("abcd's strict baseline" for what the drain fixes alone, "a tool's file that only repeats AGENTS.md"), and some of its ways to change a default are no command: a folder of decision records for the drain rule, and for the conventions file "remove it yourself, or choose customise", the latter being an answer to the plan question.

9. The plan's one sentence reads "asks you 1 question, one each. Answer ? to see every item." when there is one. The agent host is told to relay it unchanged, though there the way to send ? is to type it into the question tool's free-text row, which the question does not say.

10. commands/ahoy.md has the agent quote each question exactly as the install writes it and, for a value question, never describe an answer in its own words, so it has no allowed way to explain one.

Reported and not reproduced: how the questions look in the agent host's question tool. No host session was run; what is said of the host above rests on commands/ahoy.md.

One line with the rest behind ? is what adr-2610241101463288 and itd-2610240823055889 ruled, so showing each answer's consequence changes that ruling, and the fix has to record the change.

The look approved for the experiment screens (itd-2612141509467149), which the draft itd-2612141858405723 carries to abcd ahoy install, covers look and keys; this issue covers the words and the counting.

Three defects found with it have their own records: iss-2612301119044112 (the plan and the result disagree), iss-2612301119066587 (the README parts damage an existing README) and iss-2612301119086027 (moving the commit identity leaves instructions that name the removed file). Related: iss-2610121541515477 (setup questions in a terminal, 12 October) and iss-2610071529246095 (the question on what a repository releases).

## Deferral 2026-12-30

Deferred past v0.19.3: The product thinker asked for this to be recorded first and not repaired yet. The repair touches every setup question and changes the ruling in adr-2610241101463288, which does not fit before this cut; it is the first work after it, together with the draft itd-2612141858405723. What holds until then, as seen in a terminal: ? shows the whole question (tried on the plan screen and on the commit identity move); the approvals and that move start on no and the plan on cancel, so Enter alone changes nothing at those. This does not hold at every question: the release badge, build badge, licence and links questions start on on, so Enter there chooses to write the part.
