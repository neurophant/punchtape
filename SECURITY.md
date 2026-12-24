# Security policy

punchtape is a machine an agent runs: it takes documents, runs the
commands they carry and journals what happened. This page says which
versions get fixes, how to report a weakness, and what the machine
assumes about the tree it works in.

## Supported versions

| Version | Fixes |
|---|---|
| `0.7.x` | The latest patch |

A fix lands on `main` and in the next patch release.

## Report a vulnerability

Email the maintainer at **hey@neurophant.tech**. Please do not open an issue for it.

Say what you found, the version or the commit it stands on, and how to reproduce it — a document, a tree, a command. Every report is read and answered.

What counts:

- A document makes the machine run a command outside its discipline: with more than `PATH`, `HOME` and the pins of the zone's environment, without a deadline, or alive after the run that started it.
- A changed stream or a damaged journal passes for an intact one — a rewritten past line, a forged record, a torn tail read as whole.
- A path of a claim, an exclusion or the universe reaches outside the tree, or a file the machine writes itself lands outside the zone.
- Two runs write one zone at once.
- The machine writes into an `AGENTS.md` outside its own marked block, or guesses where damaged markers are.
- A file the machine creates can be read by another account: every such file carries the owner-only permission.
- The installer accepts a binary whose checksum does not match the one published beside it, with verification on.

What does not: the machine runs the commands the rows of a zone carry, as `make` runs a Makefile — a tree with a zone in it is code, run only by one who trusts it. A row that prints a secret writes it into the local journal: the journal is a record of the run, created for the account of the run alone, and what a command prints is the command's own.

## The threat model

| Threat | Protection |
|---|---|
| A command that never ends | Every command has a deadline, 300 s unless `PUNCHTAPE_ROW_TIMEOUT` names other whole seconds; whatever it left alive dies with its process group |
| A command that inherits more than it should | Commands see `PATH`, `HOME` and the pins of the zone's environment, nothing else |
| Two launches on one zone | Every pass stands behind the zone's own lock — kernel-released, so the death of the holder frees it |
| A reader meets a half-written page | Every whole-file write is a temporary file, synced and renamed over the target |
| A changed past of the stream | The chain recomputes over the bytes on every run: a touched past line is zone damage, and the machine exits 1 |
| A journal without a birth, or torn | Refused by name; a torn tail is quarantined while the intact records load |
| A zone born by another version of the machine | Refused: archive it and start fresh |
| A path that escapes the tree | A claim, an exclusion and a universe line are read as root-relative paths alone — `/etc/passwd`, `../neighbor/file`, `a//b`, `a/./b` are refused before anything else in the zone is touched |
| A document the format did not mean | One YAML document: anchors, aliases, tags, merge keys, duplicate keys, unknown fields and tabs in indentation are refused naming the line; the inbox is bounded at 512 KiB, every list at 64 entries, a behavior at 32 claims and 16 rows |
| The machine's block in `AGENTS.md` | Written only between its own markers; damaged markers are refused, never guessed |
| An execution's output that is not text | Sent whole to the object store; the record keeps the digest and the address, and the journal stays readable |
| Another account on the host | A file the machine creates carries the owner-only permission; a directory it creates lets group and others read and enter |
| A vulnerability in the toolchain or in the one dependency | `govulncheck` runs in `make check`; the dependency's license is one of the allowed, as the report of `make licenses` says |
| A corrupted download | `get-punchtape.sh` verifies the binary against the checksum published beside it and stops on a mismatch; `PUNCHTAPE_NO_VERIFY=1` skips the check, at the caller's risk |

## What the machine never does

It opens no connection. Of itself it writes only inside the zone; a
row's command writes where the command says, with the rights of the
caller. It takes no arguments: a call with arguments is refused, and
`--version` answers before any state is read. `--verify` is the human's
own check: it re-runs every row of the standing corpus and writes
nothing.

## Use

Run punchtape only in a tree you trust: the rows of its zone are
commands, and the machine runs them with your rights.
