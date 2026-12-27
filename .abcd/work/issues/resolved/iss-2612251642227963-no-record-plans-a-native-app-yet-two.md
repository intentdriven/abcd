---
schema_version: 1
id: "iss-2612251642227963"
slug: "no-record-plans-a-native-app-yet-two"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/planned/itd-2611150636498012-the-autonomous-run-gets-a-refreshed.md"
remedy: "Ask the product thinker whether the interrupt is enough where a drive reads no key, given their ruling of 2 December that the plain look keeps the keys and the amendment of 11 December that took them away, or what else gives an accessible stop (keys in the plain look again, or a web control, which needs a new dashboard write that adr-2610032150581128 and D30 do not allow today); record the answer in decision 5 of itd-2611150636498012; then bring that intent's press release and scope lines, spc-2612111607105776 and the native-app question and lines of itd-2612161516090811 into line with dcn-2612251401449816."
resolution: "Settled on 2026-12-26: the product thinker wants a halt button on the web page, to be built in time, and plain output keeps only the interrupt meanwhile (dcn-2612260937165533). Decision 5 of itd-2611150636498012 holds the ruling. That intent, spc-2612111607105776 and itd-2612161516090811 no longer treat a native app as an aim, as dcn-2612251401449816 requires, and the draft itd-2610040740122709 asks for the button."
impact: internal
resolved_by:
  commit: "b2a5f5c3be63c110a99409fd1900971acaa061cf"
---

No record plans a native app, yet records still assume one. The product thinker ruled on 2026-12-25 that abcd records no aim to have one: work goes to the web first, and the matter is raised again if the web proves to lack something (dcn-2612251401449816).

The draft itd-2612161516090811 still lists the native app under its open questions, asking whether one should be filed. That question now has an answer. Its press release and scope also name a native app beside the web interface as a home for guided setup.

In the planned intent itd-2611150636498012, decision 5 as given on 25 November made the future native app the accessible way to set a stop on a drive, with nothing extra built in the terminal. Later rulings changed the second half. On 2 December the product thinker ruled that a high-contrast look and a plain look that keeps the keys are both built in the terminal (dcn-2612022147121907). An amendment of 11 December then left the plain look reading no key. So the people who need plain output, a screen reader user among them, are again left with the interrupt: one stops the drive after the lane in hand and a second stops it now. They are not shown the stop question, cannot take back a stop before the lane ends and have no yours view.

The same intent's press release and scope lines still describe a headless mode for a native app to connect to, and its spec spc-2612111607105776 names the app as the sender of stops. That mode is not built: the spec is open with all three steps to do, and abcd drain has no flag for it. As specified, only the program that starts a drive could reach it. No record gives the dashboard a way to stop a drive, and adding one would be a new write, which adr-2610032150581128 and the dashboard spec's D30 do not allow today.
