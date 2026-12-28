# CLI reference

The full command reference lives in [`commands.md`](commands.md): every
user-facing `abcd` command with its sentence, usage line, and flags. The
sentence says what the command does, what it writes, and when it refuses.
`abcd explain <command>` prints it, as does the `abcd --help --agent` list for
the commands it names. A command's own `--help` opens with a short phrase
instead.

That page is generated from the Cobra command tree in `internal/surface/cli`, so
it always matches the binary. A drift test regenerates the tree on every `go test`
run and fails the build whenever the committed page and the tree disagree, so the
reference stays in step with the code.

To refresh the page after changing a command, run:

```bash
go generate ./internal/surface/cli
```

For interactive help, the binary also documents itself: `abcd <verb> --help`
(e.g. `abcd disembark --help`) gives any verb's usage and a short phrase per
flag, `abcd explain <verb>` its whole sentence, each flag's whole help and its
long help, and `abcd --help` lists the
verbs a person types, each with a short phrase. The verbs agents and hosts call,
such as `abcd peers`, `abcd history` and `abcd lint`, are left off that list to
keep it short; `abcd --help --agent` lists them as well, each naming the command
page to read next, and gives every verb its whole sentence. Every one of them is in [`commands.md`](commands.md) either way.
