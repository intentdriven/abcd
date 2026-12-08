---
id: dcn-2612050158438591
slug: abcd-id-edit-opens-the-record-s-file-in
date: 2026-12-05
---
2026-12-05 — abcd <id> --edit opens the record's file in one of two ways. With a terminal of its own (stdin and stdout both terminals) it runs $VISUAL, else $EDITOR, in place through sh, the path passed as a positional argument. Without one it hands the file to the system's own text-file handler: open -t on macOS, xdg-open on Linux with a display; that path runs nothing taken from the environment and writes no file, and anywhere else --edit exits 2 and opens nothing. Grounds: the edit stays in the person's own terminal or their system's own file handler. To reverse: restore the hand-off that opened a new Terminal window running the editor.
