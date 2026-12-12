# The Document — design

## How it is built

### The slot, once per run

A run looks for `inbox.yaml`. When it stands, the run bounds it,
reads it and normalizes it exactly once; the same parsed value then
serves two readers — the question "does this submission lock the
tree?" and the handling of the submission itself. The bound is
measured twice: the file's size is looked at before any byte is read,
and the length of what was read is measured again, so a file that grew
between the two looks cannot slip through.

### Normalization

Normalization is a strict decode followed by a canonical marshal.

The **strict decode** has two layers. The first is a walk of the
file's own text and of its parsed node tree, ahead of the library:
exactly one document; a tab never in indentation; and no anchor, no
alias, no tag and no merge key anywhere in the tree. The second layer
is the library's strict mode: every field must be one the shape
names, and no key may repeat. A library error is cut to its first
line, because the machine's face wants one line per refusal.

Every decode refusal speaks at the slot file's own place under
`law:document`. Measured on the installed machine, one a fault:

```
.punchtape/inbox.yaml: tab in indentation (line 3) (law:document)
.punchtape/inbox.yaml: anchor &w: anchors are refused (law:document)
.punchtape/inbox.yaml: alias *w: aliases are refused (law:document)
.punchtape/inbox.yaml: tag !!str: tags are refused (law:document)
.punchtape/inbox.yaml: merge key <<: merge keys are refused (law:document)
.punchtape/inbox.yaml: exactly one document expected, found 2 (law:document)
.punchtape/inbox.yaml: [2:1] unknown field "colour" (law:document)
.punchtape/inbox.yaml: [2:1] mapping key "work" already defined at [1:1] (law:document)
.punchtape/inbox.yaml: run: one command — a string line or an argv list (law:document)
```

The two library faults carry the decoder's own place — line and
column in brackets — before the fact.

The **canonical marshal** is the library's deterministic layout:
two-space indentation, a sequence indented under its key like every
other nested value, map keys sorted, and a struct's fields in their
declaration order. The same document always gives the same bytes, on
every machine.

A command is the one value with a hand-written pair: it decodes from
a string (a shell line) or from a list of strings (an argv), and it
marshals back to the form it came in. Its canonical bytes are its
identity — the key by which rows merge.

### The bounds

| Bound | Value |
|---|---|
| one document, whole | 524288 bytes |
| entries per registry list (`intents`, `notes`, `requirements`, `not-a-requirement`, `open`, `uncovered-lines`) | 64 |
| claims per behavior | 32 |
| rows per behavior | 16 |
| expected files per row | 8 |

The byte bound is measured at the slot; the list bounds are rules of
validation, each refused in the name of its own list.

### The completion act

A done document is recognized by its one flag. Its shape gate allows
nothing else in the document; with that gate passed the run notes
that the act rides it and goes on through its ordinary steps —
executions, build, rows. Only at the verdict step is the act decided,
and only then does the file leave the slot, after the journal carries
the outcome. A run that dies before that point leaves the file, and
the next run takes the act again.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/model.go` — `Document` and its fields | the twelve fields, their order |
| `internal/domain/doc/codec.go` — `Normalize`, `Decode`, `Marshal`, `Canonical` | normalization: strict decode, canonical marshal |
| `internal/domain/doc/codec.go` — `armor`, `walk`, `oneLine` | the pre-decode walk and the one-line error |
| `internal/domain/doc/codec.go` — `Cmd.UnmarshalYAML`, `Cmd.MarshalYAML`, `Cmd.Key` | the command's two spellings and its identity |
| `internal/domain/doc/limits.go` | the bounds |
| `internal/domain/doc/validate.go` — `doneShapeGate` | the completion act's shape |
| `internal/application/machine.go` — `run` | the slot: the bound, the one read, the one parse |
| `internal/application/machine.go` — `handleInbox` | the three answers' fork, the act riding the run |
