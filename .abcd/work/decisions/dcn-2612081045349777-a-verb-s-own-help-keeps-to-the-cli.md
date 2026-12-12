---
id: dcn-2612081045349777
slug: a-verb-s-own-help-keeps-to-the-cli
date: 2026-12-08
on_auto: true
---
2026-12-08 — A verb's own --help keeps to the CLI output style within 80 columns, not the summaries' 52, since a flag name such as --accept-config-change leaves too little room at 52; its flag phrases are derived from each flag's usage, the first clause, rather than written by hand for several hundred flags; and the long text it leaves out (the whole sentence, the long help and each flag's whole help) moves to abcd explain <path>, each flag's help on its own facts line so the 40-line bound on the facts holds, and the long help after them under About:
