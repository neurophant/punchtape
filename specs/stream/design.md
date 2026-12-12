# The Stream — design

## How it is built

### The universe of lines

One function turns the file's bytes into the universe of lines: the
text is split on newlines, every line is trimmed of its surrounding
whitespace, and the non-empty ones stay, in order. The run's machine
holds that list once — the whole run reads the same numbered lines.

### The chain

A link's value is the SHA-256, in hex, of the previous link's value
followed immediately by the new lines joined by single newlines:

```
link = sha256(previous_link_value + line1 + "\n" + line2 + … + lineN)
```

The genesis previous value is the empty string. The fold keeps every
link with its line count; their sum is the number of lines the chain
has journaled.

### The check, first thing in every run

The stream is read and numbered. Then, link by link from the genesis,
the machine takes the next `count` lines of the universe, recomputes
the link and compares. Three outcomes are one damage:

- the file cannot be read on a born instance;
- a link's lines run past the end of the universe;
- a recomputed link differs from the journaled one.

Because the universe holds trimmed lines, whitespace at a line's
edges and blank lines between demands move nothing.

### The tail, taken by the machine

The lines past the chain's journaled count are the tail. At an
accepted submission the machine compares before anything else: a
non-empty tail becomes one `demand-append` record, and the standing's
chain moves at once; an empty tail becomes one `no-new-demands`
record, whose run number is the number this run records under — the
signature takes the run's number on the spot, while a run that
executed nothing else never takes one.

### The grammar

A reference list is split on commas; each element is `D<n>` or
`D<a>..D<b>`. The number is `D` and plain decimal digits from one up
— no sign, no leading zeros. The set is returned sorted and without
duplicates. The same function takes an optional bound, the stream's
own line count: an element whose far end runs past the bound answers
its own error before any number is generated, so a wide spelling can
never invent lines.

Spelling back is the inverse: sorted numbers walk once; a run of one
number is `D<n>`, of two is `D<n>, D<n+1>`, of three or more is
`D<a>..D<b>`.

### Unresolved lines

Three maps decide a line's standing: the outcomes declared for it,
the spans of the standing requirements and the spans of the standing
markers. A line with no outcome is unresolved outright. A `work` or
`describe` line pends while no requirement's span holds it; a `mark`
line pends while no marker does. The other three outcomes never pend:
an answer's text and an execution's command live inside the intents
that declared them, and a line once asked stays asked.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/lines.go` — `NonEmptyLines` | the universe of lines from bytes |
| `internal/domain/doc/range.go` — `ParseRanges`, `ParseRangesWithin`, `parseRange`, `demandNumber` | the grammar, both directions of its errors |
| `internal/domain/doc/range.go` — `RangeError` | a line past the stream's count |
| `internal/domain/doc/range.go` — `SpellRanges`, `DemandID` | the grammar spelled back |
| `internal/application/demands.go` — `checkChain`, `errDamagedPast` | the recomputation, the run's first step |
| `internal/application/demands.go` — `chainOver` | one link's arithmetic |
| `internal/application/demands.go` — `demandTail` | the unjournaled lines |
| `internal/application/demands.go` — `unresolvedLines` | the lines without an outcome or a carrier |
| `internal/application/demands.go` — `demandClaims`, `demandCoverage`, `markedSet` | the stream's accounting on the state page |
| `internal/application/machine.go` — `accept` | the tail's link or the no-new-words signature |
| `internal/application/birth.go` — `birth` | the genesis link |
| `internal/domain/journal/journal.go` — `DemandAppend`, `NoNewDemands` | the two records' payloads and their fold |
