# The Merge — design

## How it is built

### The head and the rows

Merging a behavior is two moves. The submitted head replaces the
standing head whole. Then the rows merge: the standing rows are
copied, every submitted row replaces the standing row whose command
has the same canonical bytes, and the submitted rows that matched
nothing append at the end. A submission's listed behavior is merged
before it is stored, and the object the journal keeps is the merged
result — the fold never merges, it only reads.

A behavior named in `remove` and listed in the same submission is
merged with nothing: the removal is resolved first, the listed
behavior is the whole of the new one.

### The remove list's four families

A key is classified mechanically, in this order: an `R…` id is a
requirement; a lowercase slash-segmented id is a behavior; a `D<n>`
spelling is a marker-or-order; a string with a colon that parses as a
line range is an exclusion. Anything else is refused. Each family then
asks whether the thing stands.

The `D<n>` key resolves by context at validation — a marker or an
order must stand on the line — and clears both at the merge: every
marker that counts that line among its lines leaves whole, and every
order riding it.

### The mandate

A mandate is the candor of replacement: the permission to replace
standing work must name the demand line that ordered it and the thing
it permits to replace. The machine checks three facts for the list —
the submission replaces something standing, a mandate stands, and
every entry's target is among the replaced ids — and one fact per
entry's line: it is a line of the stream. The line proves existence,
not meaning; the citation is for the audit eye.

### The covers that would hang

A cover resolves against the registry as it stands after the merge. A
submitted behavior's covers are checked by the pure rules. A standing
behavior the submission neither lists nor removes is checked by the
application: if the submission retires a requirement that behavior
covers, the submission is refused unless it lists that behavior with
the cover dropped.

### The landing

An accepted submission lands through one routine, in this order:

1. the document's canonical bytes go into the object store;
2. every listed behavior is merged and its canonical bytes go into
   the object store;
3. the journal's epoch rotates — the submission's records will live
   in an epoch of their own;
4. the submission record is appended;
5. the stream's record is appended — a link over new lines, or the
   signature that none came;
6. the standing moves: the corpus version, the registry, the
   behaviors and their order, the row-bytes index, the accepted count
   and the notes.

Step six is the same arithmetic the fold replays from the record
just written, so a live standing and its replay carry one truth.

### The order of behaviors

The corpus keeps its behaviors in a map and an order list. The list is
normalized after every merge: only the living ids, each once, in
first-seen order. A remove and a re-add in one submission therefore
keeps the old place — the id never left the list — while a removal
that stands alone drops the id, and a later re-add appends it.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/merge.go` — `MergeBehavior` | the head replaces, the rows merge |
| `internal/domain/doc/merge.go` — `MergeRows` | rows by command, in place or appended |
| `internal/domain/doc/merge.go` — `ParseRemoveKey`, the `RemoveKeyKind` family | the four spellings, told apart |
| `internal/domain/doc/merge.go` — `anyLine` | whether a marker counts a retired line among its own |
| `internal/domain/doc/model.go` — `Document.BuildCmd`, `Cmd.IsZero` | the corpus's build command, absent when nil; the empty command, omitted when it carries nothing |
| `internal/domain/doc/validate.go` — `removeGates` | every key stands |
| `internal/domain/doc/validate.go` — `mandateGates`, `replacesStanding`, `replacedByThis` | the mandate's law |
| `internal/application/machine.go` — `accept` | the landing, in order |
| `internal/application/machine.go` — `danglingCovers` | a standing cover of a retired requirement |
| `internal/domain/journal/journal.go` — `NormalizeOrder` | only the living, each once, first-seen |
| `internal/domain/journal/journal.go` — `Submission`, `BehaviorOp` | the record and its behavior operations |
| `internal/application/machine.go` — `containsID` | whether a submission lists or removes an id |
