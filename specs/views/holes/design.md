# The Hole Ledgers — design

## How it is built

Both files are written from the run's one coverage fact, after the
state page, in every run.

### `holes.md`

```
# punchtape holes — run <N>
<empty>
no holes                        — when the tree carries none
- <path>: <count> (<ranges>)    — one line a file, sorted by path
```

A file's holes are spelled by the same helper the state page uses
with the colon: a count, and the maximal ranges with a single line
written as its number.

### `exclusions-proposal.yaml`

```
# generated from the run's own hole arithmetic — add reasons and refs, drop what you claim
uncovered-lines:
  - {range: "<path>:<first>-<last>", reason: '', refs: []}
```

One entry a maximal range, in the same sorted order. The entry is the
shape of an exclusion in a document, so the author can paste a line
into `inbox.yaml` and fill in the two things that are the author's
alone: the reason and its references. When no hole stands, a proposal
that is still on the disk is removed — the draft never outlives the
arithmetic that drew it.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/views.go` — `writeHoles` | the ledger, uncapped |
| `internal/application/views.go` — `writeExclusionsProposal` | the draft, and its removal |
| `internal/application/views.go` — `spellHoles` | a file's holes as one line |
| `internal/application/machine.go` — `coverage` | the run's one coverage fact |
| `internal/domain/fprint/lines.go` — `Coverage`, `Range` | the holes as maximal ranges |
