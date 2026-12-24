# The Zone — design

## How it is built

The layout is one list of names in one package: the directory's name
and every file's name relative to it. Nothing else in the machine
spells a zone file by hand — a name is always joined from the
directory and the list, which keeps the layout single-sourced.

| Name | Kind | Written by |
|---|---|---|
| `contract.md`, `template.yaml`, `reference.md` | teaching page | the machine, from the canon |
| `demands.md`, `inbox.yaml`, `universe`, `env` | slot | the human or the agent |
| `corpus.yaml`, `state.md`, `report.md`, `trace.md`, `trace-all.md`, `knowledge.md`, `knowledge-all.md`, `holes.md`, `exclusions-proposal.yaml`, `spec/` | image | the machine |
| `journal/`, `journal/objects/`, `cache/tree`, `tmp`, `run.lock` | service | the machine |

### Writing discipline

Every whole-file write of the machine goes through one routine: a
temporary file is created in the target's directory, the bytes are
written and synced to the disk, and the file is renamed over the
target. A temporary file of the operating system is born with the
owner-only permission, and the rename carries it — that is why every
machine-written file reads `0600`. Directories the machine creates
carry `0755`. The journal alone appends, with a sync after the bytes.
A failed whole-file write names its step before the system's own
words — `dir <path>: `, `temp file: ` or `rename to <path>: ` — and
a failed append names none.

The teaching pages are compared byte for byte against the canon at
the end of every run and written only on a difference.

### The path law

One function judges every path the machine reads from a document or a
slot. It refuses, in order: the empty string; a NUL byte anywhere; a
leading slash; a backslash anywhere; and then any segment of the
slash-split path that is empty, `.` or `..`. The one error text is
`path must be relative to the working root`. The law is the whole
defense of the tree: what cannot be spelled cannot point outside it.

### The AGENTS block

The block is the one record the machine writes outside its zone. Its
content is a constant: the opening marker, one paragraph of reading
addresses, the closing marker.

At the end of every run the file's bytes are examined for the two
markers, counted as plain substrings anywhere in the file:

- **No marker at all.** The file (or its absence) is the tree's own.
  The block is written above its text, behind one empty line; the
  text keeps its bytes, loses its empty lines at the end, and ends in
  exactly one newline.
- **Exactly one pair, the opening ahead of the closing.** The text
  that stood above the block and the text that stood below it are
  joined in that order, their empty edge lines go, and the result
  stands behind one empty line under the block.
- **Anything else** — a lone marker, a closing ahead of an opening,
  more than one pair — is damage by hand and refuses the run with one
  line.

When the composed bytes equal the file's bytes, nothing is written.

The same marker count runs once more when the instance opens, to
measure the lines the machine itself holds: from the opening marker's
line through the closing marker's line, plus one when the closing
marker is followed by an empty line. Those ranges are handed to the
coverage arithmetic as lines that count nowhere.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/zone/zone.go` — `Dirname`, the file names, `Path` | the layout's one list of names |
| `internal/domain/zone/zone.go` — `ValidateRel`, `ErrBadPath` | the path law |
| `internal/application/agentsblock.go` — `agentsBlock` | the block's content |
| `internal/application/agentsblock.go` — `findMarkers`, `markers.whole`, `markers.foreign` | the marker count and its three verdicts |
| `internal/application/agentsblock.go` — `ensureAgentsBlock` | the block ensured whole, current and first |
| `internal/application/agentsblock.go` — `machineHeld` | the block's lines as the machine's own ranges |
| `internal/application/agentsblock.go` — `closedText`, `emptyLine` | the file's text as the block's tail wants it |
| `internal/application/machine.go` — `finish` | where the teaching pages refresh and the scratch clears |
| `internal/application/machine.go` — `clearTmp` | the removal of `tmp` |
| `internal/application/tree.go` — `walk`, `vcsMetadataDirs` | the walk skipping every `.punchtape` |
| `internal/infrastructure/fsys/fsys.go` — `WriteAtomic`, `AppendFile`, `writeSyncClose` | the writing discipline |
| `internal/infrastructure/fsys/fsys.go` — `Stat`, `MkdirAll`, `ReadFile`, `ReadDir`, `Remove`, `RemoveAll` | the operating-system binding of the rest of the filesystem port |
| `internal/ports/ports.go` — `FS` | the port every file operation goes through |
