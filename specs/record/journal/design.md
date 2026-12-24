# The Journal — design

## How it is built

### The record

A record is a small structure: a `kind` and ten optional payloads, one
per kind. Its bytes are the canonical YAML of that structure. Ten
kinds, ten payloads:

| Kind | Payload | Written when |
|---|---|---|
| `birth` | the creating machine's version | the birth |
| `demand-append` | the count of new lines and the new chain value | a submission met new words |
| `no-new-demands` | the stream's line count and the run's number | a submission met none |
| `submission` | the corpus version, the build, the intents, the notes, the registry parts, the behavior operations, the removed ids, the document's address | a submission is accepted |
| `run` | the number, the build's fact, the executed rows' facts, the lessons | a run changed facts |
| `execution-fact` | the run, the lines, the command, the exit, the output's digest and bytes or address | an execution ran |
| `tree-lock` | the two digests | a locked run moved the tree |
| `refusal` | the whole list of refusals | a submission is refused |
| `verdict` | the number, the corpus version, the signature, the registry digest, the scopes, the run | the act passed the gates |
| `completion` | the run | beside every verdict |

### The codec

To decode is to admit only the machine's own writing. Three checks
follow the strict unmarshal: the bytes end with a newline; exactly
one payload stands and it is the kind's own; and the record marshals
back to the very bytes it was read from. The last check is the whole
defense — a hand edit, a reordering, a torn write all fail it.

### The epochs

The records live in numbered files, `epoch-NNNNN.yaml`, listed by
number. The first append creates the first file. An append writes
`---` and a newline, then the record's bytes, in one action with a
sync. A rotation creates the next file — unless the live one is still
empty, so empty files never stack. A submission rotates first and
appends after, which is what gives every accepted submission an epoch
of its own: the records of one submission are contiguous and alone.

A file is split into records at every `\n---\n` — a separator must
begin a line — with the file's leading `---\n` cut first. A record
keeps its own trailing newline. Trailing emptiness is not a record.

### The torn tail

A crash between the write and the sync can leave the last record cut.
The loader walks the records of a file in order. A record that fails
is one of two things:

- the last one, on an ordinary open — the intact records before it
  are kept, the torn bytes are appended to the sidecar
  `<epoch>.torn` behind a first line naming what they are, and the
  epoch file is rewritten from the intact records only;
- anything else, or the last one on a read-only open — damage by
  hand, answered as an error that names the record's place.

The sidecar's content begins where the intact records end: when the
file begins with exactly the intact bytes, the cut falls there.

### The fold

The fold is one loop over the records in order, each kind moving the
standing its own way. It is the only writer of the standing during an
open; during a run, the live accept and the live verdict move the
same standing by the same arithmetic, so a standing and its replay
can never diverge. The fold reads the object store for every behavior
a submission added — a missing object is an error, because the
journal names what must exist. An order's birth size is read off its
own submission record, the fact the stamp wrote at the acceptance —
never recomputed from the stream's size around it.

### What a failure is named

A failure of the journal names its step before the system's own
words: `journal: ` when the directory is listed or an epoch is read,
`journal dir: ` when the directory is created, `journal rotate: `
when an epoch file is created, `journal write: ` when a record is
appended, `journal quarantine: ` and `journal repair write: ` when a
torn tail is healed, and `journal fold: ` when the records are
replayed. A record that does not parse is named by its place inside
`journal: `; a record cut mid-line is the codec's own named answer,
so the call tells a birth cut mid-write from damage by hand. A
behavior's object that does not decode is named by the
behavior, the object's address and the decode's own words — a zone
that cannot fold is repaired by the address.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/journal/journal.go` — `Record`, the ten kind constants and payloads | the record's shape |
| `internal/domain/journal/codec.go` — `ErrCut`, `MarshalRecord`, `DecodeRecord`, `shaped` | the codec's three checks, the cut named apart |
| `internal/domain/journal/journal.go` — `Standing`, `freshStanding` | the present the fold builds |
| `internal/domain/journal/journal.go` — `Fold`, `NormalizeOrder` | the replay |
| `internal/infrastructure/store/epochs.go` — `EpochFileName`, `ListEpochs`, `NextEpochPath`, `EpochNamePattern` | the numbered files |
| `internal/infrastructure/store/stream.go` — `Stream`, `OpenStream`, `Records`, `FirstRecord`, `Empty`, `OneEpoch` | the stream over the epochs, and whether one file stands |
| `internal/infrastructure/store/stream.go` — `Append`, `Rotate`, `lastIsEmpty` | the append and the rotation |
| `internal/infrastructure/store/stream.go` — `loadFile`, `quarantine` | the torn tail |
| `internal/infrastructure/store/stream.go` — `splitRecords`, `indexSeparator`, `joinChunks` | the separators |
| `internal/application/machine.go` — `openBorn`, `open` | the first record's gate, the load and the fold |
| `internal/domain/journal/journal.go` — the behavior loop of `Fold`, with `internal/domain/doc/behavior.go` — `DecodeBehavior` | each added behavior decoded strict from its object |
| `internal/domain/digest.go` — `Digest` | the one digest law of the machine: SHA-256 in hex over raw bytes, no normalization |
